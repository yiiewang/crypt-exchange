package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

const stage236CC9WaitLimit = 5 * time.Second

type stage236CC9Worker struct {
	done     chan struct{}
	mu       sync.Mutex
	err      error
	panicked any
	allowErr func(error) bool
}

func newStage236CC9Worker() *stage236CC9Worker {
	return &stage236CC9Worker{done: make(chan struct{})}
}

func (w *stage236CC9Worker) start(fn func() error) {
	go func() {
		var err error
		var panicked any
		defer func() {
			if r := recover(); r != nil {
				panicked = r
				err = fmt.Errorf("worker panicked: %v\n%s", r, debug.Stack())
			}
			w.mu.Lock()
			w.err = err
			w.panicked = panicked
			w.mu.Unlock()
			close(w.done)
		}()
		err = fn()
	}()
}

func (w *stage236CC9Worker) wait(timeout time.Duration) (err error, panicked any, finished bool) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-w.done:
		w.mu.Lock()
		err = w.err
		panicked = w.panicked
		w.mu.Unlock()
		return err, panicked, true
	case <-timer.C:
		return nil, nil, false
	}
}

func waitStage236CC9Worker(t *testing.T, w *stage236CC9Worker) error {
	t.Helper()
	err, panicked, finished := w.wait(stage236CC9WaitLimit)
	if !finished {
		t.Fatalf("worker did not return within %s", stage236CC9WaitLimit)
	}
	if panicked != nil {
		t.Fatalf("worker panicked: %v", err)
	}
	return err
}

type stage236CC9Gate struct {
	releaseOnce sync.Once
	releaseCh   chan struct{}
	enteredOnce sync.Once
	enteredCh   chan struct{}
	timeout     time.Duration
}

func newStage236CC9Gate(timeout time.Duration) *stage236CC9Gate {
	return &stage236CC9Gate{
		releaseCh: make(chan struct{}),
		enteredCh: make(chan struct{}),
		timeout:   timeout,
	}
}

func (g *stage236CC9Gate) release() {
	g.releaseOnce.Do(func() { close(g.releaseCh) })
}

func (g *stage236CC9Gate) signalEntered() {
	g.enteredOnce.Do(func() { close(g.enteredCh) })
}

func (g *stage236CC9Gate) waitRelease() error {
	timer := time.NewTimer(g.timeout)
	defer timer.Stop()
	select {
	case <-g.releaseCh:
		return nil
	case <-timer.C:
		return fmt.Errorf("snapshot hook gate wait timed out after %s", g.timeout)
	}
}

func waitStage236CC9Entered(t *testing.T, g *stage236CC9Gate) {
	t.Helper()
	timer := time.NewTimer(stage236CC9WaitLimit)
	defer timer.Stop()
	select {
	case <-g.enteredCh:
	case <-timer.C:
		t.Fatalf("timed out waiting for snapshot write hook entry after %s", stage236CC9WaitLimit)
	}
}

type stage236CC9Cleanup struct {
	t            *testing.T
	dir          string
	workers      []*stage236CC9Worker // SaveSnapshot workers first, then other workers
	releaseOnce  sync.Once
	releaseFn    func()
	closeFns     []func() error
	snapshotPath string
	checkTemp    bool
}

func newStage236CC9Cleanup(t *testing.T) *stage236CC9Cleanup {
	t.Helper()
	dir, err := os.MkdirTemp("", "crypto-exchange-c9-*")
	if err != nil {
		t.Fatalf("create C9 temp dir: %v", err)
	}
	h := &stage236CC9Cleanup{t: t, dir: dir, releaseFn: func() {}}
	t.Cleanup(h.cleanupAll)
	return h
}

func (h *stage236CC9Cleanup) addWorker(w *stage236CC9Worker) {
	h.workers = append(h.workers, w)
}

func (h *stage236CC9Cleanup) addCloser(fn func() error) {
	h.closeFns = append(h.closeFns, fn)
}

func (h *stage236CC9Cleanup) release() {
	h.releaseOnce.Do(h.releaseFn)
}

