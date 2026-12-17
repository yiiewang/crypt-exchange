//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

// Crash helper infrastructure: the parent test starts this test binary in a
// child process with -test.run=^TestCrashHelperProcess$ and a JSON config. The
// child runs to a named fault point, signals readiness through an inherited
// pipe (ExtraFiles fd 3), then blocks on an inherited hold pipe (fd 4) until
// the parent sends SIGKILL. The parent verifies abnormal termination by signal
// and reopens the real WAL/Engine from disk to check recovery.
const (
	crashHelperEnvName    = "CRYPTO_EXCHANGE_CRASH_HELPER"
	crashHelperConfigEnv  = "CRYPTO_EXCHANGE_CRASH_HELPER_CONFIG"
	crashHelperReadyFD    = 3
	crashHelperHoldFD     = 4
	crashHelperReadyLimit = 10 * time.Second
	crashHelperKillLimit  = 5 * time.Second
	crashHelperHoldLimit  = 24 * time.Hour // defensive timer while waiting for parent SIGKILL
)

type crashPoint string

const (
	crashPointWALBeforeApply                   crashPoint = "wal_append_before_apply"
	crashPointApplyAfterBeforePublish          crashPoint = "apply_after_before_publish"
	crashPointWALPartialHeader                 crashPoint = "wal_partial_header_write"
	crashPointWALPartialPayload                crashPoint = "wal_partial_payload_write"
	crashPointAfterCommittedCommands           crashPoint = "after_committed_commands"
	crashPointSnapshotBeforeSave               crashPoint = "snapshot_before_save"
	crashPointSnapshotTempPartial              crashPoint = "snapshot_temp_partial"
	crashPointSnapshotTempPartialHeader        crashPoint = "snapshot_temp_partial_header"
	crashPointSnapshotTempPartialPayload       crashPoint = "snapshot_temp_partial_payload"
	crashPointSnapshotBeforeRename             crashPoint = "snapshot_before_rename"
	crashPointSnapshotAfterRenameBeforeDirSync crashPoint = "snapshot_after_rename_before_dir_sync"
)

type crashTrigger struct {
	Type           string            `json:"type"` // "limit", "market", or "cancel"
	Market         Market            `json:"market"`
	Bid            bool              `json:"bid"`
	PriceTicks     domain.PriceTicks `json:"priceTicks,omitempty"`
	QtyUnits       domain.QtyUnits   `json:"qtyUnits,omitempty"`
	OrderID        uint64            `json:"orderId,omitempty"`
	IdempotencyKey string            `json:"idempotencyKey,omitempty"`
	ClientID       string            `json:"clientId,omitempty"`
	ClientOrderID  string            `json:"clientOrderId,omitempty"`
}

func (t crashTrigger) buildCommand() (Command, error) {
	if t.Market == "" {
		return Command{}, errors.New("crash trigger missing market")
	}
	switch t.Type {
	case "limit":
		if t.QtyUnits <= 0 {
			return Command{}, fmt.Errorf("crash trigger invalid qty %d", t.QtyUnits)
		}
		if t.PriceTicks <= 0 {
			return Command{}, fmt.Errorf("crash trigger invalid price %d", t.PriceTicks)
		}
		return Command{
			Type: CmdPlaceOrder,
			Place: &PlaceOrderArgs{
				Type:          LimitOrder,
				Bid:           t.Bid,
				Market:        t.Market,
				UseFixedPoint: true,
				PriceTicks:    t.PriceTicks,
				QtyUnits:      t.QtyUnits,
				ClientOrderID: t.ClientOrderID,
			},
			IdempotencyKey: t.IdempotencyKey,
			ClientID:       t.ClientID,
		}, nil
	case "market":
		if t.QtyUnits <= 0 {
			return Command{}, fmt.Errorf("crash trigger invalid qty %d", t.QtyUnits)
		}
		return Command{
			Type: CmdPlaceOrder,
			Place: &PlaceOrderArgs{
				Type:          MarketOrder,
				Bid:           t.Bid,
				Market:        t.Market,
				UseFixedPoint: true,
				QtyUnits:      t.QtyUnits,
				ClientOrderID: t.ClientOrderID,
			},
			IdempotencyKey: t.IdempotencyKey,
			ClientID:       t.ClientID,
		}, nil
	case "cancel":
		if t.OrderID == 0 || t.OrderID > uint64(^uint64(0)>>1) {
			return Command{}, fmt.Errorf("crash trigger invalid order id %d", t.OrderID)
		}
		return Command{
			Type: CmdCancelOrder,
			Cancel: &CancelOrderArgs{
				Market:  t.Market,
				OrderID: int64(t.OrderID),
			},
			IdempotencyKey: t.IdempotencyKey,
			ClientID:       t.ClientID,
		}, nil
	default:
		return Command{}, fmt.Errorf("unsupported crash trigger type %q", t.Type)
	}
}

