package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func TestStage36SnapshotEmptyStateRejected(t *testing.T) {
	eng := newTestEngine(t)
	snapPath := eng.SnapshotPath()
	if snapPath == "" {
		t.Fatal("empty snapshot path")
	}
	err := eng.SaveSnapshot()
	if !errors.Is(err, ErrSnapshotEmptyState) || !errors.Is(err, ledger.ErrSnapshotInvalidState) {
		t.Fatalf("SaveSnapshot empty error = %v, want ErrSnapshotEmptyState + ErrSnapshotInvalidState", err)
	}
	if _, statErr := os.Stat(snapPath); !os.IsNotExist(statErr) {
		t.Fatalf("empty SaveSnapshot created file: %v", statErr)
	}
}

func TestStage36SnapshotSaveLoadAndRestart(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "snap-ask", "snap-ask-key", false, 1_100_000, 500))
	submitCommand(t, eng, limitOrderCommand(3, "snap-bid", "snap-bid-key", true, 900_000, 300))
	before := eng.StateSnapshot()
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(before, loaded) {
		t.Fatal("CXS3 snapshot differs from published state")
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	eng2 := openEngineAt(t, path, cfg)
	after := eng2.StateSnapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("state after snapshot restart differs from snapshot state")
	}
	book := submitCommand(t, eng2, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if book.Book == nil || len(book.Book.Asks) != 1 || len(book.Book.Bids) != 1 {
		t.Fatalf("unexpected book after snapshot restart: %+v", book.Book)
	}
}

func TestStage36SnapshotFailureKeepsOldSnapshotAndState(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "s1", "snap-fail-1", true, 1_000_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("initial SaveSnapshot: %v", err)
	}
	oldBytes, err := os.ReadFile(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("read old snapshot: %v", err)
	}
	originalFn := eng.saveSnapshotFn
	eng.saveSnapshotFn = func(string, *ledger.StateStore) error {
		return errors.New("injected snapshot failure")
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	submitCommand(t, eng, limitOrderCommand(2, "s2", "snap-fail-2", true, 1_100_000, 100))
	stateBeforeSave := eng.StateSnapshot()
	if err := eng.SaveSnapshot(); err == nil {
		t.Fatal("SaveSnapshot unexpectedly succeeded with injected failure")
	}
	newBytes, err := os.ReadFile(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("read snapshot after failure: %v", err)
	}
	if string(newBytes) != string(oldBytes) {
		t.Fatal("failed SaveSnapshot modified existing snapshot file")
	}
	if !reflect.DeepEqual(stateBeforeSave, eng.StateSnapshot()) {
		t.Fatal("failed SaveSnapshot changed published state")
	}
	submitCommand(t, eng, limitOrderCommand(2, "s3", "snap-fail-3", true, 1_200_000, 100))
	eng.saveSnapshotFn = originalFn
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot after failure: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if len(loaded.Orders) != 3 {
		t.Fatalf("snapshot after recovery has %d orders, want 3", len(loaded.Orders))
	}
}