func (h *stage236CC9Cleanup) tempFilesBestEffort() []string {
	if h.snapshotPath == "" {
		return nil
	}
	entries, err := os.ReadDir(h.dir)
	if err != nil {
		return []string{fmt.Sprintf("read-dir-error:%v", err)}
	}
	prefix := testTempFilePrefix(h.snapshotPath)
	var temps []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			temps = append(temps, filepath.Join(h.dir, entry.Name()))
		}
	}
	return temps
}

// cleanupAll is registered once via t.Cleanup(cleanupAll). It intentionally
// never calls t.Fatal/Fatalf/FailNow; errors are collected via t.Errorf and
// cleanup continues through every safe step.
func (h *stage236CC9Cleanup) cleanupAll() {
	// 1) Release all gates (sync.Once-protected inside the gates).
	h.release()

	// 2) Boundedly wait for SaveSnapshot workers first, then any other workers;
	// check their recorded results (including recovered panics).
	allReturned := true
	for i, w := range h.workers {
		err, panicked, finished := w.wait(stage236CC9WaitLimit)
		if !finished {
			allReturned = false
			h.t.Errorf("cleanupAll: worker[%d] did not return within %s (gateReleased=true, engineClosers=%d, tempFiles=%v, dir=%s)",
				i, stage236CC9WaitLimit, len(h.closeFns), h.tempFilesBestEffort(), h.dir)
			continue
		}
		if panicked != nil {
			h.t.Errorf("cleanupAll: worker[%d] panicked: %v", i, err)
			continue
		}
		if err != nil && (w.allowErr == nil || !w.allowErr(err)) {
			h.t.Errorf("cleanupAll: worker[%d] returned error: %v", i, err)
		}
	}
	if !allReturned {
		// Do not remove the directory or close Engine resources while a worker
		// may still access them; report FAIL and preserve resources for diagnosis.
		h.t.Errorf("cleanupAll: FAIL: at least one worker is still running; preserving gateReleased=true, engineClosers=%d, tempFiles=%v, dir=%s (resources NOT reclaimed)",
			len(h.closeFns), h.tempFilesBestEffort(), h.dir)
		return
	}

	// 3) Check applicable temporary snapshot file cleanup.
	if h.checkTemp && h.snapshotPath != "" {
		entries, err := os.ReadDir(h.dir)
		if err != nil {
			h.t.Errorf("cleanupAll: read test dir %s: %v", h.dir, err)
		} else {
			prefix := testTempFilePrefix(h.snapshotPath)
			for _, entry := range entries {
				if strings.HasPrefix(entry.Name(), prefix) {
					h.t.Errorf("cleanupAll: leftover snapshot temp file: %s", filepath.Join(h.dir, entry.Name()))
				}
			}
		}
	}

	// 4) Close Engine resources, collecting every error without aborting.
	for i, fn := range h.closeFns {
		if fn == nil {
			continue
		}
		if err := fn(); err != nil {
			h.t.Errorf("cleanupAll: close engine[%d]: %v", i, err)
		}
	}

	// 5) Remove test directory only after all workers returned and close attempted.
	if err := os.RemoveAll(h.dir); err != nil {
		h.t.Errorf("cleanupAll: remove test dir %s: %v", h.dir, err)
	}
}