type crashHelperConfig struct {
	Point       crashPoint                   `json:"point"`
	WALPath     string                       `json:"walPath"`
	MarketSpecs map[Market]domain.MarketSpec `json:"marketSpecs,omitempty"`
	Trigger     crashTrigger                 `json:"trigger"`
	Triggers    []crashTrigger               `json:"triggers,omitempty"`
}

func openCrashHelperEngine(cfg crashHelperConfig) (*Engine, error) {
	if cfg.WALPath == "" {
		return nil, errors.New("crash helper missing WALPath")
	}
	if len(cfg.MarketSpecs) > 0 {
		return OpenEngineWithMarketSpecs(cfg.WALPath, cfg.MarketSpecs)
	}
	return OpenEngine(cfg.WALPath)
}

func crashHelperExitf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, "crash helper: "+format+"\n", args...)
	os.Exit(2)
}

func crashHelperSignalReady(ready *os.File) {
	if _, err := ready.Write([]byte{'R'}); err != nil {
		crashHelperExitf("write readiness pipe: %v", err)
	}
	if err := ready.Close(); err != nil {
		crashHelperExitf("close readiness pipe: %v", err)
	}
}

func crashHelperBlockUntilKilled(hold *os.File) {
	readDone := make(chan struct{}, 1)
	go func() {
		var buf [1]byte
		_, _ = hold.Read(buf[:])
		readDone <- struct{}{}
	}()
	select {
	case <-readDone:
		crashHelperExitf("hold pipe closed before parent SIGKILL")
	case <-time.After(crashHelperHoldLimit):
		crashHelperExitf("hold timeout waiting for parent SIGKILL")
	}
}