func TestStage36SnapshotBlockedDoesNotBlockCommands(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "block-1", "snap-block-1", true, 1_000_000, 100))

	originalFn := eng.saveSnapshotFn
	entered := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		once.Do(func() {
			close(entered)
			<-gate
		})
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	saveDone := make(chan error, 1)
	go func() { saveDone <- eng.SaveSnapshot() }()
	<-entered

	// Commands must continue to make progress while SaveSnapshot is blocked.
	submitCommand(t, eng, limitOrderCommand(2, "block-2", "snap-block-2", true, 1_100_000, 100))
	stateAfterCommand := eng.StateSnapshot()
	if len(stateAfterCommand.Orders) != 2 {
		t.Fatalf("order count while snapshot blocked = %d, want 2", len(stateAfterCommand.Orders))
	}
	close(gate)
	if err := <-saveDone; err != nil {
		t.Fatalf("blocked SaveSnapshot: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	// The save linearized on the published state captured before the concurrent
	// command; it must be a valid complete published state.
	if len(loaded.Orders) != 1 {
		t.Fatalf("snapshot order count = %d, want 1 (linearized before concurrent command)", len(loaded.Orders))
	}
	if loaded.Cursors.LastAppliedWALSequence != 12 {
		t.Fatalf("snapshot WAL cursor = %d, want 12", loaded.Cursors.LastAppliedWALSequence)
	}
	if _, err := ledger.EncodeSnapshotPayload(loaded); err != nil {
		t.Fatalf("snapshot state invariants invalid: %v", err)
	}
}

func TestStage36SnapshotSaveAfterCloseReturnsClosed(t *testing.T) {
	cfg := defaultTestEngineConfig()
	eng, err := OpenEngineWithConfig(filepath.Join(t.TempDir(), "wal.log"), cfg)
	if err != nil {
		t.Fatalf("OpenEngineWithConfig: %v", err)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if err := eng.SaveSnapshot(); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("SaveSnapshot after close = %v, want ErrEngineClosed", err)
	}
	if _, err := os.Stat(eng.SnapshotPath()); !os.IsNotExist(err) {
		t.Fatalf("SaveSnapshot after close created file: %v", err)
	}
}

func TestStage36SnapshotSavesLastPublishedAfterFailStop(t *testing.T) {
	cfg := defaultTestEngineConfig()
	eng, iw, _ := openInstrumentedEngine(t, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "last-pub", "last-pub-key", true, 1_000_000, 100))
	stateBefore := eng.StateSnapshot()
	iw.failAppend.Store(true)
	if _, err := submitCommandRaw(t, eng, limitOrderCommand(2, "fail-pub", "fail-pub-key", true, 1_100_000, 100)); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("expected fail-stop, got %v", err)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot after fail-stop: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(stateBefore, loaded) {
		t.Fatal("snapshot after fail-stop does not equal last published state")
	}
	if eng.Failure() == nil {
		t.Fatal("SaveSnapshot must not clear fail-stop state")
	}
}

func TestStage36SnapshotNilPersistenceFunctionReturnsInternal(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	eng.saveSnapshotFn = nil
	if err := eng.SaveSnapshot(); !errors.Is(err, ErrInternalState) {
		t.Fatalf("SaveSnapshot with nil fn = %v, want ErrInternalState", err)
	}
	if _, err := os.Stat(eng.SnapshotPath()); !os.IsNotExist(err) {
		t.Fatalf("nil fn SaveSnapshot created file: %v", err)
	}
}

func TestStage36SnapshotConcurrentSavesSerialized(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "ser", "snap-ser", true, 1_000_000, 100))
	originalFn := eng.saveSnapshotFn
	var active, maxActive, calls atomic.Int32
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		cur := active.Add(1)
		for {
			max := maxActive.Load()
			if cur <= max || maxActive.CompareAndSwap(max, cur) {
				break
			}
		}
		n := calls.Add(1)
		if n == 1 {
			close(firstEntered)
			<-releaseFirst
		}
		defer active.Add(-1)
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = eng.SaveSnapshot()
		}(i)
	}
	<-firstEntered
	for i := 0; i < 1000; i++ {
		runtime.Gosched()
	}
	if calls.Load() != 1 {
		t.Fatalf("second SaveSnapshot entered persistence concurrently: calls=%d", calls.Load())
	}
	close(releaseFirst)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("save %d error: %v", i, err)
		}
	}
	if calls.Load() != 2 || maxActive.Load() != 1 {
		t.Fatalf("saves not serialized: calls=%d maxActive=%d", calls.Load(), maxActive.Load())
	}
}

// snapshotProbeWAL wraps a strict WAL so P3 tests can observe and control when
// Close is invoked relative to in-progress snapshot persistence.
type snapshotProbeWAL struct {
	*wal.WAL
	closeErr   error
	closeCalls atomic.Int32
	closed     atomic.Bool
	onClose    func()
}

func (w *snapshotProbeWAL) Close() error {
	w.closeCalls.Add(1)
	err := w.WAL.Close()
	w.closed.Store(true)
	if w.onClose != nil {
		w.onClose()
	}
	if w.closeErr != nil {
		return errors.Join(err, w.closeErr)
	}
	return err
}