func TestStage236CC9CloseDuringBlockedSaveSnapshot(t *testing.T) {
	h := newStage236CC9Cleanup(t)
	path := filepath.Join(h.dir, "wal.log")
	h.snapshotPath = SnapshotPathForWAL(path)
	h.checkTemp = true
	eng := openTestEngine(t, path)
	h.addCloser(func() error { return eng.CloseWithError() })

	// Build old baseline Snapshot@1, then commit WAL batch 2.
	testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "c9-1-limit", "c9-1"))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("baseline SaveSnapshot@1: %v", err)
	}
	oldBytes, err := os.ReadFile(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("read baseline snapshot: %v", err)
	}
	baselineState := snapshotStateForAssertion(t, eng)
	testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "c9-1-market", "c9-1"))

	gate := newStage236CC9Gate(stage236CC9WaitLimit)
	h.releaseFn = gate.release
	hooks := defaultSnapshotHooks()
	origWrite := hooks.writeFile
	hooks.writeFile = func(f *os.File, data []byte) error {
		gate.signalEntered()
		if err := gate.waitRelease(); err != nil {
			return err
		}
		return origWrite(f, data)
	}
	eng.snapshotHooks = hooks

	saveWorker := newStage236CC9Worker()
	h.addWorker(saveWorker)
	saveWorker.start(func() error { return eng.SaveSnapshot() })
	waitStage236CC9Entered(t, gate)

	// Before releasing the gate: formal baseline@1 still intact.
	if after, err := os.ReadFile(eng.SnapshotPath()); err != nil || !bytes.Equal(after, oldBytes) {
		t.Fatalf("baseline snapshot changed before release: err=%v", err)
	}
	if oldLoaded, err := loadSnapshot(eng.SnapshotPath()); err != nil || oldLoaded.LastAppliedWALSequence != 1 {
		t.Fatalf("baseline snapshot invalid before release: seq=%v err=%v", oldLoaded.LastAppliedWALSequence, err)
	} else {
		assertStateGraph(t, oldLoaded)
		if err := checkStateEqual(baselineState, oldLoaded); err != nil {
			t.Fatalf("baseline snapshot state mismatch before release: %v", err)
		}
	}

	// Start Close while SaveSnapshot is blocked at writeFile; Close must not wait for it.
	closeWorker := newStage236CC9Worker()
	h.addWorker(closeWorker)
	closeWorker.start(func() error { return eng.CloseWithError() })
	if err := waitStage236CC9Worker(t, closeWorker); err != nil {
		t.Fatalf("CloseWithError while save blocked: %v", err)
	}

	// WAL lock must already be released while SaveSnapshot is still blocked.
	flagWAL, err := wal.Open(path)
	if err != nil {
		t.Fatalf("WAL lock not released after CloseWithError: %v", err)
	}
	if err := flagWAL.Close(); err != nil {
		t.Fatalf("close temporary validation WAL handle: %v", err)
	}
	select {
	case <-saveWorker.done:
		t.Fatal("SaveSnapshot returned before release gate while hook is blocked")
	default:
	}

	gate.release()
	if err := waitStage236CC9Worker(t, saveWorker); err != nil {
		t.Fatalf("SaveSnapshot after gate release: %v", err)
	}

	batches := readWALBatchesForTest(t, path)
	if len(batches) != 2 {
		t.Fatalf("WAL batches = %d want 2", len(batches))
	}
	prefix1 := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 1)
	prefix2 := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 2)
	if err := checkStateEqual(prefix1, baselineState); err != nil {
		t.Fatalf("baseline snapshot state mismatch vs independent WAL prefix@1: %v", err)
	}
	// Formal snapshot must now be new@2, not old@1.
	if after, err := os.ReadFile(h.snapshotPath); err != nil || bytes.Equal(after, oldBytes) {
		t.Fatalf("formal snapshot still old after successful save: err=%v", err)
	}
	assertStage236CSnapshotFileState(t, h.snapshotPath, 2, prefix2)
	assertStage236CNoSnapshotTemps(t, h.dir, h.snapshotPath)

	eng2 := openTestEngine(t, path)
	h.addCloser(func() error { return eng2.CloseWithError() })
	restored := snapshotStateForAssertion(t, eng2)
	assertStateGraph(t, restored)
	assertStateEqual(t, prefix2, restored)
	assertNoRematch(t, prefix2, restored)
	closeTestEngine(t, eng2)
}