// TestCrashHelperProcess is the child entry point. When run normally without
// the helper environment variable it is a no-op test.
func TestCrashHelperProcess(t *testing.T) {
	if os.Getenv(crashHelperEnvName) != "1" {
		return
	}
	cfgPath := os.Getenv(crashHelperConfigEnv)
	if cfgPath == "" {
		crashHelperExitf("missing config path env")
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		crashHelperExitf("read config: %v", err)
	}
	var cfg crashHelperConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		crashHelperExitf("decode config: %v", err)
	}
	readyFile := os.NewFile(uintptr(crashHelperReadyFD), "crash-helper-ready")
	holdFile := os.NewFile(uintptr(crashHelperHoldFD), "crash-helper-hold")
	if readyFile == nil || holdFile == nil {
		crashHelperExitf("missing inherited helper pipes")
	}

	eng, err := openCrashHelperEngine(cfg)
	if err != nil {
		crashHelperExitf("open engine: %v", err)
	}

	switch cfg.Point {
	case crashPointWALBeforeApply:
		trigger, err := cfg.Trigger.buildCommand()
		if err != nil {
			crashHelperExitf("build trigger: %v", err)
		}
		eng.applyFn = func(_ *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
			if eng.wal == nil || eng.wal.LastWALSequence() != batch.WALSequence {
				crashHelperExitf("WAL record not durable before apply hook: walSeq=%d batchSeq=%d",
					func() uint64 {
						if eng.wal == nil {
							return 0
						}
						return eng.wal.LastWALSequence()
					}(), batch.WALSequence)
			}
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return nil, errors.New("unreachable after crash helper block")
		}
		if _, err := eng.Submit(context.Background(), trigger); err != nil {
			crashHelperExitf("submit returned before crash hook: %v", err)
		}
		crashHelperExitf("submit returned without reaching apply hook")

	case crashPointApplyAfterBeforePublish:
		trigger, err := cfg.Trigger.buildCommand()
		if err != nil {
			crashHelperExitf("build trigger: %v", err)
		}
		eng.applyFn = func(state *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
			next, err := state.ApplyBatch(batch)
			if err != nil {
				crashHelperExitf("ApplyBatch failed before crash point: %v", err)
			}
			if next == nil {
				crashHelperExitf("ApplyBatch returned nil state before crash point")
			}
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return nil, errors.New("unreachable after crash helper block")
		}
		if _, err := eng.Submit(context.Background(), trigger); err != nil {
			crashHelperExitf("submit returned before crash hook: %v", err)
		}
		crashHelperExitf("submit returned without reaching apply hook")

	case crashPointWALPartialHeader, crashPointWALPartialPayload:
		trigger, err := cfg.Trigger.buildCommand()
		if err != nil {
			crashHelperExitf("build trigger: %v", err)
		}
		point := cfg.Point
		eng.wal = &faultWAL{
			walHandle: eng.wal,
			appendFn: func(batch domain.EventBatch) error {
				record, err := encodeWALRecordForBatchForTest(batch)
				if err != nil {
					crashHelperExitf("encode full WAL record template: %v", err)
				}
				var partialLen int
				switch point {
				case crashPointWALPartialHeader:
					partialLen = wal.HeaderSize / 2
				case crashPointWALPartialPayload:
					partialLen = wal.HeaderSize + (len(record)-wal.HeaderSize)/2
				}
				if partialLen <= 0 || partialLen >= len(record) {
					crashHelperExitf("invalid partial write length %d for record size %d", partialLen, len(record))
				}
				f, err := os.OpenFile(cfg.WALPath, os.O_WRONLY|os.O_APPEND, 0o600)
				if err != nil {
					crashHelperExitf("open real WAL for partial append: %v", err)
				}
				remaining := record[:partialLen]
				for len(remaining) > 0 {
					n, err := f.Write(remaining)
					if n > 0 {
						remaining = remaining[n:]
					}
					if err != nil {
						crashHelperExitf("write partial WAL record: %v", err)
					}
					if n == 0 {
						crashHelperExitf("short write while writing partial WAL record")
					}
				}
				// Deliberately do not fsync or close f; simulate SIGKILL in the
				// middle of writing the next WAL frame before completion.
				crashHelperSignalReady(readyFile)
				crashHelperBlockUntilKilled(holdFile)
				return errors.New("unreachable after crash helper block")
			},
		}
		if _, err := eng.Submit(context.Background(), trigger); err != nil {
			crashHelperExitf("submit returned before partial WAL write crash: %v", err)
		}
		crashHelperExitf("submit returned without reaching partial WAL write crash point")

	case crashPointAfterCommittedCommands:
		if len(cfg.Triggers) == 0 {
			crashHelperExitf("after_committed_commands requires non-empty triggers")
		}
		for i, triggerCfg := range cfg.Triggers {
			trigger, err := triggerCfg.buildCommand()
			if err != nil {
				crashHelperExitf("build trigger %d: %v", i, err)
			}
			if _, err := eng.Submit(context.Background(), trigger); err != nil {
				crashHelperExitf("trigger %d failed before crash point: %v", i, err)
			}
		}
		crashHelperSignalReady(readyFile)
		crashHelperBlockUntilKilled(holdFile)
		crashHelperExitf("unreachable after crash helper block")

	case crashPointSnapshotBeforeSave:
		crashHelperSignalReady(readyFile)
		crashHelperBlockUntilKilled(holdFile)
		crashHelperExitf("unreachable after crash helper block")

	case crashPointSnapshotTempPartial:
		hooks := defaultSnapshotHooks()
		hooks.writeFile = func(f *os.File, data []byte) error {
			if len(data) < 2 {
				crashHelperExitf("snapshot payload too small for partial write: %d", len(data))
			}
			if _, err := f.Write(data[:len(data)/2]); err != nil {
				crashHelperExitf("write partial snapshot temp: %v", err)
			}
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return errors.New("unreachable after crash helper block")
		}
		eng.snapshotHooks = hooks
		if err := eng.SaveSnapshot(); err != nil {
			crashHelperExitf("SaveSnapshot returned before crash point: %v", err)
		}
		crashHelperExitf("SaveSnapshot returned without reaching crash point")

	case crashPointSnapshotTempPartialHeader, crashPointSnapshotTempPartialPayload:
		hooks := defaultSnapshotHooks()
		point := cfg.Point
		hooks.writeFile = func(f *os.File, data []byte) error {
			if len(data) <= SnapshotHeaderSize {
				crashHelperExitf("snapshot record too small for partial write: %d", len(data))
			}
			partialLen := SnapshotHeaderSize / 2
			if point == crashPointSnapshotTempPartialPayload {
				partialLen = SnapshotHeaderSize + (len(data)-SnapshotHeaderSize)/2
				if partialLen <= SnapshotHeaderSize || partialLen >= len(data) {
					crashHelperExitf("invalid partial snapshot payload length %d for record size %d",
						partialLen, len(data))
				}
			}
			if _, err := f.Write(data[:partialLen]); err != nil {
				crashHelperExitf("write partial snapshot temp: %v", err)
			}
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return errors.New("unreachable after crash helper block")
		}
		eng.snapshotHooks = hooks
		if err := eng.SaveSnapshot(); err != nil {
			crashHelperExitf("SaveSnapshot returned before crash point: %v", err)
		}
		crashHelperExitf("SaveSnapshot returned without reaching crash point")

	case crashPointSnapshotBeforeRename:
		hooks := defaultSnapshotHooks()
		hooks.rename = func(string, string) error {
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return errors.New("unreachable after crash helper block")
		}
		eng.snapshotHooks = hooks
		if err := eng.SaveSnapshot(); err != nil {
			crashHelperExitf("SaveSnapshot returned before crash point: %v", err)
		}
		crashHelperExitf("SaveSnapshot returned without reaching crash point")

	case crashPointSnapshotAfterRenameBeforeDirSync:
		hooks := defaultSnapshotHooks()
		hooks.syncDir = func(string) error {
			crashHelperSignalReady(readyFile)
			crashHelperBlockUntilKilled(holdFile)
			return errors.New("unreachable after crash helper block")
		}
		eng.snapshotHooks = hooks
		if err := eng.SaveSnapshot(); err != nil {
			crashHelperExitf("SaveSnapshot returned before crash point: %v", err)
		}
		crashHelperExitf("SaveSnapshot returned without reaching crash point")

	default:
		crashHelperExitf("unknown crash point %q", cfg.Point)
	}
}