func openSnapshotProbeEngine(t *testing.T, path string, cleanup func() error) (*Engine, *snapshotProbeWAL) {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	realWAL, err := wal.OpenStrict(abs)
	if err != nil {
		t.Fatalf("OpenStrict(%s): %v", abs, err)
	}
	probe := &snapshotProbeWAL{WAL: realWAL}
	eng, err := newEngineFromWAL(probe, defaultTestEngineConfig(), SnapshotPathForWAL(abs), nil, cleanup)
	if err != nil {
		t.Fatalf("newEngineFromWAL: %v", err)
	}
	t.Cleanup(func() { _ = eng.CloseWithError() })
	return eng, probe
}

func TestStage36SnapshotSaveCloseLinearization(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	var orderMu sync.Mutex
	var closeOrder []string
	cleanupCalls := 0
	cleanup := func() error {
		orderMu.Lock()
		cleanupCalls++
		closeOrder = append(closeOrder, "cleanup")
		orderMu.Unlock()
		return nil
	}
	eng, probe := openSnapshotProbeEngine(t, path, cleanup)
	probe.onClose = func() {
		orderMu.Lock()
		closeOrder = append(closeOrder, "wal")
		orderMu.Unlock()
	}
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "lin-1", "lin-key-1", true, 1_000_000, 100))
	capturedState := eng.StateSnapshot()

	originalFn := eng.saveSnapshotFn
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	saveDone := make(chan error, 1)
	go func() { saveDone <- eng.SaveSnapshot() }()
	<-entered

	// Publish a newer state while the first save holds lifecycleMu.
	submitCommand(t, eng, limitOrderCommand(2, "lin-2", "lin-key-2", true, 1_100_000, 100))
	newerState := eng.StateSnapshot()
	if newerState.Cursors.LastAppliedWALSequence <= capturedState.Cursors.LastAppliedWALSequence {
		t.Fatal("concurrent command did not advance published state")
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- eng.CloseWithError() }()
	<-eng.stop

	// Once Close starts, new saves and commands are rejected deterministically.
	if err := eng.SaveSnapshot(); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("SaveSnapshot while closing = %v, want ErrEngineClosed", err)
	}
	if _, err := eng.Submit(context.Background(), Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}}); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Submit while closing = %v, want ErrEngineClosed", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("rejected SaveSnapshot invoked persistence: calls=%d", calls.Load())
	}
	select {
	case err := <-closeDone:
		t.Fatalf("Close returned while SaveSnapshot in progress: %v", err)
	default:
	}
	if probe.closed.Load() {
		t.Fatal("WAL closed while SaveSnapshot in progress")
	}

	close(release)
	if err := <-saveDone; err != nil {
		t.Fatalf("in-progress SaveSnapshot: %v", err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("SaveSnapshot calls = %d, want 1", calls.Load())
	}
	if !probe.closed.Load() || probe.closeCalls.Load() != 1 {
		t.Fatalf("WAL close state invalid: closed=%v calls=%d", probe.closed.Load(), probe.closeCalls.Load())
	}
	orderMu.Lock()
	gotOrder := append([]string(nil), closeOrder...)
	gotCleanup := cleanupCalls
	orderMu.Unlock()
	if !reflect.DeepEqual(gotOrder, []string{"wal", "cleanup"}) {
		t.Fatalf("close order = %v, want [wal cleanup]", gotOrder)
	}
	if gotCleanup != 1 {
		t.Fatalf("cleanup calls = %d, want 1", gotCleanup)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(capturedState, loaded) {
		t.Fatal("snapshot did not linearize on the published state captured before the concurrent command")
	}
	if eng.Failure() != nil {
		t.Fatalf("unexpected fail-stop after snapshot/close: %v", eng.Failure())
	}
}

func TestStage36SnapshotCloseWaitsInProgressSave(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	cleanupCalls := atomic.Int32{}
	eng, probe := openSnapshotProbeEngine(t, path, func() error {
		cleanupCalls.Add(1)
		return nil
	})
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "wait-1", "wait-key-1", true, 1_000_000, 100))
	snapshotState := eng.StateSnapshot()

	originalFn := eng.saveSnapshotFn
	entered := make(chan struct{})
	release := make(chan struct{})
	walCheck := make(chan error, 1)
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		close(entered)
		<-release
		if probe.closed.Load() || probe.closeCalls.Load() != 0 {
			walCheck <- errors.New("WAL closed before in-progress snapshot finished")
		} else {
			walCheck <- nil
		}
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	saveDone := make(chan error, 1)
	go func() { saveDone <- eng.SaveSnapshot() }()
	<-entered

	closeDone := make(chan error, 1)
	go func() { closeDone <- eng.CloseWithError() }()
	<-eng.stop
	select {
	case err := <-closeDone:
		t.Fatalf("Close returned before in-progress SaveSnapshot completed: %v", err)
	default:
	}
	if probe.closed.Load() || cleanupCalls.Load() != 0 {
		t.Fatal("Close released WAL/cleanup while SaveSnapshot was in progress")
	}

	close(release)
	if err := <-walCheck; err != nil {
		t.Fatal(err)
	}
	if err := <-saveDone; err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if !probe.closed.Load() || probe.closeCalls.Load() != 1 || cleanupCalls.Load() != 1 {
		t.Fatalf("unexpected close accounting: closed=%v closeCalls=%d cleanup=%d",
			probe.closed.Load(), probe.closeCalls.Load(), cleanupCalls.Load())
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile after close: %v", err)
	}
	if !reflect.DeepEqual(snapshotState, loaded) {
		t.Fatal("snapshot completed by in-progress save does not match captured state")
	}
}

func TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "queued-1", "queued-key-1", true, 1_000_000, 100))

	originalFn := eng.saveSnapshotFn
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	save1 := make(chan error, 1)
	go func() { save1 <- eng.SaveSnapshot() }()
	<-entered

	save2Started := make(chan struct{})
	save2 := make(chan error, 1)
	go func() {
		close(save2Started)
		save2 <- eng.SaveSnapshot()
	}()
	<-save2Started
	for i := 0; i < 1000; i++ {
		runtime.Gosched()
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- eng.CloseWithError() }()
	<-eng.stop

	close(release)
	if err := <-save1; err != nil {
		t.Fatalf("in-progress SaveSnapshot: %v", err)
	}
	if err := <-save2; !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("queued SaveSnapshot error = %v, want ErrEngineClosed", err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("queued SaveSnapshot invoked persistence: calls=%d", calls.Load())
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if len(loaded.Orders) != 1 {
		t.Fatalf("snapshot orders = %d, want 1", len(loaded.Orders))
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() != filepath.Base(path) && entry.Name() != filepath.Base(SnapshotPathForWAL(path)) {
			t.Fatalf("unexpected leftover file after close: %s", entry.Name())
		}
	}
}

func TestStage36SnapshotConcurrentSavesNewestWins(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "newest-1", "newest-key-1", true, 1_000_000, 100))
	firstState := eng.StateSnapshot()

	originalFn := eng.saveSnapshotFn
	var active, maxActive, calls atomic.Int32
	var seqMu sync.Mutex
	var savedSeqs []uint64
	entered := make(chan struct{})
	release := make(chan struct{})
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		cur := active.Add(1)
		for {
			max := maxActive.Load()
			if cur <= max || maxActive.CompareAndSwap(max, cur) {
				break
			}
		}
		defer active.Add(-1)
		seqMu.Lock()
		savedSeqs = append(savedSeqs, state.Cursors.LastAppliedWALSequence)
		seqMu.Unlock()
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(1)
	go func() {
		defer wg.Done()
		errs[0] = eng.SaveSnapshot()
	}()
	<-entered

	submitCommand(t, eng, limitOrderCommand(2, "newest-2", "newest-key-2", true, 1_100_000, 100))
	newestState := eng.StateSnapshot()
	if newestState.Cursors.LastAppliedWALSequence <= firstState.Cursors.LastAppliedWALSequence {
		t.Fatal("new command did not advance published state")
	}

	save2Started := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		close(save2Started)
		errs[1] = eng.SaveSnapshot()
	}()
	<-save2Started
	for i := 0; i < 1000; i++ {
		runtime.Gosched()
	}
	close(release)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("save %d error: %v", i, err)
		}
	}
	if maxActive.Load() != 1 || calls.Load() != 2 {
		t.Fatalf("saves not serialized: maxActive=%d calls=%d", maxActive.Load(), calls.Load())
	}
	seqMu.Lock()
	gotSeqs := append([]uint64(nil), savedSeqs...)
	seqMu.Unlock()
	if len(gotSeqs) != 2 {
		t.Fatalf("saved sequence count = %d, want 2", len(gotSeqs))
	}
	if gotSeqs[0] != firstState.Cursors.LastAppliedWALSequence || gotSeqs[1] != newestState.Cursors.LastAppliedWALSequence {
		t.Fatalf("saved sequences = %v, want [%d %d]", gotSeqs,
			firstState.Cursors.LastAppliedWALSequence, newestState.Cursors.LastAppliedWALSequence)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(newestState, loaded) {
		t.Fatal("final snapshot does not match the newest published state")
	}
	if _, err := ledger.EncodeSnapshotPayload(loaded); err != nil {
		t.Fatalf("final snapshot invariants invalid: %v", err)
	}
}