func TestStage236CC9SaveSnapshotAfterCloseReturnsClosed(t *testing.T) {
	cases := []struct {
		name    string
		oldSnap bool
	}{
		{name: "no_snapshot", oldSnap: false},
		{name: "old_snapshot", oldSnap: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newStage236CC9Cleanup(t)
			path := filepath.Join(h.dir, "wal.log")
			h.snapshotPath = SnapshotPathForWAL(path)
			h.checkTemp = true
			eng := openTestEngine(t, path)
			h.addCloser(func() error { return eng.CloseWithError() })
			testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
			if tc.oldSnap {
				if err := eng.SaveSnapshot(); err != nil {
					t.Fatalf("SaveSnapshot old baseline: %v", err)
				}
			}
			testSubmit(t, eng, testMarketCmd(true, "4"))
			var oldBytes []byte
			var err error
			if tc.oldSnap {
				oldBytes, err = os.ReadFile(h.snapshotPath)
				if err != nil {
					t.Fatalf("read old snapshot: %v", err)
				}
			}
			walBefore, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read WAL before close: %v", err)
			}

			if err := eng.CloseWithError(); err != nil {
				t.Fatalf("CloseWithError: %v", err)
			}
			if err := eng.SaveSnapshot(); !errors.Is(err, ErrEngineClosed) {
				t.Fatalf("SaveSnapshot after Close error = %v want %v", err, ErrEngineClosed)
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, walBefore) {
				t.Fatalf("WAL changed after SaveSnapshot after Close: err=%v", err)
			}
			if tc.oldSnap {
				if after, err := os.ReadFile(h.snapshotPath); err != nil || !bytes.Equal(after, oldBytes) {
					t.Fatalf("old snapshot changed after SaveSnapshot after Close: err=%v", err)
				}
			} else if _, err := os.Stat(h.snapshotPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("snapshot created after SaveSnapshot after Close: err=%v", err)
			}
			assertStage236CNoSnapshotTemps(t, h.dir, h.snapshotPath)
			wFlag, openErr := wal.Open(path)
			if openErr != nil {
				t.Fatalf("WAL lock not released after Close: %v", openErr)
			}
			if err := wFlag.Close(); err != nil {
				t.Fatalf("close validation WAL: %v", err)
			}
			batches := readWALBatchesForTest(t, path)
			expected := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, len(batches))
			eng2 := openTestEngine(t, path)
			h.addCloser(func() error { return eng2.CloseWithError() })
			restored := snapshotStateForAssertion(t, eng2)
			assertStateGraph(t, restored)
			assertStateEqual(t, expected, restored)
			assertNoRematch(t, expected, restored)
			closeTestEngine(t, eng2)
		})
	}
}

func TestStage236CC9ConcurrentSaveAndCloseRace(t *testing.T) {
	h := newStage236CC9Cleanup(t)
	path := filepath.Join(h.dir, "wal.log")
	h.snapshotPath = SnapshotPathForWAL(path)
	h.checkTemp = true
	eng := openTestEngine(t, path)
	h.addCloser(func() error { return eng.CloseWithError() })
	baselineWallet := testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	_ = baselineWallet
	testSubmit(t, eng, testMarketCmd(true, "4"))

	gate := newStage236CC9Gate(stage236CC9WaitLimit)
	h.releaseFn = gate.release
	saveWorker := newStage236CC9Worker()
	saveWorker.allowErr = func(err error) bool { return errors.Is(err, ErrEngineClosed) }
	closeWorker := newStage236CC9Worker()
	h.addWorker(saveWorker)
	h.addWorker(closeWorker)

	saveWorker.start(func() error {
		if err := gate.waitRelease(); err != nil {
			return err
		}
		return eng.SaveSnapshot()
	})
	closeWorker.start(func() error {
		if err := gate.waitRelease(); err != nil {
			return err
		}
		return eng.CloseWithError()
	})
	gate.release()

	saveErr := waitStage236CC9Worker(t, saveWorker)
	closeErr := waitStage236CC9Worker(t, closeWorker)
	if closeErr != nil {
		t.Fatalf("CloseWithError race result: %v", closeErr)
	}
	if saveErr != nil && !errors.Is(saveErr, ErrEngineClosed) {
		t.Fatalf("SaveSnapshot race result = %v want nil or ErrEngineClosed", saveErr)
	}
	batches := readWALBatchesForTest(t, path)
	expected := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, len(batches))
	if saveErr == nil {
		loaded, err := loadSnapshot(h.snapshotPath)
		if err != nil {
			t.Fatalf("SaveSnapshot succeeded but snapshot unreadable: %v", err)
		}
		if loaded.LastAppliedWALSequence != expected.LastAppliedWALSequence {
			t.Fatalf("snapshot seq = %d want %d",
				loaded.LastAppliedWALSequence, expected.LastAppliedWALSequence)
		}
		assertStateGraph(t, loaded)
		if err := checkStateEqual(expected, loaded); err != nil {
			t.Fatalf("snapshot state after race mismatch: %v", err)
		}
	} else {
		if _, err := os.Stat(h.snapshotPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("snapshot exists despite ErrEngineClosed: err=%v", err)
		}
	}
	assertStage236CNoSnapshotTemps(t, h.dir, h.snapshotPath)
	eng2 := openTestEngine(t, path)
	h.addCloser(func() error { return eng2.CloseWithError() })
	restored := snapshotStateForAssertion(t, eng2)
	assertStateGraph(t, restored)
	assertStateEqual(t, expected, restored)
	assertNoRematch(t, expected, restored)
	closeTestEngine(t, eng2)
}