type crashHelperResult struct {
	Point  crashPoint
	Signal syscall.Signal
	Stdout string
	Stderr string
}

// runCrashHelper starts a child test process, waits for its readiness signal,
// sends SIGKILL, verifies the child was terminated by SIGKILL, and cleans up
// the process on any failure path. All waits have explicit timeout guards.
func runCrashHelper(t *testing.T, cfg crashHelperConfig) crashHelperResult {
	t.Helper()
	if cfg.WALPath == "" {
		t.Fatal("crash helper config requires WALPath")
	}
	cfgBytes, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal crash helper config: %v", err)
	}
	cfgPath := filepath.Join(t.TempDir(), "crash-helper-config.json")
	if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
		t.Fatalf("write crash helper config: %v", err)
	}

	readyR, readyW, err := os.Pipe()
	if err != nil {
		t.Fatalf("create readiness pipe: %v", err)
	}
	holdR, holdW, err := os.Pipe()
	if err != nil {
		_ = readyR.Close()
		_ = readyW.Close()
		t.Fatalf("create hold pipe: %v", err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashHelperProcess$")
	cmd.Env = append(os.Environ(),
		crashHelperEnvName+"=1",
		crashHelperConfigEnv+"="+cfgPath,
	)
	cmd.ExtraFiles = []*os.File{readyW, holdR}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		_ = readyR.Close()
		_ = readyW.Close()
		_ = holdR.Close()
		_ = holdW.Close()
		t.Fatalf("start crash helper point=%s: %v", cfg.Point, err)
	}
	// The child owns these ends now.
	_ = readyW.Close()
	_ = holdR.Close()

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()
	waited := false
	var waitErr error
	cleanup := func() {
		_ = holdW.Close()
		_ = readyR.Close()
		if waited {
			return
		}
		// Best-effort SIGKILL; ignore errors such as ESRCH for already-exited child.
		_ = syscall.Kill(cmd.Process.Pid, syscall.SIGKILL)
		select {
		case waitErr = <-waitCh:
			waited = true
		case <-time.After(crashHelperKillLimit):
			t.Errorf("crash helper point=%s pid=%d did not exit after cleanup SIGKILL",
				cfg.Point, cmd.Process.Pid)
		}
	}
	defer cleanup()

	readyCh := make(chan error, 1)
	go func() {
		var buf [1]byte
		_, readErr := io.ReadFull(readyR, buf[:])
		if readErr == nil && buf[0] != 'R' {
			readErr = fmt.Errorf("unexpected readiness byte %q", buf[0])
		}
		readyCh <- readErr
	}()

	select {
	case readyErr := <-readyCh:
		if readyErr != nil {
			t.Fatalf("crash helper point=%s failed before readiness: %v\nstdout=%s\nstderr=%s",
				cfg.Point, readyErr, stdout.String(), stderr.String())
		}
	case waitErr = <-waitCh:
		waited = true
		t.Fatalf("crash helper point=%s exited before readiness: %v\nstdout=%s\nstderr=%s",
			cfg.Point, waitErr, stdout.String(), stderr.String())
	case <-time.After(crashHelperReadyLimit):
		t.Fatalf("crash helper point=%s timed out waiting for readiness\nstdout=%s\nstderr=%s",
			cfg.Point, stdout.String(), stderr.String())
	}

	if err := syscall.Kill(cmd.Process.Pid, syscall.SIGKILL); err != nil {
		t.Fatalf("crash helper point=%s send SIGKILL: %v\nstdout=%s\nstderr=%s",
			cfg.Point, err, stdout.String(), stderr.String())
	}
	select {
	case waitErr = <-waitCh:
		waited = true
	case <-time.After(crashHelperKillLimit):
		t.Fatalf("crash helper point=%s timed out waiting for SIGKILL exit\nstdout=%s\nstderr=%s",
			cfg.Point, stdout.String(), stderr.String())
	}
	var exitErr *exec.ExitError
	if !errors.As(waitErr, &exitErr) {
		t.Fatalf("crash helper point=%s wait error=%v, want *exec.ExitError from SIGKILL\nstdout=%s\nstderr=%s",
			cfg.Point, waitErr, stdout.String(), stderr.String())
	}
	waitStatus, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok || !waitStatus.Signaled() || waitStatus.Signal() != syscall.SIGKILL {
		t.Fatalf("crash helper point=%s wait status=%v, want signaled SIGKILL\nstdout=%s\nstderr=%s",
			cfg.Point, waitStatus, stdout.String(), stderr.String())
	}
	return crashHelperResult{
		Point:  cfg.Point,
		Signal: waitStatus.Signal(),
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
}

func countWALTradeExecutedEvents(t *testing.T, walPath string) int {
	t.Helper()
	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("open WAL for trade event count: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
	}()
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	count := 0
	for _, batch := range batches {
		for _, event := range batch.Events {
			if _, ok := event.(*domain.TradeExecuted); ok {
				count++
			}
		}
	}
	return count
}

func setupWALCrashFixture(t *testing.T) (string, *domain.StateStore) {
	t.Helper()
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	before := snapshotStateForAssertion(t, eng)
	closeTestEngine(t, eng)
	return path, before
}

func assertWALCrashRecoveredState(t *testing.T, path string, before *domain.StateStore) *domain.StateStore {
	t.Helper()
	reference, batches := replayWALReferenceForTest(t, path)
	if len(batches) != 2 {
		t.Fatalf("reference WAL batch count = %d want 2", len(batches))
	}
	eng := openTestEngine(t, path)
	state := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, state)
	assertStateEqual(t, reference, state)
	assertNoRematch(t, reference, state)
	if len(state.Orders) != 2 || len(state.Trades) != 1 {
		t.Fatalf("recovered counts: orders=%d trades=%d, want 2/1", len(state.Orders), len(state.Trades))
	}
	maker := state.Orders[1]
	if maker == nil || maker.Status != domain.StatusPartiallyFilled || maker.Version != 3 ||
		maker.FilledSize != testQty(t, "4") || maker.RemainingSize != testQty(t, "6") ||
		maker.Limit == nil || maker.Limit.TotalVolume != testQty(t, "6") {
		t.Fatalf("unexpected recovered maker order: %+v", maker)
	}
	taker := state.Orders[2]
	if taker == nil || taker.Status != domain.StatusFilled || taker.Version != 2 ||
		taker.FilledSize != testQty(t, "4") || taker.RemainingSize != 0 || taker.Limit != nil {
		t.Fatalf("unexpected recovered taker order: %+v", taker)
	}
	trade := state.Trades[1]
	if trade == nil || trade.TradeID != 1 || trade.MakerOrderID != 1 || trade.TakerOrderID != 2 ||
		trade.Price != testPrice(t, "10000") || trade.Size != testQty(t, "4") ||
		trade.EventSequence != 4 || trade.CommandSequence != 2 {
		t.Fatalf("unexpected recovered trade: %+v", trade)
	}
	if state.LastAppliedWALSequence != 2 || state.LastAppliedCommandSequence != 2 ||
		state.LastAppliedEventSeq != 6 || state.NextOrderID != 3 ||
		state.NextTradeID != 2 || state.LastPlacementSeq != 1 {
		t.Fatalf("unexpected recovered cursors: %+v", state)
	}
	res, ok := state.LookupIdempotency("crash-client", domain.ScopePlaceMarket, "crash-market-key")
	if !ok || res.OrderID != 2 || res.WALSequence != 2 || res.CommandSequence != 2 ||
		len(res.MatchesSummary) != 1 || res.MatchesSummary[0].MakerOrderID != 1 ||
		res.MatchesSummary[0].Price != testPrice(t, "10000") ||
		res.MatchesSummary[0].Size != testQty(t, "4") {
		t.Fatalf("unexpected recovered idempotency metadata: %+v (ok=%v)", res, ok)
	}
	// Historical maker remains the same order object from before the crash;
	// compare its identity and immutable fields as an extra non-rematch check.
	if before.Orders[1] == nil || maker.ClientOrderID != before.Orders[1].ClientOrderID ||
		maker.CreatedAt != before.Orders[1].CreatedAt || maker.PlacementSeq != before.Orders[1].PlacementSeq {
		t.Fatalf("historical order changed unexpectedly: before=%+v after=%+v", before.Orders[1], maker)
	}
	closeTestEngine(t, eng)
	if tradeEvents := countWALTradeExecutedEvents(t, path); tradeEvents != 1 {
		t.Fatalf("WAL contains %d TradeExecuted events, want exactly 1 (no re-matching)", tradeEvents)
	}
	return state
}