func TestStage36SnapshotDoesNotBlockCommands(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "nb-1", "nb-key-1", true, 1_000_000, 100))
	stateAtSave := eng.StateSnapshot()

	originalFn := eng.saveSnapshotFn
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	saveDone := make(chan error, 1)
	go func() { saveDone <- eng.SaveSnapshot() }()
	<-entered

	query := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if query.Book == nil || len(query.Book.Bids) != 1 {
		t.Fatalf("query while snapshot blocked returned unexpected book: %+v", query.Book)
	}
	submitCommand(t, eng, limitOrderCommand(2, "nb-2", "nb-key-2", true, 1_100_000, 100))
	if got := eng.StateSnapshot(); len(got.Orders) != 2 {
		t.Fatalf("orders while snapshot blocked = %d, want 2", len(got.Orders))
	}
	select {
	case err := <-saveDone:
		t.Fatalf("SaveSnapshot returned while gated: %v", err)
	default:
	}
	close(release)
	if err := <-saveDone; err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(stateAtSave, loaded) {
		t.Fatal("blocked SaveSnapshot did not capture its linearized published state")
	}
}

func TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "dsu-1", "dsu-key-1", true, 1_000_000, 100))
	originalFn := eng.saveSnapshotFn
	eng.saveSnapshotFn = func(string, *ledger.StateStore) error {
		return fmt.Errorf("ledger snapshot: %w: injected directory sync failure", ledger.ErrSnapshotDirSyncUncertain)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	if err := eng.SaveSnapshot(); !errors.Is(err, ledger.ErrSnapshotDirSyncUncertain) {
		t.Fatalf("SaveSnapshot error = %v, want ErrSnapshotDirSyncUncertain", err)
	}
	if eng.Failure() != nil {
		t.Fatalf("directory sync uncertainty must not fail-stop engine: %v", eng.Failure())
	}
	submitCommand(t, eng, limitOrderCommand(2, "dsu-2", "dsu-key-2", true, 1_100_000, 100))
	if got := eng.StateSnapshot(); len(got.Orders) != 2 {
		t.Fatalf("online commands affected by snapshot dir sync error: orders=%d", len(got.Orders))
	}
	if eng.Failure() != nil {
		t.Fatalf("unexpected fail-stop after online command: %v", eng.Failure())
	}
}