func TestStage236CC9SaveSnapshotDoesNotBlockCommands(t *testing.T) {
	h := newStage236CC9Cleanup(t)
	path := filepath.Join(h.dir, "wal.log")
	h.snapshotPath = SnapshotPathForWAL(path)
	h.checkTemp = true

	// Build and independently reference prefix@S0=2.
	eng := openTestEngine(t, path)
	testSubmit(t, eng, testLimitCmd(false, "10000", "100"))
	testSubmit(t, eng, testLimitCmd(true, "9500", "10"))
	closeTestEngine(t, eng)
	batches := readWALBatchesForTest(t, path)
	if len(batches) != 2 {
		t.Fatalf("initial WAL batches = %d want 2", len(batches))
	}
	prefix2 := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 2)

	eng = openTestEngine(t, path)
	h.addCloser(func() error { return eng.CloseWithError() })
	gate := newStage236CC9Gate(stage236CC9WaitLimit)
	h.releaseFn = gate.release
	hooks := defaultSnapshotHooks()
	origWrite := hooks.writeFile
	hooks.writeFile = func(f *os.File, data []byte) error {
		gate.signalEntered()
		if err := gate.waitRelease(); err != nil {
			return err
		}
		return origWrite(f, data)
	}
	eng.snapshotHooks = hooks

	saveWorker := newStage236CC9Worker()
	h.addWorker(saveWorker)
	saveWorker.start(func() error { return eng.SaveSnapshot() })
	waitStage236CC9Entered(t, gate)

	// Fixed-order, order-independent commands submitted while Save is blocked.
	commands := []Command{
		testWithIdem(testLimitCmd(true, "9000", "1"), "c9-4-a", "c9-4"),
		testWithIdem(testLimitCmd(true, "8900", "2"), "c9-4-b", "c9-4"),
		testWithIdem(testLimitCmd(true, "8800", "3"), "c9-4-c", "c9-4"),
		testWithIdem(testLimitCmd(true, "8700", "4"), "c9-4-d", "c9-4"),
	}
	replies := make([]Reply, len(commands))
	cmdWorker := newStage236CC9Worker()
	h.addWorker(cmdWorker)
	cmdWorker.start(func() error {
		for i, cmd := range commands {
			reply, err := eng.Submit(context.Background(), cmd)
			if err != nil {
				return fmt.Errorf("submit command %d: %w", i, err)
			}
			if reply.OrderID == 0 || reply.Err != nil {
				return fmt.Errorf("command %d unexpected reply: %+v", i, reply)
			}
			replies[i] = reply
		}
		return nil
	})
	if err := waitStage236CC9Worker(t, cmdWorker); err != nil {
		t.Fatalf("commands during blocked SaveSnapshot failed: %v", err)
	}
	select {
	case <-saveWorker.done:
		t.Fatal("SaveSnapshot completed before gate release")
	default:
	}

	gate.release()
	if err := waitStage236CC9Worker(t, saveWorker); err != nil {
		t.Fatalf("SaveSnapshot after release: %v", err)
	}
	closeTestEngine(t, eng)

	batches = readWALBatchesForTest(t, path)
	if len(batches) != 6 {
		t.Fatalf("WAL batches after tail commands = %d want 6", len(batches))
	}
	expected6 := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 6)
	loaded, err := loadSnapshot(h.snapshotPath)
	if err != nil {
		t.Fatalf("load snapshot@S0: %v", err)
	}
	if loaded.LastAppliedWALSequence != 2 {
		t.Fatalf("snapshot seq = %d want 2", loaded.LastAppliedWALSequence)
	}
	assertStateGraph(t, loaded)
	if err := checkStateEqual(prefix2, loaded); err != nil {
		t.Fatalf("snapshot captured state mismatch vs prefix@2: %v", err)
	}
	assertStage236CNoSnapshotTemps(t, h.dir, h.snapshotPath)

	eng2 := openTestEngine(t, path)
	h.addCloser(func() error { return eng2.CloseWithError() })
	restored := snapshotStateForAssertion(t, eng2)
	assertStateGraph(t, restored)
	assertStateEqual(t, expected6, restored)
	assertNoRematch(t, expected6, restored)
	if restored.LastAppliedWALSequence != 6 || len(restored.Orders) != 6 {
		t.Fatalf("restored final state mismatch: %+v", restored)
	}
	closeTestEngine(t, eng2)
}