func TestCrashHelperWALBeforeApplyRecovers(t *testing.T) {
	path, before := setupWALCrashFixture(t)
	cfg := crashHelperConfig{
		Point:   crashPointWALBeforeApply,
		WALPath: path,
		Trigger: crashTrigger{
			Type:           "market",
			Market:         MarketETH,
			Bid:            true,
			QtyUnits:       testQty(t, "4"),
			IdempotencyKey: "crash-market-key",
			ClientID:       "crash-client",
		},
	}
	result := runCrashHelper(t, cfg)
	if result.Signal != syscall.SIGKILL {
		t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
	}
	assertWALCrashRecoveredState(t, path, before)
}

func TestCrashHelperApplyAfterBeforePublishRecovers(t *testing.T) {
	path, before := setupWALCrashFixture(t)
	cfg := crashHelperConfig{
		Point:   crashPointApplyAfterBeforePublish,
		WALPath: path,
		Trigger: crashTrigger{
			Type:           "market",
			Market:         MarketETH,
			Bid:            true,
			QtyUnits:       testQty(t, "4"),
			IdempotencyKey: "crash-market-key",
			ClientID:       "crash-client",
		},
	}
	result := runCrashHelper(t, cfg)
	if result.Signal != syscall.SIGKILL {
		t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
	}
	assertWALCrashRecoveredState(t, path, before)
}