func TestStage36SnapshotCloseQueuedCommandsThenWAL(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	var orderMu sync.Mutex
	var order []string
	cleanupCalls := 0
	eng, probe := openSnapshotProbeEngine(t, path, func() error {
		orderMu.Lock()
		cleanupCalls++
		order = append(order, "cleanup")
		orderMu.Unlock()
		return nil
	})
	probe.onClose = func() {
		orderMu.Lock()
		order = append(order, "wal")
		orderMu.Unlock()
	}
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "cq-1", "cq-key-1", true, 1_000_000, 100))
	stateAtSave := eng.StateSnapshot()

	originalFn := eng.saveSnapshotFn
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	eng.saveSnapshotFn = func(snapshotPath string, state *ledger.StateStore) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return originalFn(snapshotPath, state)
	}
	defer func() { eng.saveSnapshotFn = originalFn }()

	saveDone := make(chan error, 1)
	go func() { saveDone <- eng.SaveSnapshot() }()
	<-entered

	queryReply := make(chan Reply, 1)
	queryCmd := Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}, Reply: queryReply}
	if err := eng.Enqueue(queryCmd); err != nil {
		t.Fatalf("Enqueue query: %v", err)
	}
	writeReply := make(chan Reply, 1)
	writeCmd := limitOrderCommand(2, "cq-2", "cq-key-2", true, 1_100_000, 100)
	writeCmd.Reply = writeReply
	if err := eng.Enqueue(writeCmd); err != nil {
		t.Fatalf("Enqueue write: %v", err)
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- eng.CloseWithError() }()
	<-eng.stop

	// Already enqueued commands must drain even though SaveSnapshot is still blocked.
	qRes, err := eng.Wait(context.Background(), queryReply)
	if err != nil || qRes.Err != nil {
		t.Fatalf("queued query result err=%v replyErr=%v", err, qRes.Err)
	}
	if qRes.Book == nil || len(qRes.Book.Bids) != 1 {
		t.Fatalf("queued query unexpected book: %+v", qRes.Book)
	}
	wRes, err := eng.Wait(context.Background(), writeReply)
	if err != nil || wRes.Err != nil {
		t.Fatalf("queued write result err=%v replyErr=%v", err, wRes.Err)
	}
	if got := eng.StateSnapshot(); len(got.Orders) != 2 {
		t.Fatalf("drained orders = %d, want 2", len(got.Orders))
	}
	select {
	case err := <-closeDone:
		t.Fatalf("Close returned before in-progress SaveSnapshot completed: %v", err)
	default:
	}
	if probe.closed.Load() {
		t.Fatal("WAL closed while SaveSnapshot in progress")
	}
	orderMu.Lock()
	preReleaseOrder := append([]string(nil), order...)
	orderMu.Unlock()
	if len(preReleaseOrder) != 0 {
		t.Fatalf("WAL/cleanup happened before snapshot finished: %v", preReleaseOrder)
	}

	close(release)
	if err := <-saveDone; err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	orderMu.Lock()
	gotOrder := append([]string(nil), order...)
	gotCleanup := cleanupCalls
	orderMu.Unlock()
	if !reflect.DeepEqual(gotOrder, []string{"wal", "cleanup"}) || gotCleanup != 1 {
		t.Fatalf("close order = %v cleanup=%d, want [wal cleanup] cleanup=1", gotOrder, gotCleanup)
	}
	loaded, err := ledger.LoadSnapshotFile(eng.SnapshotPath(), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(stateAtSave, loaded) {
		t.Fatal("snapshot written before queued write command does not match pre-command state")
	}
	records := strictWALRecords(t, path, cfg)
	if uint64(len(records)) != eng.StateSnapshot().Cursors.LastAppliedWALSequence {
		t.Fatalf("WAL records = %d, state cursor = %d", len(records), eng.StateSnapshot().Cursors.LastAppliedWALSequence)
	}
}

func TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease(t *testing.T) {
	walCloseErr := errors.New("injected WAL close error")
	cleanupErr := errors.New("injected cleanup error")
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	cleanupCalls := 0
	eng, probe := openSnapshotProbeEngine(t, path, func() error {
		cleanupCalls++
		return cleanupErr
	})
	probe.closeErr = walCloseErr

	if err := eng.CloseWithError(); !errors.Is(err, walCloseErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("CloseWithError = %v, want joined WAL close + cleanup errors", err)
	}
	if err := eng.CloseWithError(); !errors.Is(err, walCloseErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("second CloseWithError = %v, want same joined errors", err)
	}
	if probe.closeCalls.Load() != 1 || cleanupCalls != 1 {
		t.Fatalf("close not idempotent: walCloseCalls=%d cleanupCalls=%d", probe.closeCalls.Load(), cleanupCalls)
	}
	// Close must release the WAL exclusive lock.
	reopened, err := wal.OpenStrict(abs)
	if err != nil {
		t.Fatalf("OpenStrict after Close = %v, want lock released", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened WAL: %v", err)
	}
	// Snapshot saving remains rejected after close.
	if err := eng.SaveSnapshot(); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("SaveSnapshot after close = %v, want ErrEngineClosed", err)
	}
	if _, err := os.Stat(eng.SnapshotPath()); !os.IsNotExist(err) {
		t.Fatalf("SaveSnapshot after close created snapshot: %v", err)
	}
}