func TestStage236CC9MultipleConcurrentSavesAndCommands(t *testing.T) {
	h := newStage236CC9Cleanup(t)
	path := filepath.Join(h.dir, "wal.log")
	h.snapshotPath = SnapshotPathForWAL(path)
	h.checkTemp = true

	eng := openTestEngine(t, path)
	testSubmit(t, eng, testLimitCmd(false, "10000", "100")) // S0=1
	closeTestEngine(t, eng)
	initialBatches := readWALBatchesForTest(t, path)
	if len(initialBatches) != 1 {
		t.Fatalf("initial WAL batches = %d want 1", len(initialBatches))
	}
	s0 := uint64(1)

	eng = openTestEngine(t, path)
	h.addCloser(func() error { return eng.CloseWithError() })

	const saveCount = 3
	saveGates := make([]*stage236CC9Gate, saveCount)
	for i := range saveGates {
		saveGates[i] = newStage236CC9Gate(stage236CC9WaitLimit)
	}
	// Cleanup releases all gates via sync.Once.
	h.releaseFn = func() {
		for _, g := range saveGates {
			g.release()
		}
	}

	var hookMu sync.Mutex
	writeIndex := 0
	activeSaves := 0
	maxActive := 0
	capturedStates := make([]*domain.StateStore, saveCount)
	capturedSeqs := make([]uint64, saveCount)
	hooks := defaultSnapshotHooks()
	origWrite := hooks.writeFile
	hooks.writeFile = func(f *os.File, data []byte) error {
		if len(data) < SnapshotHeaderSize {
			return fmt.Errorf("snapshot record too short: %d", len(data))
		}
		loaded, err := decodeSnapshotPayload(data[SnapshotHeaderSize:])
		if err != nil {
			return err
		}
		state := loaded.Clone()
		hookMu.Lock()
		idx := writeIndex
		writeIndex++
		if idx >= saveCount {
			hookMu.Unlock()
			return fmt.Errorf("unexpected extra snapshot write #%d", idx)
		}
		activeSaves++
		if activeSaves > maxActive {
			maxActive = activeSaves
		}
		capturedStates[idx] = state
		capturedSeqs[idx] = state.LastAppliedWALSequence
		gate := saveGates[idx]
		hookMu.Unlock()

		gate.signalEntered()
		if err := gate.waitRelease(); err != nil {
			hookMu.Lock()
			activeSaves--
			hookMu.Unlock()
			return err
		}
		writeErr := origWrite(f, data)
		hookMu.Lock()
		activeSaves--
		hookMu.Unlock()
		return writeErr
	}
	eng.snapshotHooks = hooks

	// First save starts first and blocks at writeFile holding state@S0.
	saveWorkers := make([]*stage236CC9Worker, saveCount)
	saveWorkers[0] = newStage236CC9Worker()
	h.addWorker(saveWorkers[0])
	saveWorkers[0].start(func() error { return eng.SaveSnapshot() })
	waitStage236CC9Entered(t, saveGates[0])
	if capturedSeqs[0] != s0 {
		t.Fatalf("first save captured seq = %d want S0=%d", capturedSeqs[0], s0)
	}

	// While first save is blocked, start remaining SaveSnapshots (queued on
	// snapshotMu) and a single deterministic command goroutine.
	commands := []Command{
		testWithIdem(testLimitCmd(true, "9000", "1"), "c9-5-a", "c9-5"),
		testWithIdem(testLimitCmd(true, "8900", "2"), "c9-5-b", "c9-5"),
		testWithIdem(testLimitCmd(true, "8800", "3"), "c9-5-c", "c9-5"),
		testWithIdem(testLimitCmd(true, "8700", "4"), "c9-5-d", "c9-5"),
	}
	replies := make([]Reply, len(commands))
	cmdWorker := newStage236CC9Worker()
	cmdWorker.start(func() error {
		for i, cmd := range commands {
			reply, err := eng.Submit(context.Background(), cmd)
			if err != nil {
				return fmt.Errorf("submit command %d: %w", i, err)
			}
			if reply.OrderID == 0 || reply.Err != nil {
				return fmt.Errorf("command %d unexpected reply: %+v", i, reply)
			}
			replies[i] = reply
		}
		return nil
	})
	for i := 1; i < saveCount; i++ {
		saveWorkers[i] = newStage236CC9Worker()
		h.addWorker(saveWorkers[i])
		saveWorkers[i].start(func() error { return eng.SaveSnapshot() })
	}
	h.addWorker(cmdWorker)

	// Wait for commands to complete while first save gate is still blocked.
	if err := waitStage236CC9Worker(t, cmdWorker); err != nil {
		t.Fatalf("commands during first blocked save failed: %v", err)
	}
	hookMu.Lock()
	if maxActive != 1 || activeSaves != 1 {
		hookMu.Unlock()
		t.Fatalf("snapshot write active=%d maxActive=%d want active=1 maxActive=1", activeSaves, maxActive)
	}
	hookMu.Unlock()

	// Serialize gates deterministically: release save 0 -> wait entry 1 ->
	// release 1 -> wait entry 2 -> release 2.
	for i := 0; i < saveCount; i++ {
		if i > 0 {
			waitStage236CC9Entered(t, saveGates[i])
		}
		saveGates[i].release()
	}
	for i, w := range saveWorkers {
		if err := waitStage236CC9Worker(t, w); err != nil {
			t.Fatalf("save worker %d: %v", i, err)
		}
	}
	closeTestEngine(t, eng)

	hookMu.Lock()
	finalMaxActive := maxActive
	finalWriteIndex := writeIndex
	states := append([]*domain.StateStore(nil), capturedStates...)
	seqs := append([]uint64(nil), capturedSeqs...)
	hookMu.Unlock()
	if finalWriteIndex != saveCount {
		t.Fatalf("snapshot write calls = %d want %d", finalWriteIndex, saveCount)
	}
	if finalMaxActive != 1 {
		t.Fatalf("max concurrent snapshot writes = %d want 1", finalMaxActive)
	}
	batches := readWALBatchesForTest(t, path)
	if len(batches) != 5 {
		t.Fatalf("final WAL batches = %d want 5", len(batches))
	}
	full := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 5)
	for i := 0; i < saveCount; i++ {
		if i > 0 && seqs[i] < seqs[i-1] {
			t.Fatalf("captured seqs not monotonic: %v", seqs)
		}
		if seqs[i] > 5 || seqs[i] < s0 {
			t.Fatalf("captured seq[%d]=%d out of range", i, seqs[i])
		}
		prefix := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, int(seqs[i]))
		assertStateGraph(t, states[i])
		if err := checkStateEqual(prefix, states[i]); err != nil {
			t.Fatalf("captured snapshot[%d] state mismatch for seq=%d: %v", i, seqs[i], err)
		}
	}
	if seqs[0] != s0 || seqs[saveCount-1] != 5 {
		t.Fatalf("unexpected captured sequence progression: %v", seqs)
	}
	loadedFinal, err := loadSnapshot(h.snapshotPath)
	if err != nil {
		t.Fatalf("load final snapshot: %v", err)
	}
	if loadedFinal.LastAppliedWALSequence != seqs[saveCount-1] {
		t.Fatalf("final snapshot seq = %d want max captured %d",
			loadedFinal.LastAppliedWALSequence, seqs[saveCount-1])
	}
	assertStateGraph(t, loadedFinal)
	if err := checkStateEqual(states[saveCount-1], loadedFinal); err != nil {
		t.Fatalf("final snapshot mismatch vs last captured write: %v", err)
	}
	if err := checkStateEqual(full, loadedFinal); err != nil {
		t.Fatalf("final snapshot mismatch vs full reference@5: %v", err)
	}
	assertStage236CNoSnapshotTemps(t, h.dir, h.snapshotPath)

	eng2 := openTestEngine(t, path)
	h.addCloser(func() error { return eng2.CloseWithError() })
	restored := snapshotStateForAssertion(t, eng2)
	assertStateGraph(t, restored)
	assertStateEqual(t, full, restored)
	assertNoRematch(t, full, restored)
	closeTestEngine(t, eng2)
}