func TestStage236B2WALPartialWriteRealCrashRecovery(t *testing.T) {
	cases := []struct {
		name          string
		point         crashPoint
		headerPartial bool
	}{
		{name: "partial_header", point: crashPointWALPartialHeader, headerPartial: true},
		{name: "partial_payload", point: crashPointWALPartialPayload, headerPartial: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := testWALPath(t)
			eng := openTestEngine(t, path)
			testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "b2-limit", "client-b2"))
			testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "b2-market", "client-b2"))
			before := snapshotStateForAssertion(t, eng)
			closeTestEngine(t, eng)

			originalBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read original WAL: %v", err)
			}
			cfg := crashHelperConfig{
				Point:   tc.point,
				WALPath: path,
				Trigger: crashTrigger{
					Type:           "limit",
					Market:         MarketETH,
					Bid:            true,
					PriceTicks:     testPrice(t, "9000"),
					QtyUnits:       testQty(t, "5"),
					IdempotencyKey: "b2-partial-key",
					ClientID:       "client-b2-partial",
				},
			}
			result := runCrashHelper(t, cfg)
			if result.Signal != syscall.SIGKILL {
				t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
			}

			afterCrash, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read WAL after crash: %v", err)
			}
			if !bytes.HasPrefix(afterCrash, originalBytes) {
				t.Fatal("original complete WAL prefix changed by partial tail write/crash")
			}
			extra := afterCrash[len(originalBytes):]
			if len(extra) == 0 {
				t.Fatal("no partial WAL bytes present after partial-write SIGKILL")
			}
			if string(extra[:min(4, len(extra))]) != wal.Magic[:min(4, len(extra))] {
				t.Fatalf("partial tail does not start with WAL magic: %q", extra)
			}
			if tc.headerPartial {
				if len(extra) >= wal.HeaderSize {
					t.Fatalf("partial header length = %d, want < header size %d", len(extra), wal.HeaderSize)
				}
			} else {
				if len(extra) <= wal.HeaderSize {
					t.Fatalf("partial payload write has only %d bytes, want > header size %d", len(extra), wal.HeaderSize)
				}
				payloadLen := int(binary.BigEndian.Uint32(extra[24:28]))
				if payloadLen <= 0 {
					t.Fatalf("partial record header payload length = %d", payloadLen)
				}
				fullRecordLen := wal.HeaderSize + payloadLen
				if len(extra) >= fullRecordLen {
					t.Fatalf("partial payload contains complete record: got=%d full=%d", len(extra), fullRecordLen)
				}
				if wantExtra := wal.HeaderSize + payloadLen/2; len(extra) != wantExtra {
					t.Fatalf("partial payload length = %d want %d", len(extra), wantExtra)
				}
			}

			// Reopen Engine: WAL.Open must truncate the incomplete tail record
			// and must not replay it.
			eng = openTestEngine(t, path)
			restored := snapshotStateForAssertion(t, eng)
			assertStateGraph(t, restored)
			assertStateEqual(t, before, restored)
			assertNoRematch(t, before, restored)
			if _, ok := restored.LookupIdempotency("client-b2-partial", domain.ScopePlaceLimit, "b2-partial-key"); ok {
				t.Fatal("incomplete partial WAL batch was replayed into idempotency index")
			}
			if len(restored.Orders) != 2 || len(restored.Trades) != 1 {
				t.Fatalf("partial crash changed committed history: orders=%d trades=%d",
					len(restored.Orders), len(restored.Trades))
			}
			if restored.Orders[1].Status != domain.StatusPartiallyFilled ||
				restored.Orders[1].FilledSize != testQty(t, "4") ||
				restored.Orders[1].RemainingSize != testQty(t, "6") ||
				restored.Trades[1].Size != testQty(t, "4") {
				t.Fatalf("previous committed trade not intact after tail truncation: orders=%v trades=%v",
					restored.Orders, restored.Trades)
			}
			afterReopen, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read WAL after reopen: %v", err)
			}
			if !bytes.Equal(afterReopen, originalBytes) {
				t.Fatalf("WAL was not truncated back to last complete record: got=%d want=%d",
					len(afterReopen), len(originalBytes))
			}
			if info, err := os.Stat(path); err != nil || info.Size() != int64(len(originalBytes)) {
				t.Fatalf("WAL file size after recovery = %v want %d (err=%v)", info, len(originalBytes), err)
			}
			if seqs := walRecordSeqs(t, path); !reflect.DeepEqual(seqs, []uint64{1, 2}) {
				t.Fatalf("WAL sequences after tail truncation = %v want [1 2]", seqs)
			}

			// Subsequent writes continue from the next expected WALSequence.
			next := testSubmit(t, eng, testLimitCmd(true, "8000", "1"))
			if next.OrderID != 3 || next.CommandSequence != 3 || next.WALSequence != 3 ||
				next.EventSequenceStart != 7 || next.EventSequenceEnd != 8 {
				t.Fatalf("unexpected post-truncation reply: %+v", next)
			}
			closeTestEngine(t, eng)
		})
	}
}