// Deterministic replacement helper used by the legacy test name in
// snapshot_test.go (which previously used time.Sleep).
func stage236CRunLegacyConcurrentSaveSnapshotDeterministic(t *testing.T) {
	t.Helper()
	h := newStage236CC9Cleanup(t)
	path := filepath.Join(h.dir, "wal.log")
	h.snapshotPath = SnapshotPathForWAL(path)
	h.checkTemp = true
	eng := openTestEngine(t, path)
	h.addCloser(func() error { return eng.CloseWithError() })
	testSubmit(t, eng, testLimitCmd(true, "10000", "1"))

	gate := newStage236CC9Gate(stage236CC9WaitLimit)
	h.releaseFn = gate.release
	hooks := defaultSnapshotHooks()
	origWrite := hooks.writeFile
	var hookMu sync.Mutex
	activeSaves := 0
	maxActive := 0
	hooks.writeFile = func(f *os.File, data []byte) error {
		hookMu.Lock()
		activeSaves++
		if activeSaves > maxActive {
			maxActive = activeSaves
		}
		hookMu.Unlock()
		gate.signalEntered()
		if err := gate.waitRelease(); err != nil {
			hookMu.Lock()
			activeSaves--
			hookMu.Unlock()
			return err
		}
		writeErr := origWrite(f, data)
		hookMu.Lock()
		activeSaves--
		hookMu.Unlock()
		return writeErr
	}
	eng.snapshotHooks = hooks

	save1 := newStage236CC9Worker()
	h.addWorker(save1)
	save1.start(func() error { return eng.SaveSnapshot() })
	waitStage236CC9Entered(t, gate)
	testSubmit(t, eng, testLimitCmd(true, "9000", "1"))
	stated := snapshotStateForAssertion(t, eng)
	if stated.LastAppliedWALSequence != 2 {
		t.Fatalf("newest state WAL sequence = %d want 2", stated.LastAppliedWALSequence)
	}
	save2 := newStage236CC9Worker()
	h.addWorker(save2)
	save2.start(func() error { return eng.SaveSnapshot() })
	gate.release()
	if err := waitStage236CC9Worker(t, save1); err != nil {
		t.Fatalf("first SaveSnapshot: %v", err)
	}
	if err := waitStage236CC9Worker(t, save2); err != nil {
		t.Fatalf("second SaveSnapshot: %v", err)
	}
	hookMu.Lock()
	maxConcurrent := maxActive
	hookMu.Unlock()
	if maxConcurrent != 1 {
		t.Fatalf("max concurrent snapshot writes = %d want 1", maxConcurrent)
	}
	loaded, err := loadSnapshot(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	assertStateEqual(t, stated, loaded)
	closeTestEngine(t, eng)
	_ = wal.ErrClosed
}