func TestStage236B6MultiBatchWALCrashRecovery(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	empty := snapshotStateForAssertion(t, eng)
	if len(empty.Orders) != 0 || len(empty.Trades) != 0 {
		t.Fatalf("expected empty fixture, got orders=%d trades=%d", len(empty.Orders), len(empty.Trades))
	}
	closeTestEngine(t, eng)

	triggers := []crashTrigger{
		{Type: "limit", Market: MarketETH, Bid: false, PriceTicks: testPrice(t, "10000"), QtyUnits: testQty(t, "10")},
		{Type: "limit", Market: MarketETH, Bid: false, PriceTicks: testPrice(t, "11000"), QtyUnits: testQty(t, "10")},
		{Type: "limit", Market: MarketETH, Bid: true, PriceTicks: testPrice(t, "9000"), QtyUnits: testQty(t, "5")},
		{Type: "limit", Market: MarketETH, Bid: true, PriceTicks: testPrice(t, "9000"), QtyUnits: testQty(t, "4")},
		{Type: "limit", Market: MarketETH, Bid: true, PriceTicks: testPrice(t, "8000"), QtyUnits: testQty(t, "3")},
		{Type: "market", Market: MarketETH, Bid: true, QtyUnits: testQty(t, "12")},
		{Type: "cancel", Market: MarketETH, OrderID: 5},
		{Type: "limit", Market: MarketETH, Bid: true, PriceTicks: testPrice(t, "8500"), QtyUnits: testQty(t, "2")},
	}
	cfg := crashHelperConfig{
		Point:    crashPointAfterCommittedCommands,
		WALPath:  path,
		Triggers: triggers,
	}
	result := runCrashHelper(t, cfg)
	if result.Signal != syscall.SIGKILL {
		t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
	}

	reference, batches := replayWALReferenceForTest(t, path)
	if len(batches) != len(triggers) {
		t.Fatalf("B6 WAL batch count = %d want %d", len(batches), len(triggers))
	}
	expectedEventSeq := uint64(0)
	for i, batch := range batches {
		if batch.WALSequence != uint64(i+1) || batch.CommandSequence != uint64(i+1) {
			t.Fatalf("B6 batch %d sequences wal=%d command=%d want %d",
				i, batch.WALSequence, batch.CommandSequence, i+1)
		}
		expectedEventSeq += uint64(len(batch.Events))
	}

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, reference, restored)
	assertNoRematch(t, reference, restored)
	if restored.LastAppliedWALSequence != uint64(len(triggers)) ||
		restored.LastAppliedCommandSequence != uint64(len(triggers)) ||
		restored.LastAppliedEventSeq != expectedEventSeq ||
		restored.NextOrderID != 8 || restored.NextTradeID != 3 ||
		restored.LastPlacementSeq != 6 {
		t.Fatalf("B6 restored cursors mismatch: %+v (want eventSeq=%d)", restored, expectedEventSeq)
	}
	if len(restored.Orders) != 7 || len(restored.Trades) != 2 {
		t.Fatalf("B6 restored counts orders=%d trades=%d want 7/2",
			len(restored.Orders), len(restored.Trades))
	}
	if o := restored.Orders[1]; o == nil || o.Status != domain.StatusFilled || o.Limit != nil {
		t.Fatalf("B6 order1 mismatch: %+v", o)
	}
	if o := restored.Orders[2]; o == nil || o.Status != domain.StatusPartiallyFilled ||
		o.FilledSize != testQty(t, "2") || o.RemainingSize != testQty(t, "8") ||
		o.Limit == nil || o.Limit.TotalVolume != testQty(t, "8") {
		t.Fatalf("B6 partial order2 mismatch: %+v", o)
	}
	if o := restored.Orders[3]; o == nil || o.Status != domain.StatusOpen || o.RemainingSize != testQty(t, "5") {
		t.Fatalf("B6 order3 mismatch: %+v", o)
	}
	if o := restored.Orders[4]; o == nil || o.Status != domain.StatusOpen || o.RemainingSize != testQty(t, "4") {
		t.Fatalf("B6 order4 mismatch: %+v", o)
	}
	if o := restored.Orders[5]; o == nil || o.Status != domain.StatusCanceled ||
		o.CanceledSize != testQty(t, "3") || o.Limit != nil {
		t.Fatalf("B6 canceled order5 mismatch: %+v", o)
	}
	if o := restored.Orders[6]; o == nil || o.Status != domain.StatusFilled || o.OrderType != domain.OrderTypeMarket {
		t.Fatalf("B6 market order6 mismatch: %+v", o)
	}
	if o := restored.Orders[7]; o == nil || o.Status != domain.StatusOpen ||
		o.Price != testPrice(t, "8500") || o.RemainingSize != testQty(t, "2") {
		t.Fatalf("B6 order7 mismatch: %+v", o)
	}
	t1 := restored.Trades[1]
	t2 := restored.Trades[2]
	if t1 == nil || t1.MakerOrderID != 1 || t1.TakerOrderID != 6 ||
		t1.Price != testPrice(t, "10000") || t1.Size != testQty(t, "10") {
		t.Fatalf("B6 trade1 mismatch: %+v", t1)
	}
	if t2 == nil || t2.MakerOrderID != 2 || t2.TakerOrderID != 6 ||
		t2.Price != testPrice(t, "11000") || t2.Size != testQty(t, "2") {
		t.Fatalf("B6 trade2 mismatch: %+v", t2)
	}
	book := restored.Orderbooks[string(MarketETH)]
	if book == nil || len(book.Asks) != 1 || len(book.Bids) != 2 {
		t.Fatalf("B6 unexpected book levels: %+v", book)
	}
	if book.Asks[0].Price != testPrice(t, "11000") || len(book.Asks[0].Orders) != 1 ||
		book.Asks[0].Orders[0].OrderID != 2 || book.Asks[0].TotalVolume != testQty(t, "8") {
		t.Fatalf("B6 ask book mismatch: %+v", book.Asks[0])
	}
	if book.Bids[0].Price != testPrice(t, "9000") || len(book.Bids[0].Orders) != 2 ||
		book.Bids[0].Orders[0].OrderID != 3 || book.Bids[0].Orders[1].OrderID != 4 ||
		book.Bids[0].TotalVolume != testQty(t, "9") {
		t.Fatalf("B6 bid FIFO level mismatch: %+v", book.Bids[0])
	}
	if book.Bids[1].Price != testPrice(t, "8500") || len(book.Bids[1].Orders) != 1 ||
		book.Bids[1].Orders[0].OrderID != 7 || book.Bids[1].TotalVolume != testQty(t, "2") {
		t.Fatalf("B6 second bid level mismatch: %+v", book.Bids[1])
	}
}

func TestCrashHelperSnapshotFaultPoints(t *testing.T) {
	points := []crashPoint{
		crashPointSnapshotTempPartial,
		crashPointSnapshotBeforeRename,
		crashPointSnapshotAfterRenameBeforeDirSync,
	}
	for _, point := range points {
		t.Run(string(point), func(t *testing.T) {
			path := testWALPath(t)
			eng := openTestEngine(t, path)
			testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
			if err := eng.SaveSnapshot(); err != nil {
				t.Fatalf("initial SaveSnapshot: %v", err)
			}
			snapshotPath := eng.SnapshotPath()
			oldSnap, err := os.ReadFile(snapshotPath)
			if err != nil {
				t.Fatalf("read old snapshot: %v", err)
			}
			testSubmit(t, eng, testLimitCmd(true, "9000", "1"))
			expected := snapshotStateForAssertion(t, eng)
			closeTestEngine(t, eng)

			result := runCrashHelper(t, crashHelperConfig{Point: point, WALPath: path})
			if result.Signal != syscall.SIGKILL {
				t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
			}

			dir := filepath.Dir(snapshotPath)
			switch point {
			case crashPointSnapshotTempPartial, crashPointSnapshotBeforeRename:
				afterSnap, err := os.ReadFile(snapshotPath)
				if err != nil {
					t.Fatalf("read snapshot after crash: %v", err)
				}
				if !bytes.Equal(afterSnap, oldSnap) {
					t.Fatal("old snapshot was modified before rename crash point")
				}
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatalf("read snapshot dir: %v", err)
				}
				tempFound := false
				for _, entry := range entries {
					if strings.Contains(entry.Name(), ".snapshot.tmp-") {
						tempFound = true
					}
				}
				if !tempFound {
					t.Fatal("expected residual snapshot temp file after hard crash")
				}
			case crashPointSnapshotAfterRenameBeforeDirSync:
				loaded, err := loadSnapshot(snapshotPath)
				if err != nil {
					t.Fatalf("load snapshot after rename crash point: %v", err)
				}
				if loaded.LastAppliedWALSequence != 2 || len(loaded.Orders) != 2 {
					t.Fatalf("expected renamed snapshot state seq=2/orders=2, got seq=%d orders=%d",
						loaded.LastAppliedWALSequence, len(loaded.Orders))
				}
			}

			eng = openTestEngine(t, path)
			restored := snapshotStateForAssertion(t, eng)
			assertStateEqual(t, expected, restored)
			assertNoRematch(t, expected, restored)
			closeTestEngine(t, eng)
		})
	}
}
