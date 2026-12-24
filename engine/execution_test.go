package engine

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

type instrumentedWAL struct {
	*wal.WAL
	appendCalls    atomic.Int64
	failAppend     atomic.Bool
	appendSeqDiff  atomic.Int64
	nextSeqValue   atomic.Uint64
	lastSeqEnabled atomic.Bool
	lastSeqValue   atomic.Uint64
}

func (w *instrumentedWAL) AppendExpected(expected uint64, batch wal.EventBatch) (uint64, error) {
	w.appendCalls.Add(1)
	if w.failAppend.Load() {
		return 0, errors.New("injected append failure")
	}
	if diff := w.appendSeqDiff.Load(); diff != 0 {
		seq, err := w.WAL.AppendExpected(expected, batch)
		if err != nil {
			return 0, err
		}
		return uint64(int64(seq) + diff), nil
	}
	return w.WAL.AppendExpected(expected, batch)
}

func (w *instrumentedWAL) NextSequence() (uint64, error) {
	if value := w.nextSeqValue.Load(); value != 0 {
		return value, nil
	}
	return w.WAL.NextSequence()
}

func (w *instrumentedWAL) LastWALSequence() uint64 {
	if w.lastSeqEnabled.Load() {
		return w.lastSeqValue.Load()
	}
	return w.WAL.LastWALSequence()
}

func openInstrumentedEngine(t *testing.T, cfg EngineConfig) (*Engine, *instrumentedWAL, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	realWAL, err := wal.OpenStrict(abs)
	if err != nil {
		t.Fatalf("OpenStrict: %v", err)
	}
	iw := &instrumentedWAL{WAL: realWAL}
	eng, err := newEngineFromWAL(iw, cfg, SnapshotPathForWAL(abs), nil, nil)
	if err != nil {
		t.Fatalf("newEngineFromWAL: %v", err)
	}
	t.Cleanup(func() { _ = eng.CloseWithError() })
	return eng, iw, abs
}

func TestStage36IdempotencyReplayNoWAL(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	cmd := limitOrderCommand(2, "replay-limit", "replay-key", true, 1_000_000, 100)
	first := submitCommand(t, eng, cmd)
	if first.IdempotentReplay || first.OrderID != 1 {
		t.Fatalf("unexpected first reply: %+v", first)
	}
	before := eng.StateSnapshot()
	callsBefore := iw.appendCalls.Load()

	replay := submitCommand(t, eng, cmd)
	if !replay.IdempotentReplay {
		t.Fatal("expected IdempotentReplay=true")
	}
	if replay.OrderID != first.OrderID || replay.WALSequence != first.WALSequence ||
		replay.CommandSequence != first.CommandSequence ||
		replay.EventSequenceStart != first.EventSequenceStart || replay.EventSequenceEnd != first.EventSequenceEnd {
		t.Fatalf("replay fields differ: first=%+v replay=%+v", first, replay)
	}
	if replay.OriginalResponseSummary == nil || *replay.OriginalResponseSummary != *first.OriginalResponseSummary {
		t.Fatalf("replay response summary mismatch: %+v", replay.OriginalResponseSummary)
	}
	if iw.appendCalls.Load() != callsBefore {
		t.Fatalf("replay wrote WAL: calls %d -> %d", callsBefore, iw.appendCalls.Load())
	}
	after := eng.StateSnapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("replay changed state")
	}

	// FZ-02: permanent retention, no expiry filtering/cleanup path.
	key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: wal.CommandPlaceLimit, Key: cmd.IdempotencyKey}
	record, ok := after.IdempotencyIndex[key]
	if !ok {
		t.Fatal("idempotency record missing")
	}
	if record.Result.ExpiresAt != nil || record.Result.RetentionPolicy != wal.RetentionPolicyPermanent {
		t.Fatalf("unexpected retention fields: %+v", record.Result)
	}
	if record.Result.ExecutionStatus != wal.ExecutionSucceeded {
		t.Fatalf("unexpected status: %q", record.Result.ExecutionStatus)
	}
}

func TestStage36IdempotencyConflictRejected(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	cmd := limitOrderCommand(2, "conflict-limit", "conflict-key", true, 1_000_000, 100)
	submitCommand(t, eng, cmd)
	before := eng.StateSnapshot()
	callsBefore := iw.appendCalls.Load()

	conflict := limitOrderCommand(2, "conflict-limit", "conflict-key", true, 1_100_000, 100)
	_, err := submitCommandRaw(t, eng, conflict)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict error = %v, want ErrIdempotencyConflict", err)
	}
	if iw.appendCalls.Load() != callsBefore {
		t.Fatal("conflict wrote WAL")
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("conflict changed state")
	}
	if eng.Failure() != nil {
		t.Fatalf("conflict must not fail-stop: %v", eng.Failure())
	}
}

// TestStage36FZ05IdempotencyScopeIndependent verifies FZ-05 idempotency Scope
// is independent from Envelope Scope: the same client/key under PLACE_LIMIT and
// CREATE_ACCOUNT persists two distinct records and each replays its own result.
func TestStage36FZ05IdempotencyScopeIndependent(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	// Same (client, key) under PLACE_LIMIT and CREATE_ACCOUNT must be independent.
	place := limitOrderCommand(2, "scope-cid", "shared-key", true, 1_000_000, 100)
	place.ClientID = "shared-client"
	place.RequestID = "shared-req"
	placeReply := submitCommand(t, eng, place)
	create := Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 8, AccountType: wal.AccountUser},
		IdempotencyKey: "shared-key", ClientID: "shared-client", RequestID: "shared-req",
	}
	createReply := submitCommand(t, eng, create)
	if !placeReply.IdempotentReplay && placeReply.WALSequence == 0 {
		t.Fatalf("unexpected place reply: %+v", placeReply)
	}
	if createReply.WALSequence == 0 || createReply.ManagementResult == nil {
		t.Fatalf("unexpected create reply: %+v", createReply)
	}
	state := eng.StateSnapshot()
	placeKey := ledger.IdempotencyKey{ClientID: "shared-client", Scope: wal.CommandPlaceLimit, Key: "shared-key"}
	createKey := ledger.IdempotencyKey{ClientID: "shared-client", Scope: wal.CommandCreateAccount, Key: "shared-key"}
	if _, ok := state.IdempotencyIndex[placeKey]; !ok {
		t.Fatal("missing place scope record")
	}
	if _, ok := state.IdempotencyIndex[createKey]; !ok {
		t.Fatal("missing create account scope record")
	}
	replayPlace := submitCommand(t, eng, place)
	if !replayPlace.IdempotentReplay || replayPlace.WALSequence != placeReply.WALSequence {
		t.Fatalf("place replay mismatch: %+v", replayPlace)
	}
	replayCreate := submitCommand(t, eng, create)
	if !replayCreate.IdempotentReplay || replayCreate.WALSequence != createReply.WALSequence {
		t.Fatalf("create replay mismatch: %+v", replayCreate)
	}
}

func TestStage36OrderRejectedIdempotencyPersisted(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	cmd := marketOrderCommand(2, "rejected-mkt", "reject-key", true, 100)
	reply, err := submitCommandRaw(t, eng, cmd)
	if !errors.Is(err, ErrInsufficientLiquidity) {
		t.Fatalf("market rejection error = %v, want ErrInsufficientLiquidity", err)
	}
	if reply.OrderID != 1 || reply.IdempotentReplay {
		t.Fatalf("unexpected rejection reply: %+v", reply)
	}
	if reply.OriginalResponseSummary == nil ||
		reply.OriginalResponseSummary.HTTPStatus != 400 ||
		reply.OriginalResponseSummary.Outcome != "REJECTED" ||
		reply.OriginalResponseSummary.Message != "INSUFFICIENT_LIQUIDITY" {
		t.Fatalf("unexpected rejection summary: %+v", reply.OriginalResponseSummary)
	}
	if reply.MatchesSummary == nil || len(reply.MatchesSummary) != 0 {
		t.Fatalf("rejected MatchesSummary must be non-nil empty, got %#v", reply.MatchesSummary)
	}
	state := eng.StateSnapshot()
	order, ok := state.Orders[1]
	if !ok || order.Status != ledger.OrderRejected || order.ReservationID != 0 {
		t.Fatalf("unexpected rejected order: %+v ok=%v", order, ok)
	}
	if state.Cursors.NextOrderID != 2 || state.Cursors.NextReservationID != 1 ||
		state.Cursors.NextTradeID != 1 || state.Cursors.NextJournalID != 5 {
		t.Fatalf("rejected order consumed reservation/trade cursors: %+v", state.Cursors)
	}
	key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: wal.CommandPlaceMarket, Key: cmd.IdempotencyKey}
	if _, ok := state.IdempotencyIndex[key]; !ok {
		t.Fatal("OrderRejected was not persisted in IdempotencyIndex")
	}
	if len(state.Reservations) != 0 || len(state.Trades) != 0 {
		t.Fatalf("rejected order created reservations/trades")
	}
	before := eng.StateSnapshot()
	replay, err := submitCommandRaw(t, eng, cmd)
	if !errors.Is(err, ErrInsufficientLiquidity) {
		t.Fatalf("replay rejection error = %v", err)
	}
	if !replay.IdempotentReplay || replay.OrderID != 1 {
		t.Fatalf("unexpected replay: %+v", replay)
	}
	if replay.OriginalResponseSummary == nil || *replay.OriginalResponseSummary != *reply.OriginalResponseSummary {
		t.Fatalf("replay summary mismatch: %+v", replay.OriginalResponseSummary)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("rejected order replay changed state")
	}
}

func TestStage36CommandRejectionNotPersisted(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()

	cases := []Command{
		limitOrderCommand(99, "no-account", "no-account-key", true, 1_000_000, 100),
		limitOrderCommand(2, "no-funds", "no-funds-key", true, 1_000_000, 1_000_000_000_000),
		func() Command {
			c := limitOrderCommand(2, "bad-metadata", "bad-metadata-key", true, 1_000_000, 100)
			c.RequestID = ""
			return c
		}(),
	}
	for i, cmd := range cases {
		if _, err := submitCommandRaw(t, eng, cmd); err == nil {
			t.Fatalf("case %d unexpectedly succeeded", i)
		}
		if !reflect.DeepEqual(before, eng.StateSnapshot()) {
			t.Fatalf("case %d rejection changed state", i)
		}
	}
	if eng.Failure() != nil {
		t.Fatalf("command-level rejections must not fail-stop: %v", eng.Failure())
	}
}

func TestStage36CapacityLimitAdmission(t *testing.T) {
	cfg := defaultTestEngineConfig()
	cfg.MaxIdempotencyEntries = 12 // 11 bootstrap commands + 1 order fill the capacity
	eng := newTestEngineWithConfig(t, cfg)
	bootstrapTrading(t, eng)
	first := limitOrderCommand(2, "cap-1", "cap-key-1", true, 1_000_000, 100)
	submitCommand(t, eng, first)
	before := eng.StateSnapshot()
	if len(before.IdempotencyIndex) != 12 {
		t.Fatalf("index size = %d, want 12", len(before.IdempotencyIndex))
	}

	second := limitOrderCommand(2, "cap-2", "cap-key-2", true, 1_000_000, 100)
	_, err := submitCommandRaw(t, eng, second)
	if !errors.Is(err, ledger.ErrResourceLimit) {
		t.Fatalf("capacity error = %v, want ErrResourceLimit", err)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("capacity rejection changed state")
	}
	if eng.Failure() != nil {
		t.Fatalf("capacity rejection must not fail-stop: %v", eng.Failure())
	}
	// Existing keys still replay while at capacity.
	replay := submitCommand(t, eng, first)
	if !replay.IdempotentReplay || replay.OrderID != 1 {
		t.Fatalf("replay at capacity failed: %+v", replay)
	}
}

func newTestEngineWithConfig(t *testing.T, cfg EngineConfig) *Engine {
	t.Helper()
	eng, err := NewEngineWithConfig(cfg)
	if err != nil {
		t.Fatalf("NewEngineWithConfig: %v", err)
	}
	t.Cleanup(func() { _ = eng.CloseWithError() })
	return eng
}

func TestStage36ConcurrentSameKeySingleWAL(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	cmd := limitOrderCommand(2, "same-key-cid", "same-key-concurrent", true, 1_000_000, 100)
	start := make(chan struct{})
	replies := make([]Reply, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			replies[i], errs[i] = eng.Submit(context.Background(), cmd)
		}(i)
	}
	callsBefore := iw.appendCalls.Load()
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil {
			t.Fatalf("reply %d error: %v", i, errs[i])
		}
	}
	if iw.appendCalls.Load()-callsBefore != 1 {
		t.Fatalf("append calls delta = %d, want 1", iw.appendCalls.Load()-callsBefore)
	}
	if replies[0].OrderID != 1 || replies[1].OrderID != 1 || replies[0].WALSequence != replies[1].WALSequence {
		t.Fatalf("unexpected replies: %+v / %+v", replies[0], replies[1])
	}
	if replies[0].IdempotentReplay == replies[1].IdempotentReplay {
		t.Fatalf("expected exactly one replay: %+v / %+v", replies[0], replies[1])
	}
	state := eng.StateSnapshot()
	if state.Cursors.LastAppliedWALSequence != 12 {
		t.Fatalf("WAL sequence = %d, want 12 (11 bootstrap + 1 order)", state.Cursors.LastAppliedWALSequence)
	}
	if len(state.Orders) != 1 {
		t.Fatalf("order count = %d, want 1", len(state.Orders))
	}
}

func TestStage36ConcurrentSameKeyDifferentHash(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	first := limitOrderCommand(2, "concurrent-cid", "same-key-diff-hash", true, 1_000_000, 100)
	second := limitOrderCommand(2, "concurrent-cid", "same-key-diff-hash", true, 1_100_000, 100)
	start := make(chan struct{})
	type result struct {
		reply Reply
		err   error
	}
	results := make([]result, 2)
	var wg sync.WaitGroup
	for i, cmd := range []Command{first, second} {
		wg.Add(1)
		go func(i int, cmd Command) {
			defer wg.Done()
			<-start
			reply, err := eng.Submit(context.Background(), cmd)
			results[i] = result{reply: reply, err: err}
		}(i, cmd)
	}
	close(start)
	wg.Wait()
	success, conflict := 0, 0
	for _, res := range results {
		switch {
		case res.err == nil:
			success++
		case errors.Is(res.err, ErrIdempotencyConflict):
			conflict++
		default:
			t.Fatalf("unexpected error: %v", res.err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d, want 1/1", success, conflict)
	}
	if got := eng.StateSnapshot().Cursors.LastAppliedWALSequence; got != 12 {
		t.Fatalf("WAL sequence = %d, want 12", got)
	}
}

func TestStage36ApplyBeforeWAL(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	eng.applyFn = func(*ledger.StateStore, wal.EventBatch, uint64) (*ledger.StateStore, error) {
		return nil, ledger.ErrInvalidState
	}
	before := eng.StateSnapshot()
	callsBefore := iw.appendCalls.Load()
	_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "apply-fail", "apply-fail-key", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("apply failure error = %v, want fail-stop", err)
	}
	if iw.appendCalls.Load() != callsBefore {
		t.Fatalf("WAL appended despite Apply failure: %d -> %d", callsBefore, iw.appendCalls.Load())
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("Apply failure changed published state")
	}
	if eng.Failure() == nil {
		t.Fatal("expected fail-stop state")
	}
}

// TestStage36FZ10FailedAppendNoPublish verifies FZ-10 failure injection at the
// WAL AppendExpected boundary: the command fail-stops, returns ErrEngineFailed/
// ErrInternalState, does not publish a candidate, rejects later writes without
// another append, and keeps read-only GetBook available on the last published
// state. This is a function/interface-level fault, not real disk failure.
func TestStage36FZ10FailedAppendNoPublish(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()
	callsBefore := iw.appendCalls.Load()
	iw.failAppend.Store(true)

	reply, err := submitCommandRaw(t, eng, limitOrderCommand(2, "append-fail", "append-fail-key", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("append failure error = %v, want fail-stop", err)
	}
	if reply.Err == nil {
		t.Fatal("expected fail-stop reply error")
	}
	if iw.appendCalls.Load()-callsBefore != 1 {
		t.Fatalf("append calls delta = %d, want 1", iw.appendCalls.Load()-callsBefore)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("failed append published a candidate")
	}
	// Subsequent writes return the same fail-stop error; queries stay read-only.
	_, err2 := submitCommandRaw(t, eng, limitOrderCommand(2, "after-fail", "after-fail-key", true, 1_000_000, 100))
	if !errors.Is(err2, ErrEngineFailed) {
		t.Fatalf("subsequent write error = %v, want fail-stop", err2)
	}
	if iw.appendCalls.Load()-callsBefore != 1 {
		t.Fatal("fail-stop write attempted WAL append")
	}
	bookReply := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if bookReply.Book == nil {
		t.Fatal("GetBook after fail-stop returned nil book")
	}
}

func TestStage36FailStopOnSequenceMismatch(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()
	iw.appendSeqDiff.Store(1)
	_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "seq-mismatch", "seq-mismatch-key", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("sequence mismatch error = %v, want fail-stop", err)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("sequence mismatch published candidate")
	}
	if eng.Failure() == nil {
		t.Fatal("expected fail-stop state")
	}
}

// TestStage36FZ10PublishSameCandidate verifies FZ-10 that the published state
// pointer is the same Candidate returned by ApplyBatch, the Candidate payload
// is byte-identical before and after WAL append/reply construction, and the
// input state pointer plus previous snapshot are not mutated in place.
func TestStage36FZ10PublishSameCandidate(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	var (
		captured      *ledger.StateStore
		inputState    *ledger.StateStore
		inputPreBytes []byte
		inputPreErr   error
		prePayload    []byte
		preEncode     error
	)
	eng.applyFn = func(state *ledger.StateStore, batch wal.EventBatch, expected uint64) (*ledger.StateStore, error) {
		inputState = state
		inputPreBytes, inputPreErr = ledger.EncodeSnapshotPayload(state)
		candidate, err := ledger.ApplyBatch(state, batch, expected)
		if err != nil {
			return nil, err
		}
		captured = candidate
		prePayload, preEncode = ledger.EncodeSnapshotPayload(candidate)
		return candidate, nil
	}
	before := eng.StateSnapshot()
	beforePayload, err := ledger.EncodeSnapshotPayload(before)
	if err != nil {
		t.Fatalf("encode previous snapshot before submit: %v", err)
	}
	reply := submitCommand(t, eng, limitOrderCommand(2, "publish-cid", "publish-key", true, 1_000_000, 100))
	if reply.WALSequence != 12 {
		t.Fatalf("WALSequence = %d, want 12", reply.WALSequence)
	}
	if captured == nil {
		t.Fatal("apply hook was not called")
	}
	if preEncode != nil {
		t.Fatalf("encode candidate before publish: %v", preEncode)
	}
	if eng.state.Load() != captured {
		t.Fatal("published state is not the same candidate returned by ApplyBatch")
	}
	postPayload, err := ledger.EncodeSnapshotPayload(captured)
	if err != nil {
		t.Fatalf("encode candidate after publish: %v", err)
	}
	if string(postPayload) != string(prePayload) {
		t.Fatal("candidate mutated by WAL encoding/reply construction")
	}
	if reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("published state unexpectedly equals previous state")
	}
	if iw.appendCalls.Load() == 0 {
		t.Fatal("expected WAL append")
	}
	// Verify the input state pointer and the previous snapshot were not mutated in place.
	if inputState == nil {
		t.Fatal("apply hook did not receive input state")
	}
	if inputPreErr != nil {
		t.Fatalf("encode input state before ApplyBatch: %v", inputPreErr)
	}
	if string(inputPreBytes) != string(beforePayload) {
		t.Fatal("input state changed before ApplyBatch")
	}
	inputPostBytes, err := ledger.EncodeSnapshotPayload(inputState)
	if err != nil {
		t.Fatalf("encode input state after ApplyBatch: %v", err)
	}
	if string(inputPostBytes) != string(inputPreBytes) {
		t.Fatal("input state mutated in place by ApplyBatch")
	}
	afterPayload, err := ledger.EncodeSnapshotPayload(eng.StateSnapshot())
	if err != nil {
		t.Fatalf("encode published snapshot: %v", err)
	}
	if string(afterPayload) == string(beforePayload) {
		t.Fatal("published snapshot unexpectedly unchanged")
	}
	if before.Cursors.LastAppliedWALSequence != 11 {
		t.Fatalf("previous state cursor = %d, want 11", before.Cursors.LastAppliedWALSequence)
	}
	if len(before.Orders) != 0 {
		t.Fatalf("previous state orders mutated: %d", len(before.Orders))
	}
}

func TestStage36InternalPanicFailStop(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()
	callsBefore := iw.appendCalls.Load()
	eng.applyFn = func(*ledger.StateStore, wal.EventBatch, uint64) (*ledger.StateStore, error) {
		panic("injected panic")
	}
	_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "panic-cid", "panic-key", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("panic error = %v, want fail-stop", err)
	}
	if iw.appendCalls.Load() != callsBefore {
		t.Fatal("panic path wrote WAL")
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("panic path published state")
	}
}

func TestStage36PlaceOrderCommandBoundaries(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()
	cases := []struct {
		name string
		cmd  Command
		want error
	}{
		{"nil args", Command{Type: CmdPlaceOrder, IdempotencyKey: "k", ClientID: "c", RequestID: "r"}, ErrInvalidCommand},
		{"invalid type", func() Command {
			c := limitOrderCommand(2, "cid", "b-type", true, 1_000_000, 100)
			c.Place.Type = OrderType("STOP")
			return c
		}(), ErrInvalidOrderType},
		{"unknown market", func() Command {
			c := limitOrderCommand(2, "cid", "b-market", true, 1_000_000, 100)
			c.Place.Market = Market("UNKNOWN")
			return c
		}(), ErrMarketNotFound},
		{"account zero", limitOrderCommand(0, "cid", "b-account", true, 1_000_000, 100), ErrInvalidCommand},
		{"invalid clientOrderId", limitOrderCommand(2, "bad id", "b-cid", true, 1_000_000, 100), ErrInvalidCommand},
		{"missing idempotency", func() Command {
			c := limitOrderCommand(2, "cid", "", true, 1_000_000, 100)
			return c
		}(), ErrInvalidCommand},
		{"negative price", limitOrderCommand(2, "cid", "b-negative", true, -1, 100), ErrInvalidCommand},
		{"zero qty", limitOrderCommand(2, "cid", "b-qty", true, 1_000_000, 0), ErrInvalidCommand},
	}
	for _, tc := range cases {
		_, err := submitCommandRaw(t, eng, tc.cmd)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: error = %v, want %v", tc.name, err, tc.want)
		}
		if !reflect.DeepEqual(before, eng.StateSnapshot()) {
			t.Fatalf("%s changed state", tc.name)
		}
	}
}

func TestStage36OrderLifecycleAndBookState(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)

	bid := limitOrderCommand(3, "maker-bid", "life-bid", true, 900_000, 2_000) // 9000.00 x 20.00
	bidReply := submitCommand(t, eng, bid)
	if bidReply.OrderID != 1 {
		t.Fatalf("bid order id = %d, want 1", bidReply.OrderID)
	}
	bookReply := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if bookReply.Book == nil || len(bookReply.Book.Bids) != 1 || bookReply.Book.Bids[0].Price != 9000 ||
		bookReply.Book.Bids[0].Size != 20 || bookReply.Book.TotalBidVolume != 20 {
		t.Fatalf("unexpected initial book: %+v", bookReply.Book)
	}

	market := marketOrderCommand(2, "taker-sell", "life-market", false, 1_000) // 10.00
	marketReply := submitCommand(t, eng, market)
	if marketReply.OrderID != 2 || len(marketReply.Matches) != 1 {
		t.Fatalf("unexpected market reply: %+v", marketReply)
	}
	if marketReply.Matches[0].ID != 1 || marketReply.Matches[0].Price != 9000 || marketReply.Matches[0].Size != 10 {
		t.Fatalf("unexpected matches: %+v", marketReply.Matches)
	}
	if len(marketReply.MatchesSummary) != 1 || marketReply.MatchesSummary[0].MakerOrderID != 1 {
		t.Fatalf("unexpected matches summary: %+v", marketReply.MatchesSummary)
	}
	state := eng.StateSnapshot()
	if len(state.Trades) != 1 {
		t.Fatalf("trade count = %d, want 1", len(state.Trades))
	}
	trade := state.Trades[1]
	if trade.Settlement == nil || trade.Settlement.TradeID != 1 || trade.Settlement.QuoteJournalID == 0 || trade.Settlement.BaseJournalID == 0 {
		t.Fatalf("unexpected trade settlement: %+v", trade)
	}
	if state.Orders[1].Status != ledger.OrderPartiallyFilled || state.Orders[1].RemainingSize != 1_000 {
		t.Fatalf("unexpected maker order: %+v", state.Orders[1])
	}
	if state.LastPlacementSeq != 1 || state.Orders[1].PlacementSeq != 1 {
		t.Fatalf("placement seq mismatch: last=%d order=%d", state.LastPlacementSeq, state.Orders[1].PlacementSeq)
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid: %v", err)
	}

	// GetBook is read-only and independent.
	bookReply = submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if bookReply.Book == nil || bookReply.Book.TotalBidVolume != 10 || len(bookReply.Book.Bids) != 1 || bookReply.Book.Bids[0].Size != 10 {
		t.Fatalf("unexpected book after partial fill: %+v", bookReply.Book)
	}
	bookReply.Book.Bids[0].Size = 999
	bookReply.Book.Bids = append(bookReply.Book.Bids, OrderSnapshot{ID: 99})
	again := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if again.Book.TotalBidVolume != 10 || len(again.Book.Bids) != 1 || again.Book.Bids[0].Size != 10 {
		t.Fatalf("mutating BookSnapshot affected engine state: %+v", again.Book)
	}

	cancel := cancelOrderCommand(3, 1, MarketETH, "life-cancel")
	cancelReply := submitCommand(t, eng, cancel)
	if cancelReply.OrderID != 1 {
		t.Fatalf("cancel OrderID = %d, want 1", cancelReply.OrderID)
	}
	state = eng.StateSnapshot()
	if state.Orders[1].Status != ledger.OrderCanceled || state.Orders[1].CanceledSize != 1_000 {
		t.Fatalf("unexpected canceled order: %+v", state.Orders[1])
	}
	if state.LastPlacementSeq != 1 {
		t.Fatalf("cancel changed LastPlacementSeq: %d", state.LastPlacementSeq)
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid after cancel: %v", err)
	}
	bookReply = submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if bookReply.Book.TotalBidVolume != 0 || len(bookReply.Book.Bids) != 0 {
		t.Fatalf("book not empty after cancel: %+v", bookReply.Book)
	}
}

func TestStage36MarketOrderZeroFillRejectedDoesNotIncrementPlacementSeq(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	cmd := marketOrderCommand(2, "reject-placement", "reject-placement-key", true, 100)
	reply, err := submitCommandRaw(t, eng, cmd)
	if !errors.Is(err, ErrInsufficientLiquidity) || reply.OrderID != 1 {
		t.Fatalf("unexpected rejected market: reply=%+v err=%v", reply, err)
	}
	state := eng.StateSnapshot()
	if state.LastPlacementSeq != 0 || state.Orders[1].PlacementSeq != 0 {
		t.Fatalf("rejected order changed placement seq: last=%d order=%d", state.LastPlacementSeq, state.Orders[1].PlacementSeq)
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid after rejected market: %v", err)
	}
}

func TestStage36GetBookAfterFailStop(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "before-stop", "before-stop-key", true, 1_000_000, 100))
	before := eng.StateSnapshot()
	iw.failAppend.Store(true)
	_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "stop", "stop-key", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("expected fail-stop, got %v", err)
	}
	book := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if book.Book == nil || len(book.Book.Bids) != 1 || book.Book.TotalBidVolume != 1 {
		t.Fatalf("unexpected book after fail-stop: %+v", book.Book)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("GetBook after fail-stop modified state")
	}
}

// TestStage36FZ02IdempotencyRetentionPermanent verifies FZ-02 permanent
// retention: index records keep expiresAt=null and retentionPolicy=permanent,
// Lookup does not filter by the advanced clock, replay returns the original
// result without writing WAL, index entries are never cleaned up, and no
// production cleanup path deletes IdempotencyIndex entries.
func TestStage36FZ02IdempotencyRetentionPermanent(t *testing.T) {
	eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
	bootstrapTrading(t, eng)
	cmd := limitOrderCommand(2, "fz02-cid", "fz02-key", true, 1_000_000, 100)
	first := submitCommand(t, eng, cmd)
	// Move the clock far forward; permanent retention must not filter the entry.
	eng.now = func() int64 { return 4_000_000_000_000 }
	submitCommand(t, eng, limitOrderCommand(2, "fz02-other", "fz02-key-other", true, 1_100_000, 100))
	callsBefore := iw.appendCalls.Load()
	replay := submitCommand(t, eng, cmd)
	if !replay.IdempotentReplay || replay.OrderID != first.OrderID || replay.WALSequence != first.WALSequence {
		t.Fatalf("permanent replay mismatch: first=%+v replay=%+v", first, replay)
	}
	if iw.appendCalls.Load() != callsBefore {
		t.Fatal("permanent replay wrote WAL")
	}
	state := eng.StateSnapshot()
	key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: wal.CommandPlaceLimit, Key: cmd.IdempotencyKey}
	record, ok := state.IdempotencyIndex[key]
	if !ok {
		t.Fatal("idempotency record disappeared")
	}
	if record.Result.ExpiresAt != nil || record.Result.RetentionPolicy != wal.RetentionPolicyPermanent {
		t.Fatalf("unexpected retention metadata: %+v", record.Result)
	}
	if len(state.IdempotencyIndex) != int(state.Cursors.LastAppliedWALSequence) {
		t.Fatalf("index entries = %d, want %d (no cleanup path)", len(state.IdempotencyIndex), state.Cursors.LastAppliedWALSequence)
	}
	for key, record := range state.IdempotencyIndex {
		if record.Result.ExpiresAt != nil || record.Result.RetentionPolicy != wal.RetentionPolicyPermanent {
			t.Fatalf("key %+v lost permanent retention: %+v", key, record.Result)
		}
		if record.RequestHash != record.Result.RequestHash || record.Result.Scope != key.Scope || record.Result.Key != key.Key {
			t.Fatalf("key %+v record identity mismatch", key)
		}
	}
	// Static check: production code must not delete entries from IdempotencyIndex.
	for _, pattern := range []string{"../ledger/*.go", "../engine/*.go", "../matching/*.go", "../wal/*.go"} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatalf("glob %s: %v", pattern, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read %s: %v", file, err)
			}
			for _, line := range strings.Split(string(src), "\n") {
				if strings.Contains(line, "delete(") && strings.Contains(line, "IdempotencyIndex") {
					t.Fatalf("production cleanup path found in %s: %s", file, strings.TrimSpace(line))
				}
			}
		}
	}
}

// TestStage36FZ03CommandScopeMatrix verifies FZ-03 that all 10 CommandType
// values are persisted with Scope == key.Scope == Batch.CommandType, the exact
// ResultKind mapping, and the deterministic 200/OK response summary.
func TestStage36FZ03CommandScopeMatrix(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	// Order commands: PLACE_LIMIT, PLACE_MARKET, CANCEL.
	submitCommand(t, eng, limitOrderCommand(2, "matrix-ask", "matrix-ask-key", false, 1_100_000, 500))
	submitCommand(t, eng, marketOrderCommand(3, "matrix-buy", "matrix-buy-key", true, 200))
	submitCommand(t, eng, cancelOrderCommand(2, 1, MarketETH, "matrix-cancel-key"))
	// Remaining management command types not used by bootstrap.
	submitCommand(t, eng, Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 4, AccountType: wal.AccountUser},
		IdempotencyKey: "matrix-create-account", ClientID: "matrix-client", RequestID: "matrix-req-account",
	})
	submitCommand(t, eng, Command{
		Type: CmdChangeAccountStatus, ChangeAccountStatus: &ChangeAccountStatusArgs{
			AccountID: 4, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN", Reason: "matrix", Actor: wal.ActorSystem,
		},
		IdempotencyKey: "matrix-change-account", ClientID: "matrix-client", RequestID: "matrix-req-change-account",
	})
	submitCommand(t, eng, Command{
		Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "TST", Scale: 2},
		IdempotencyKey: "matrix-create-asset", ClientID: "matrix-client", RequestID: "matrix-req-asset",
	})
	submitCommand(t, eng, Command{
		Type: CmdChangeAssetStatus, ChangeAssetStatus: &ChangeAssetStatusArgs{
			AssetID: "TST", ExpectedStatus: "ACTIVE", NewStatus: "DISABLED", Reason: "matrix",
		},
		IdempotencyKey: "matrix-change-asset", ClientID: "matrix-client", RequestID: "matrix-req-change-asset",
	})

	state := eng.StateSnapshot()
	expectedKinds := map[wal.CommandType]wal.ResultKind{
		wal.CommandPlaceLimit:           wal.ResultOrder,
		wal.CommandPlaceMarket:          wal.ResultOrder,
		wal.CommandCancel:               wal.ResultOrder,
		wal.CommandCreateAccount:        wal.ResultAccountCreated,
		wal.CommandChangeAccountStatus:  wal.ResultAccountStatusChanged,
		wal.CommandCreateAsset:          wal.ResultAssetCreated,
		wal.CommandChangeAssetStatus:    wal.ResultAssetStatusChanged,
		wal.CommandSimulatedCredit:      wal.ResultCreditApplied,
		wal.CommandPrepareFundsMode:     wal.ResultFundsModePrepared,
		wal.CommandActivateFundsTrading: wal.ResultFundsTradingActivated,
	}
	seen := make(map[wal.CommandType]bool)
	for key, record := range state.IdempotencyIndex {
		if record.Result.Scope != key.Scope {
			t.Fatalf("record scope %q != key scope %q", record.Result.Scope, key.Scope)
		}
		wantKind, ok := expectedKinds[key.Scope]
		if !ok {
			t.Fatalf("unknown command scope %q in index", key.Scope)
		}
		if record.Result.ResultKind != wantKind {
			t.Fatalf("scope %q resultKind %q, want %q", key.Scope, record.Result.ResultKind, wantKind)
		}
		if record.Result.OriginalResponseSummary.HTTPStatus != 200 || record.Result.OriginalResponseSummary.Outcome != "OK" {
			t.Fatalf("scope %q unexpected summary: %+v", key.Scope, record.Result.OriginalResponseSummary)
		}
		if wantKind == wal.ResultOrder {
			if record.Result.OrderID == nil || record.Result.MatchesSummary == nil || record.Result.ManagementResult != nil {
				t.Fatalf("scope %q ORDER union fields invalid: %+v", key.Scope, record.Result)
			}
		} else if record.Result.ManagementResult == nil || record.Result.OrderID != nil || record.Result.MatchesSummary != nil {
			t.Fatalf("scope %q management union fields invalid: %+v", key.Scope, record.Result)
		}
		seen[key.Scope] = true
	}
	for scope := range expectedKinds {
		if !seen[scope] {
			t.Fatalf("CommandType %q missing from idempotency index", scope)
		}
	}
	if len(seen) != 10 {
		t.Fatalf("observed %d command scopes, want 10", len(seen))
	}
}

func TestStage36MarketOrderCrossesMultipleMakers(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(3, "maker-1", "maker-1-key", false, 1_100_000, 500))
	submitCommand(t, eng, limitOrderCommand(3, "maker-2", "maker-2-key", false, 1_200_000, 500))
	reply := submitCommand(t, eng, marketOrderCommand(2, "multi-taker", "multi-taker-key", true, 800))
	if len(reply.Matches) != 2 || len(reply.MatchesSummary) != 2 {
		t.Fatalf("expected two matches, got %+v / %+v", reply.Matches, reply.MatchesSummary)
	}
	if reply.Matches[0].ID != 1 || reply.Matches[0].Price != 11000 || reply.Matches[0].Size != 5 {
		t.Fatalf("unexpected first match: %+v", reply.Matches[0])
	}
	if reply.Matches[1].ID != 2 || reply.Matches[1].Price != 12000 || reply.Matches[1].Size != 3 {
		t.Fatalf("unexpected second match: %+v", reply.Matches[1])
	}
	state := eng.StateSnapshot()
	if state.Orders[1].Status != ledger.OrderFilled || state.Orders[2].Status != ledger.OrderPartiallyFilled ||
		state.Orders[2].RemainingSize != 200 {
		t.Fatalf("unexpected maker states: %+v / %+v", state.Orders[1], state.Orders[2])
	}
	if len(state.Trades) != 2 {
		t.Fatalf("trade count = %d, want 2", len(state.Trades))
	}
	book := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if len(book.Book.Asks) != 1 || book.Book.Asks[0].Price != 12000 || book.Book.Asks[0].Size != 2 {
		t.Fatalf("unexpected book after multi-maker market order: %+v", book.Book)
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid: %v", err)
	}
}

func TestStage36DeterministicCommandSequenceWithFixedSeed(t *testing.T) {
	// Deterministic operation sequence (no random timing) verifying cursor, ID
	// and invariants stay consistent across mixed management/order commands.
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	startState := eng.StateSnapshot()
	baseWAL := startState.Cursors.LastAppliedWALSequence
	baseCmd := startState.Cursors.LastAppliedCommandSequence
	baseEvent := startState.Cursors.LastAppliedEventSequence

	ops := []func(key string) Command{
		func(key string) Command { return limitOrderCommand(2, "seed-bid-1", key, true, 900_000, 1_000) },
		func(key string) Command { return limitOrderCommand(3, "seed-ask-1", key, false, 910_000, 1_000) },
		func(key string) Command { return marketOrderCommand(2, "seed-buy", key, true, 300) },
		func(key string) Command { return limitOrderCommand(3, "seed-ask-2", key, false, 920_000, 500) },
		func(key string) Command { return cancelOrderCommand(3, 4, MarketETH, key) },
		func(key string) Command { return marketOrderCommand(3, "seed-sell", key, false, 200) },
		func(key string) Command { return limitOrderCommand(2, "seed-bid-2", key, true, 890_000, 700) },
		func(key string) Command { return limitOrderCommand(2, "seed-bid-3", key, true, 880_000, 700) },
	}
	expectedWAL := baseWAL
	expectedCmd := baseCmd
	for i, build := range ops {
		cmd := build(fmt.Sprintf("seed-key-%02d", i))
		reply := submitCommand(t, eng, cmd)
		expectedWAL++
		expectedCmd++
		if reply.WALSequence != expectedWAL || reply.CommandSequence != expectedCmd {
			t.Fatalf("op %d sequences = (wal=%d cmd=%d), want (%d,%d)", i, reply.WALSequence, reply.CommandSequence, expectedWAL, expectedCmd)
		}
		state := eng.StateSnapshot()
		if state.Cursors.LastAppliedWALSequence != expectedWAL || state.Cursors.LastAppliedCommandSequence != expectedCmd {
			t.Fatalf("op %d cursor mismatch: %+v", i, state.Cursors)
		}
		if state.Cursors.LastAppliedEventSequence < baseEvent || state.LastPlacementSeq == 0 {
			t.Fatalf("op %d event/placement state invalid: %+v", i, state.Cursors)
		}
		if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
			t.Fatalf("op %d invariants invalid: %v", i, err)
		}
	}
	if startState.Cursors.LastAppliedWALSequence != baseWAL {
		t.Fatal("starting state mutated in place")
	}
}

type fixedSeedRestingOrder struct {
	orderID   uint64
	accountID uint64
}

// fixedSeedRefHasher is the test-local independent canonical RequestHash
// encoder (sha256 over CX3REQHASH1 and length-prefixed common/business fields).
type fixedSeedRefHasher struct {
	buf []byte
}

func newFixedSeedRefHasher(command wal.CommandType, clientID, idempotencyKey, requestID string) *fixedSeedRefHasher {
	h := &fixedSeedRefHasher{buf: append([]byte(nil), []byte("CX3REQHASH1")...)}
	// Common field order per spec §4.2: commandType, clientId, idempotencyKey,
	// requestId, scope (equal to commandType).
	h.str(string(command)).str(clientID).str(idempotencyKey).str(requestID).str(string(command))
	return h
}

func (h *fixedSeedRefHasher) str(value string) *fixedSeedRefHasher {
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	h.buf = append(h.buf, length[:]...)
	h.buf = append(h.buf, []byte(value)...)
	return h
}

func (h *fixedSeedRefHasher) u64(value uint64) *fixedSeedRefHasher {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], value)
	h.buf = append(h.buf, encoded[:]...)
	return h
}

func (h *fixedSeedRefHasher) i64(value int64) *fixedSeedRefHasher {
	return h.u64(uint64(value))
}

func (h *fixedSeedRefHasher) sum() [32]byte {
	return sha256.Sum256(h.buf)
}

func fixedSeedRefScope(cmd Command) (wal.CommandType, error) {
	switch cmd.Type {
	case CmdPlaceOrder:
		if cmd.Place == nil {
			return "", errors.New("nil place args")
		}
		switch cmd.Place.Type {
		case LimitOrder:
			return wal.CommandPlaceLimit, nil
		case MarketOrder:
			return wal.CommandPlaceMarket, nil
		default:
			return "", fmt.Errorf("unsupported order type %q", cmd.Place.Type)
		}
	case CmdCancelOrder:
		return wal.CommandCancel, nil
	case CmdCreateAccount:
		return wal.CommandCreateAccount, nil
	case CmdChangeAccountStatus:
		return wal.CommandChangeAccountStatus, nil
	case CmdCreateAsset:
		return wal.CommandCreateAsset, nil
	case CmdChangeAssetStatus:
		return wal.CommandChangeAssetStatus, nil
	case CmdSimulatedCredit:
		return wal.CommandSimulatedCredit, nil
	case CmdPrepareFundsMode:
		return wal.CommandPrepareFundsMode, nil
	case CmdActivateFundsTrading:
		return wal.CommandActivateFundsTrading, nil
	default:
		return "", fmt.Errorf("unsupported command type %d", cmd.Type)
	}
}

func fixedSeedRefRequestHash(cmd Command, scope wal.CommandType) ([32]byte, error) {
	h := newFixedSeedRefHasher(scope, cmd.ClientID, cmd.IdempotencyKey, cmd.RequestID)
	sideString := func(bid bool) string {
		if bid {
			return string(wal.SideBid)
		}
		return string(wal.SideAsk)
	}
	switch scope {
	case wal.CommandPlaceLimit:
		if cmd.Place == nil {
			return [32]byte{}, errors.New("nil place args")
		}
		h.str(string(cmd.Place.Market)).u64(cmd.Place.AccountID).str(sideString(cmd.Place.Bid)).
			i64(int64(cmd.Place.PriceTicks)).i64(int64(cmd.Place.QtyUnits)).str(cmd.Place.ClientOrderID)
	case wal.CommandPlaceMarket:
		if cmd.Place == nil {
			return [32]byte{}, errors.New("nil place args")
		}
		h.str(string(cmd.Place.Market)).u64(cmd.Place.AccountID).str(sideString(cmd.Place.Bid)).
			i64(int64(cmd.Place.QtyUnits)).str(cmd.Place.ClientOrderID)
	case wal.CommandCancel:
		if cmd.Cancel == nil {
			return [32]byte{}, errors.New("nil cancel args")
		}
		h.str(string(cmd.Cancel.Market)).u64(cmd.Cancel.AccountID).u64(cmd.Cancel.OrderID)
	case wal.CommandCreateAccount:
		if cmd.CreateAccount == nil {
			return [32]byte{}, errors.New("nil create account args")
		}
		h.u64(cmd.CreateAccount.AccountID).str(string(cmd.CreateAccount.AccountType))
	case wal.CommandChangeAccountStatus:
		if cmd.ChangeAccountStatus == nil {
			return [32]byte{}, errors.New("nil change account status args")
		}
		a := cmd.ChangeAccountStatus
		h.u64(a.AccountID).str(a.ExpectedStatus).str(a.NewStatus).str(a.Reason).str(string(a.Actor))
	case wal.CommandCreateAsset:
		if cmd.CreateAsset == nil {
			return [32]byte{}, errors.New("nil create asset args")
		}
		h.str(cmd.CreateAsset.AssetID).u64(uint64(cmd.CreateAsset.Scale))
	case wal.CommandChangeAssetStatus:
		if cmd.ChangeAssetStatus == nil {
			return [32]byte{}, errors.New("nil change asset status args")
		}
		a := cmd.ChangeAssetStatus
		h.str(a.AssetID).str(a.ExpectedStatus).str(a.NewStatus).str(a.Reason)
	case wal.CommandSimulatedCredit:
		if cmd.SimulatedCredit == nil {
			return [32]byte{}, errors.New("nil simulated credit args")
		}
		a := cmd.SimulatedCredit
		h.u64(a.AccountID).str(a.AssetID).i64(a.Amount)
	case wal.CommandPrepareFundsMode:
		if cmd.PrepareFundsMode == nil {
			return [32]byte{}, errors.New("nil prepare funds mode args")
		}
		h.str(cmd.PrepareFundsMode.Reason).str(string(cmd.PrepareFundsMode.Actor))
	case wal.CommandActivateFundsTrading:
		if cmd.ActivateFundsTrading == nil {
			return [32]byte{}, errors.New("nil activate funds trading args")
		}
		h.str(cmd.ActivateFundsTrading.Reason).str(string(cmd.ActivateFundsTrading.Actor))
	default:
		return [32]byte{}, fmt.Errorf("unsupported scope %q", scope)
	}
	return h.sum(), nil
}

func fixedSeedRefBindingHash(binding ledger.MarketBinding) [32]byte {
	h := sha256.New()
	var buf [8]byte
	writeString := func(value string) {
		binary.BigEndian.PutUint64(buf[:], uint64(len(value)))
		_, _ = h.Write(buf[:])
		_, _ = h.Write([]byte(value))
	}
	writeUint := func(value int64) {
		binary.BigEndian.PutUint64(buf[:], uint64(value))
		_, _ = h.Write(buf[:])
	}
	writeString(binding.Market)
	writeString(binding.BaseAssetID)
	writeString(binding.QuoteAssetID)
	writeUint(binding.PriceScale)
	writeUint(binding.QtyScale)
	writeUint(binding.TickSize)
	writeUint(binding.LotSize)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func fixedSeedRefMarketsHash(bindings []ledger.MarketBinding) [32]byte {
	sorted := append([]ledger.MarketBinding(nil), bindings...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Market < sorted[j].Market })
	h := sha256.New()
	_, _ = h.Write([]byte("CX3MARKETS1"))
	var count [4]byte
	binary.BigEndian.PutUint32(count[:], uint32(len(sorted)))
	_, _ = h.Write(count[:])
	for _, binding := range sorted {
		hash := fixedSeedRefBindingHash(binding)
		_, _ = h.Write(hash[:])
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// fixedSeedReference independently reconstructs the complete ledger state from
// WAL records emitted by the Engine; it never calls planner/apply helpers.
type fixedSeedReference struct {
	accounts                map[uint64]ledger.Account
	assets                  map[string]ledger.Asset
	balances                map[ledger.BalanceKey]ledger.Balance
	systemBalances          map[ledger.SystemBalanceKey]ledger.SystemBalance
	journals                map[uint64]ledger.Journal
	journalSources          map[ledger.JournalSourceKey]uint64
	credits                 map[uint64]ledger.Credit
	reservations            map[uint64]ledger.Reservation
	reservationEntries      map[ledger.ReservationEntryKey]ledger.ReservationEntry
	reservationEntrySources map[ledger.ReservationEntrySourceKey]ledger.ReservationEntryKey
	orders                  map[uint64]ledger.Order
	trades                  map[uint64]ledger.Trade
	lastPlacementSeq        uint64
	control                 ledger.SystemControl
	cursors                 ledger.Cursors
	idempotencyIndex        map[ledger.IdempotencyKey]ledger.IdempotencyRecord
	markets                 map[string]ledger.MarketBinding
	maxIdempotencyEntries   uint64
}

func newFixedSeedReference(cfg EngineConfig) *fixedSeedReference {
	r := &fixedSeedReference{
		accounts:                make(map[uint64]ledger.Account),
		assets:                  make(map[string]ledger.Asset),
		balances:                make(map[ledger.BalanceKey]ledger.Balance),
		systemBalances:          make(map[ledger.SystemBalanceKey]ledger.SystemBalance),
		journals:                make(map[uint64]ledger.Journal),
		journalSources:          make(map[ledger.JournalSourceKey]uint64),
		credits:                 make(map[uint64]ledger.Credit),
		reservations:            make(map[uint64]ledger.Reservation),
		reservationEntries:      make(map[ledger.ReservationEntryKey]ledger.ReservationEntry),
		reservationEntrySources: make(map[ledger.ReservationEntrySourceKey]ledger.ReservationEntryKey),
		orders:                  make(map[uint64]ledger.Order),
		trades:                  make(map[uint64]ledger.Trade),
		idempotencyIndex:        make(map[ledger.IdempotencyKey]ledger.IdempotencyRecord),
		markets:                 make(map[string]ledger.MarketBinding, len(cfg.Markets)),
		maxIdempotencyEntries:   cfg.MaxIdempotencyEntries,
		cursors: ledger.Cursors{
			NextOrderID: 1, NextTradeID: 1, NextReservationID: 1, NextJournalID: 1, NextCreditID: 1,
		},
	}
	for _, binding := range cfg.Markets {
		r.markets[binding.Market] = binding
	}
	r.control.ConfigHash = fixedSeedRefMarketsHash(cfg.Markets)
	return r
}

func fixedSeedRefResultKind(command wal.CommandType) wal.ResultKind {
	switch command {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel:
		return wal.ResultOrder
	case wal.CommandCreateAccount:
		return wal.ResultAccountCreated
	case wal.CommandChangeAccountStatus:
		return wal.ResultAccountStatusChanged
	case wal.CommandCreateAsset:
		return wal.ResultAssetCreated
	case wal.CommandChangeAssetStatus:
		return wal.ResultAssetStatusChanged
	case wal.CommandSimulatedCredit:
		return wal.ResultCreditApplied
	case wal.CommandPrepareFundsMode:
		return wal.ResultFundsModePrepared
	case wal.CommandActivateFundsTrading:
		return wal.ResultFundsTradingActivated
	default:
		return ""
	}
}

func fixedSeedRefExpectedResult(batch wal.EventBatch, hash [32]byte) (wal.IdempotencyResult, error) {
	if batch.IdempotencyKey == nil || batch.IdempotencyResult == nil {
		return wal.IdempotencyResult{}, errors.New("missing idempotency key/result")
	}
	if len(batch.Events) == 0 {
		return wal.IdempotencyResult{}, errors.New("batch has no events")
	}
	kind := fixedSeedRefResultKind(batch.CommandType)
	if kind == "" {
		return wal.IdempotencyResult{}, fmt.Errorf("unsupported command %q", batch.CommandType)
	}
	result := wal.IdempotencyResult{
		ClientID:           batch.IdempotencyResult.ClientID,
		Key:                *batch.IdempotencyKey,
		Scope:              batch.CommandType,
		RequestHash:        hash,
		WALSequence:        batch.WALSequence,
		CommandSequence:    batch.CommandSequence,
		EventSequenceStart: batch.Events[0].Data.EventSequence,
		EventSequenceEnd:   batch.Events[len(batch.Events)-1].Data.EventSequence,
		CreatedAt:          batch.CreatedAt,
		RetentionPolicy:    wal.RetentionPolicyPermanent,
		ResultKind:         kind,
	}
	if kind == wal.ResultOrder {
		matches := make([]wal.MatchSummary, 0)
		var orderID uint64
		var rejected bool
		var reason wal.OrderRejectedReason
		for _, event := range batch.Events {
			switch event.Type {
			case wal.EventOrderAccepted:
				p, ok := event.Data.Payload.(*wal.OrderAcceptedPayload)
				if !ok || p == nil {
					return wal.IdempotencyResult{}, errors.New("bad OrderAccepted payload")
				}
				orderID = p.OrderID
			case wal.EventOrderRejected:
				p, ok := event.Data.Payload.(*wal.OrderRejectedPayload)
				if !ok || p == nil {
					return wal.IdempotencyResult{}, errors.New("bad OrderRejected payload")
				}
				orderID = p.OrderID
				rejected = true
				reason = p.Reason
			case wal.EventOrderCanceled:
				p, ok := event.Data.Payload.(*wal.OrderCanceledPayload)
				if !ok || p == nil {
					return wal.IdempotencyResult{}, errors.New("bad OrderCanceled payload")
				}
				orderID = p.OrderID
			case wal.EventTradeExecuted:
				p, ok := event.Data.Payload.(*wal.TradeExecutedPayload)
				if !ok || p == nil {
					return wal.IdempotencyResult{}, errors.New("bad TradeExecuted payload")
				}
				matches = append(matches, wal.MatchSummary{MakerOrderID: p.MakerOrderID, Price: p.Price, Size: p.Quantity})
			}
		}
		if orderID == 0 {
			return wal.IdempotencyResult{}, errors.New("order result has no orderId")
		}
		orderIDCopy := orderID
		result.OrderID = &orderIDCopy
		result.MatchesSummary = &matches
		if rejected {
			result.ExecutionStatus = wal.ExecutionRejected
			result.OriginalResponseSummary = wal.ResponseSummary{
				HTTPStatus: 400, Outcome: "REJECTED", Message: string(reason),
			}
		} else {
			result.ExecutionStatus = wal.ExecutionSucceeded
			result.OriginalResponseSummary = wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}
		}
		return result, nil
	}

	result.ExecutionStatus = wal.ExecutionSucceeded
	result.OriginalResponseSummary = wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}
	switch batch.CommandType {
	case wal.CommandCreateAccount:
		p := batch.Events[0].Data.Payload.(*wal.AccountCreatedPayload)
		id, typ := p.AccountID, p.AccountType
		result.ManagementResult = &wal.ManagementResult{AccountID: &id, AccountType: &typ}
	case wal.CommandChangeAccountStatus:
		p := batch.Events[0].Data.Payload.(*wal.AccountStatusChangedPayload)
		id, prev, next := p.AccountID, string(p.ExpectedStatus), string(p.NewStatus)
		result.ManagementResult = &wal.ManagementResult{AccountID: &id, PreviousStatus: &prev, NewStatus: &next}
	case wal.CommandCreateAsset:
		p := batch.Events[0].Data.Payload.(*wal.AssetCreatedPayload)
		id, scale := p.AssetID, p.Scale
		result.ManagementResult = &wal.ManagementResult{AssetID: &id, Scale: &scale}
	case wal.CommandChangeAssetStatus:
		p := batch.Events[0].Data.Payload.(*wal.AssetStatusChangedPayload)
		id, prev, next := p.AssetID, string(p.ExpectedStatus), string(p.NewStatus)
		result.ManagementResult = &wal.ManagementResult{AssetID: &id, PreviousStatus: &prev, NewStatus: &next}
	case wal.CommandSimulatedCredit:
		var p *wal.SimulatedCreditAppliedPayload
		for _, event := range batch.Events {
			if event.Type == wal.EventSimulatedCreditApplied {
				payload, ok := event.Data.Payload.(*wal.SimulatedCreditAppliedPayload)
				if !ok || payload == nil {
					return wal.IdempotencyResult{}, errors.New("bad SimulatedCreditApplied payload")
				}
				p = payload
			}
		}
		if p == nil {
			return wal.IdempotencyResult{}, errors.New("SimulatedCreditApplied missing")
		}
		creditID, journalID, accountID := p.CreditID, p.JournalID, p.AccountID
		assetID, amount := p.AssetID, p.Amount
		result.ManagementResult = &wal.ManagementResult{
			CreditID: &creditID, JournalID: &journalID, AccountID: &accountID,
			AssetID: &assetID, Amount: &amount,
		}
	case wal.CommandPrepareFundsMode:
		p := batch.Events[0].Data.Payload.(*wal.FundsModePreparedPayload)
		version, hash := p.ControlVersion, p.ConfigHash
		mode, trading := true, false
		result.ManagementResult = &wal.ManagementResult{
			ControlVersion: &version, ConfigHash: &hash, FundsModeEnabled: &mode, FundsTradingEnabled: &trading,
		}
	case wal.CommandActivateFundsTrading:
		p := batch.Events[0].Data.Payload.(*wal.FundsTradingActivatedPayload)
		version, hash := p.ControlVersion, p.ConfigHash
		mode, trading := true, true
		result.ManagementResult = &wal.ManagementResult{
			ControlVersion: &version, ConfigHash: &hash, FundsModeEnabled: &mode, FundsTradingEnabled: &trading,
		}
	default:
		return wal.IdempotencyResult{}, fmt.Errorf("unsupported management command %q", batch.CommandType)
	}
	return result, nil
}

func (r *fixedSeedReference) minActiveSystemAccount() (uint64, bool) {
	var min uint64
	found := false
	for id, account := range r.accounts {
		if account.Type != wal.AccountSystem || account.Status != wal.AccountActive {
			continue
		}
		if !found || id < min {
			min = id
			found = true
		}
	}
	return min, found
}

func (r *fixedSeedReference) applyProjectJournal(journal ledger.Journal) error {
	debits, credits := int64(0), int64(0)
	for _, posting := range journal.Postings {
		if posting.Amount <= 0 {
			return fmt.Errorf("non-positive posting amount %+v", posting)
		}
		if _, ok := r.accounts[posting.AccountID]; !ok {
			return fmt.Errorf("posting account %d missing", posting.AccountID)
		}
		if _, ok := r.assets[posting.AssetID]; !ok {
			return fmt.Errorf("posting asset %q missing", posting.AssetID)
		}
		if posting.Direction == wal.DirectionDebit {
			debits += posting.Amount
		} else {
			credits += posting.Amount
		}
		switch posting.LedgerAccountCode {
		case wal.LedgerUserAvailable, wal.LedgerUserReserved:
			key := ledger.BalanceKey{AccountID: posting.AccountID, AssetID: posting.AssetID}
			balance := r.balances[key]
			sign := int64(1)
			if posting.Direction == wal.DirectionDebit {
				sign = -1
			}
			if posting.LedgerAccountCode == wal.LedgerUserAvailable {
				balance.Available += sign * posting.Amount
			} else {
				balance.Reserved += sign * posting.Amount
			}
			r.balances[key] = balance
		case wal.LedgerExchangeCustody, wal.LedgerExternalClearing:
			key := ledger.SystemBalanceKey{
				AccountID: posting.AccountID, AssetID: posting.AssetID,
				LedgerAccountCode: posting.LedgerAccountCode,
			}
			balance := r.systemBalances[key]
			if posting.Direction == wal.DirectionDebit {
				balance.DebitTotal += posting.Amount
			} else {
				balance.CreditTotal += posting.Amount
			}
			r.systemBalances[key] = balance
		default:
			return fmt.Errorf("unsupported ledger account code %q", posting.LedgerAccountCode)
		}
	}
	if debits != credits {
		return fmt.Errorf("journal %d unbalanced debits=%d credits=%d", journal.JournalID, debits, credits)
	}
	return nil
}

// applyRecord independently validates envelope/cursors/idempotency result and
// applies one WAL record's events to the reference state.
func (r *fixedSeedReference) applyRecord(record wal.Record, commandHashes map[ledger.IdempotencyKey][32]byte) error {
	batch := record.Batch
	expectedWAL := r.cursors.LastAppliedWALSequence + 1
	if record.WALSequence != expectedWAL || batch.WALSequence != expectedWAL {
		return fmt.Errorf("WAL sequence record=%d batch=%d want %d", record.WALSequence, batch.WALSequence, expectedWAL)
	}
	if batch.CommandSequence != r.cursors.LastAppliedCommandSequence+1 {
		return fmt.Errorf("command sequence %d want %d", batch.CommandSequence, r.cursors.LastAppliedCommandSequence+1)
	}
	if len(batch.Events) == 0 {
		return errors.New("empty events")
	}
	firstEventSeq := batch.Events[0].Data.EventSequence
	if firstEventSeq != r.cursors.LastAppliedEventSequence+1 {
		return fmt.Errorf("first event sequence %d want %d", firstEventSeq, r.cursors.LastAppliedEventSequence+1)
	}
	for i := range batch.Events {
		event := batch.Events[i]
		if event.Type != event.Data.EventType {
			return fmt.Errorf("event %d type mismatch %q/%q", i, event.Type, event.Data.EventType)
		}
		if i > 0 && event.Data.EventSequence != batch.Events[i-1].Data.EventSequence+1 {
			return fmt.Errorf("event %d sequence %d not continuous", i, event.Data.EventSequence)
		}
	}
	result := batch.IdempotencyResult
	if result == nil || batch.IdempotencyKey == nil {
		return errors.New("missing idempotency result/key")
	}
	if result.Scope != batch.CommandType || result.Key != *batch.IdempotencyKey || result.ClientID == "" {
		return errors.New("idempotency identity mismatch")
	}
	key := ledger.IdempotencyKey{ClientID: result.ClientID, Scope: result.Scope, Key: result.Key}
	hash, ok := commandHashes[key]
	if !ok {
		return fmt.Errorf("WAL command key %+v has no submitted command hash", key)
	}
	expectedResult, err := fixedSeedRefExpectedResult(batch, hash)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(*result, expectedResult) {
		return fmt.Errorf("idempotency result mismatch for key %+v: got=%+v want=%+v", key, *result, expectedResult)
	}

	affected := make(map[uint64]uint64)
	noteAffected := func(accountID uint64) {
		if _, ok := affected[accountID]; !ok {
			account, ok := r.accounts[accountID]
			if !ok {
				return
			}
			affected[accountID] = account.Sequence
		}
	}
	makeEntry := func(reservationID, seq, commandSeq uint64, sourceType wal.ReservationSourceType,
		sourceID uint64, sourceOrdinal uint32, mutation ledger.MutationType,
		reason wal.ReservationReason, amount, before, after int64, journalID uint64) {
		entry := ledger.ReservationEntry{
			ReservationID: reservationID, EventSequence: seq, CommandSequence: commandSeq,
			SourceType: sourceType, SourceID: sourceID, SourceOrdinal: sourceOrdinal,
			MutationType: mutation, Reason: reason, Amount: amount,
			RemainingBefore: before, RemainingAfter: after, JournalID: journalID,
		}
		entryKey := ledger.ReservationEntryKey{ReservationID: entry.ReservationID, EventSequence: entry.EventSequence}
		sourceKey := ledger.ReservationEntrySourceKey{
			ReservationID: entry.ReservationID, SourceType: entry.SourceType,
			SourceID: entry.SourceID, SourceOrdinal: entry.SourceOrdinal,
		}
		r.reservationEntries[entryKey] = entry
		r.reservationEntrySources[sourceKey] = entryKey
	}

	for _, event := range batch.Events {
		seq := event.Data.EventSequence
		switch p := event.Data.Payload.(type) {
		case *wal.AccountCreatedPayload:
			r.accounts[p.AccountID] = ledger.Account{
				AccountID: p.AccountID, Type: p.AccountType, Status: p.Status,
				Sequence: 1, CreatedEventSequence: seq,
			}
		case *wal.AccountStatusChangedPayload:
			account, ok := r.accounts[p.AccountID]
			if !ok {
				return fmt.Errorf("status change account %d missing", p.AccountID)
			}
			if account.Status != p.ExpectedStatus {
				return fmt.Errorf("status change account %d expected %q got %q", p.AccountID, p.ExpectedStatus, account.Status)
			}
			account.Status = p.NewStatus
			r.accounts[p.AccountID] = account
			noteAffected(p.AccountID)
		case *wal.AssetCreatedPayload:
			r.assets[p.AssetID] = ledger.Asset{
				AssetID: p.AssetID, Scale: p.Scale, Status: p.Status, CreatedEventSequence: seq,
			}
		case *wal.AssetStatusChangedPayload:
			asset, ok := r.assets[p.AssetID]
			if !ok {
				return fmt.Errorf("status change asset %q missing", p.AssetID)
			}
			if asset.Status != p.ExpectedStatus {
				return fmt.Errorf("asset %q expected status %q got %q", p.AssetID, p.ExpectedStatus, asset.Status)
			}
			asset.Status = p.NewStatus
			r.assets[p.AssetID] = asset
		case *wal.FundsModePreparedPayload:
			if p.ControlVersion != r.control.ControlVersion+1 ||
				r.control.FundsModeEnabled || r.control.FundsTradingEnabled ||
				p.ConfigHash != r.control.ConfigHash {
				return fmt.Errorf("invalid funds prepare transition: %+v control=%+v", p, r.control)
			}
			r.control.ControlVersion = p.ControlVersion
			r.control.FundsModeEnabled = p.NewFlags.FundsModeEnabled
			r.control.FundsTradingEnabled = p.NewFlags.FundsTradingEnabled
		case *wal.FundsTradingActivatedPayload:
			if p.ControlVersion != r.control.ControlVersion+1 ||
				!r.control.FundsModeEnabled || r.control.FundsTradingEnabled ||
				p.ConfigHash != r.control.ConfigHash {
				return fmt.Errorf("invalid funds activate transition: %+v control=%+v", p, r.control)
			}
			r.control.ControlVersion = p.ControlVersion
			r.control.FundsModeEnabled = p.NewFlags.FundsModeEnabled
			r.control.FundsTradingEnabled = p.NewFlags.FundsTradingEnabled
		case *wal.SimulatedCreditAppliedPayload:
			r.credits[p.CreditID] = ledger.Credit{
				CreditID: p.CreditID, AccountID: p.AccountID, AssetID: p.AssetID, Amount: p.Amount,
				JournalID: p.JournalID, SourceType: p.SourceType, SourceID: p.SourceID,
				SourceOrdinal: p.SourceOrdinal, RequestID: p.RequestID, EventSequence: seq,
			}
		case *wal.JournalPostedPayload:
			postings := make([]ledger.Posting, len(p.Postings))
			for i, posting := range p.Postings {
				postings[i] = ledger.Posting(posting)
			}
			journal := ledger.Journal{
				JournalID: p.JournalID, SourceType: p.SourceType, SourceID: p.SourceID,
				SourceOrdinal: p.SourceOrdinal, AssetID: p.AssetID, ReservationID: p.ReservationID,
				Postings: postings, EventSequence: seq, CommandSequence: batch.CommandSequence,
			}
			if p.SourceType == wal.JournalSimulatedCredit {
				minSystem, ok := r.minActiveSystemAccount()
				if !ok {
					return errors.New("simulated credit without active SYSTEM account")
				}
				debitAccount := uint64(0)
				for _, posting := range p.Postings {
					if posting.Direction == wal.DirectionDebit &&
						posting.LedgerAccountCode == wal.LedgerExternalClearing {
						debitAccount = posting.AccountID
					}
				}
				if debitAccount != minSystem {
					return fmt.Errorf("simulated credit SYSTEM account = %d want min active %d", debitAccount, minSystem)
				}
				credit := r.credits[p.SourceID]
				if credit.CreditID == 0 || credit.JournalID != p.JournalID || p.SourceID != credit.CreditID {
					return fmt.Errorf("simulated credit journal %d not linked to credit %d", p.JournalID, p.SourceID)
				}
			}
			r.journals[p.JournalID] = journal
			r.journalSources[ledger.JournalSourceKey{
				SourceType: p.SourceType, SourceID: p.SourceID, SourceOrdinal: p.SourceOrdinal,
			}] = p.JournalID
			if err := r.applyProjectJournal(journal); err != nil {
				return err
			}
			for _, posting := range p.Postings {
				noteAffected(posting.AccountID)
			}
		case *wal.OrderAcceptedPayload:
			r.orders[p.OrderID] = ledger.Order{
				OrderID: p.OrderID, ClientOrderID: p.ClientOrderID, Market: event.Data.Market,
				AccountID: p.AccountID, ReservationID: p.ReservationID, Side: p.Side, OrderType: p.OrderType,
				Price: p.Price, OriginalSize: p.OriginalSize, RemainingSize: p.OriginalSize,
				Status: ledger.OrderNew, Version: p.OrderVersion, LastEventSeq: seq,
			}
		case *wal.OrderRejectedPayload:
			r.orders[p.OrderID] = ledger.Order{
				OrderID: p.OrderID, ClientOrderID: p.ClientOrderID, Market: event.Data.Market,
				AccountID: p.AccountID, ReservationID: 0, Side: p.Side, OrderType: p.OrderType,
				Price: 0, OriginalSize: p.OriginalSize, RemainingSize: 0, FilledSize: 0, CanceledSize: 0,
				Status: ledger.OrderRejected, Version: p.OrderVersion,
			}
		case *wal.OrderOpenedPayload:
			order, ok := r.orders[p.OrderID]
			if !ok {
				return fmt.Errorf("OrderOpened order %d missing", p.OrderID)
			}
			if p.PlacementSeq != r.lastPlacementSeq+1 {
				return fmt.Errorf("OrderOpened placementSeq %d want %d", p.PlacementSeq, r.lastPlacementSeq+1)
			}
			r.lastPlacementSeq = p.PlacementSeq
			order.Version = p.OrderVersion
			order.PlacementSeq = p.PlacementSeq
			if order.FilledSize == 0 {
				order.Status = ledger.OrderOpen
			} else {
				order.Status = ledger.OrderPartiallyFilled
			}
			order.LastEventSeq = seq
			r.orders[p.OrderID] = order
		case *wal.TradeExecutedPayload:
			taker, ok := r.orders[p.TakerOrderID]
			if !ok {
				return fmt.Errorf("taker order %d missing", p.TakerOrderID)
			}
			maker, ok := r.orders[p.MakerOrderID]
			if !ok {
				return fmt.Errorf("maker order %d missing", p.MakerOrderID)
			}
			r.trades[p.TradeID] = ledger.Trade{
				TradeID: p.TradeID, Market: event.Data.Market, TakerOrderID: p.TakerOrderID,
				MakerOrderID: p.MakerOrderID, Price: p.Price, Quantity: p.Quantity,
				TakerSide: p.TakerSide, MakerSide: p.MakerSide, EventSequence: seq,
				CommandSequence:      batch.CommandSequence,
				TakerRemainingBefore: taker.RemainingSize, TakerRemainingAfter: taker.RemainingSize - p.Quantity,
				MakerRemainingBefore: maker.RemainingSize, MakerRemainingAfter: maker.RemainingSize - p.Quantity,
			}
		case *wal.OrderPartiallyFilledPayload:
			order, ok := r.orders[p.OrderID]
			if !ok || order.Version != p.OrderVersion-1 {
				return fmt.Errorf("partially filled order %d state invalid", p.OrderID)
			}
			order.FilledSize = p.CumulativeFilledSize
			order.RemainingSize = p.RemainingSize
			order.Version = p.OrderVersion
			order.LastTradeID = p.TradeID
			order.LastEventSeq = seq
			order.Status = ledger.OrderPartiallyFilled
			r.orders[p.OrderID] = order
		case *wal.OrderFilledPayload:
			order, ok := r.orders[p.OrderID]
			if !ok || order.Version != p.OrderVersion-1 {
				return fmt.Errorf("filled order %d state invalid", p.OrderID)
			}
			order.FilledSize = p.CumulativeFilledSize
			order.RemainingSize = p.RemainingSize
			order.Version = p.OrderVersion
			order.LastTradeID = p.TradeID
			order.LastEventSeq = seq
			order.Status = ledger.OrderFilled
			r.orders[p.OrderID] = order
		case *wal.OrderCanceledPayload:
			order, ok := r.orders[p.OrderID]
			if !ok {
				return fmt.Errorf("canceled order %d missing", p.OrderID)
			}
			order.CanceledSize = p.CanceledSize
			order.RemainingSize = 0
			order.Status = ledger.OrderCanceled
			order.Version = p.OrderVersion
			order.LastEventSeq = seq
			r.orders[p.OrderID] = order
		case *wal.TradeSettledPayload:
			trade, ok := r.trades[p.TradeID]
			if !ok {
				return fmt.Errorf("settled trade %d missing", p.TradeID)
			}
			trade.Settlement = &ledger.TradeSettlement{
				TradeID: p.TradeID, SettlementGroupID: p.SettlementGroupID,
				BuyerAccountID: p.BuyerAccountID, SellerAccountID: p.SellerAccountID,
				BuyerReservationID: p.BuyerReservationID, SellerReservationID: p.SellerReservationID,
				BaseAssetID: p.BaseAssetID, QuoteAssetID: p.QuoteAssetID,
				BaseAmount: p.BaseAmount, QuoteAmount: p.QuoteAmount,
				BuyerConsumedQuote: p.BuyerConsumedQuote, BuyerReleasedQuote: p.BuyerReleasedQuote,
				SellerConsumedBase: p.SellerConsumedBase, SellerBaseReleased: p.SellerBaseReleased,
				QuoteJournalID: p.QuoteJournalID, BaseJournalID: p.BaseJournalID,
			}
			r.trades[p.TradeID] = trade
		case *wal.ReservationCreatedPayload:
			reservation := ledger.Reservation{
				ReservationID: p.ReservationID, AccountID: p.AccountID, OrderID: p.OrderID,
				AssetID: p.AssetID, InitialAmount: p.InitialAmount, RemainingAmount: p.RemainingAmount,
				ConsumedAmount: p.ConsumedAmount, ReleasedAmount: p.ReleasedAmount,
				Version: p.Version, Status: p.Status,
			}
			if reservation.Version != 1 || reservation.Status != wal.ReservationActive ||
				reservation.RemainingAmount != reservation.InitialAmount {
				return fmt.Errorf("invalid ReservationCreated %+v", reservation)
			}
			r.reservations[p.ReservationID] = reservation
			makeEntry(p.ReservationID, seq, batch.CommandSequence, wal.ReservationOrderFunding,
				p.OrderID, 1, ledger.MutationCreated, wal.ReservationReason("ORDER_FUNDING"),
				p.InitialAmount, 0, p.InitialAmount, p.FundingJournalID)
		case *wal.ReservationConsumedPayload:
			if err := r.applyReservationMutation(*p, seq, batch.CommandSequence, ledger.MutationConsumed); err != nil {
				return err
			}
		case *wal.ReservationReleasedPayload:
			converted := wal.ReservationConsumedPayload(*p)
			if err := r.applyReservationMutation(converted, seq, batch.CommandSequence, ledger.MutationReleased); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported event payload type %T", event.Data.Payload)
		}
	}

	// Validate and apply account version changes based on the affected accounts.
	if len(batch.AccountVersionChanges) != len(affected) {
		return fmt.Errorf("accountVersionChanges count %d != affected %d", len(batch.AccountVersionChanges), len(affected))
	}
	ids := make([]uint64, 0, len(affected))
	for id := range affected {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, change := range batch.AccountVersionChanges {
		if change.AccountID != ids[i] {
			return fmt.Errorf("accountVersionChanges[%d] accountId %d want %d", i, change.AccountID, ids[i])
		}
		if change.ExpectedSequence != affected[change.AccountID] ||
			change.NewSequence != change.ExpectedSequence+1 {
			return fmt.Errorf("accountVersionChanges[%d] sequences %d->%d want %d->%d", i,
				change.ExpectedSequence, change.NewSequence, affected[change.AccountID], affected[change.AccountID]+1)
		}
		account := r.accounts[change.AccountID]
		account.Sequence = change.NewSequence
		r.accounts[change.AccountID] = account
	}

	// Validate and advance ID cursors in event order.
	consume := func(name string, next *uint64, ids []uint64) error {
		for _, id := range ids {
			if id != *next {
				return fmt.Errorf("%s consumed id %d want %d", name, id, *next)
			}
			*next = *next + 1
		}
		return nil
	}
	var orderIDs, tradeIDs, reservationIDs, journalIDs, creditIDs []uint64
	for _, event := range batch.Events {
		switch p := event.Data.Payload.(type) {
		case *wal.OrderAcceptedPayload:
			orderIDs = append(orderIDs, p.OrderID)
		case *wal.OrderRejectedPayload:
			orderIDs = append(orderIDs, p.OrderID)
		case *wal.TradeExecutedPayload:
			tradeIDs = append(tradeIDs, p.TradeID)
		case *wal.ReservationCreatedPayload:
			reservationIDs = append(reservationIDs, p.ReservationID)
		case *wal.JournalPostedPayload:
			journalIDs = append(journalIDs, p.JournalID)
		case *wal.SimulatedCreditAppliedPayload:
			creditIDs = append(creditIDs, p.CreditID)
		}
	}
	if err := consume("NextOrderID", &r.cursors.NextOrderID, orderIDs); err != nil {
		return err
	}
	if err := consume("NextTradeID", &r.cursors.NextTradeID, tradeIDs); err != nil {
		return err
	}
	if err := consume("NextReservationID", &r.cursors.NextReservationID, reservationIDs); err != nil {
		return err
	}
	if err := consume("NextJournalID", &r.cursors.NextJournalID, journalIDs); err != nil {
		return err
	}
	if err := consume("NextCreditID", &r.cursors.NextCreditID, creditIDs); err != nil {
		return err
	}
	r.cursors.LastAppliedWALSequence = batch.WALSequence
	r.cursors.LastAppliedCommandSequence = batch.CommandSequence
	r.cursors.LastAppliedEventSequence = batch.Events[len(batch.Events)-1].Data.EventSequence
	r.idempotencyIndex[key] = ledger.IdempotencyRecord{
		RequestHash: expectedResult.RequestHash,
		Result:      expectedResult,
	}
	return nil
}

func (r *fixedSeedReference) applyReservationMutation(p wal.ReservationConsumedPayload, seq, commandSeq uint64, mutation ledger.MutationType) error {
	reservation, ok := r.reservations[p.ReservationID]
	if !ok {
		return fmt.Errorf("reservation %d missing for mutation", p.ReservationID)
	}
	if p.RemainingBefore != reservation.RemainingAmount ||
		p.RemainingAfter != p.RemainingBefore-p.Amount || p.Amount <= 0 {
		return fmt.Errorf("reservation %d mutation chain invalid: %+v state=%+v", p.ReservationID, p, reservation)
	}
	reservation.RemainingAmount = p.RemainingAfter
	if mutation == ledger.MutationConsumed {
		reservation.ConsumedAmount += p.Amount
	} else {
		reservation.ReleasedAmount += p.Amount
	}
	reservation.Version++
	if reservation.RemainingAmount == 0 {
		reservation.Status = wal.ReservationClosed
	} else {
		reservation.Status = wal.ReservationActive
	}
	r.reservations[p.ReservationID] = reservation
	entryKey := ledger.ReservationEntryKey{ReservationID: p.ReservationID, EventSequence: seq}
	sourceKey := ledger.ReservationEntrySourceKey{
		ReservationID: p.ReservationID, SourceType: p.SourceType,
		SourceID: p.SourceID, SourceOrdinal: p.SourceOrdinal,
	}
	if _, exists := r.reservationEntrySources[sourceKey]; exists {
		return fmt.Errorf("duplicate reservation entry source %+v", sourceKey)
	}
	entry := ledger.ReservationEntry{
		ReservationID: p.ReservationID, EventSequence: seq, CommandSequence: commandSeq,
		SourceType: p.SourceType, SourceID: p.SourceID, SourceOrdinal: p.SourceOrdinal,
		MutationType: mutation, Reason: p.Reason, Amount: p.Amount,
		RemainingBefore: p.RemainingBefore, RemainingAfter: p.RemainingAfter, JournalID: p.JournalID,
	}
	r.reservationEntries[entryKey] = entry
	r.reservationEntrySources[sourceKey] = entryKey
	return nil
}

// orderbooks derives FIFO price levels independently from reference orders.
func (r *fixedSeedReference) orderbooks() map[string]*ledger.Orderbook {
	books := make(map[string]*ledger.Orderbook, len(r.markets))
	for market := range r.markets {
		books[market] = &ledger.Orderbook{Market: market, Bids: []ledger.PriceLevel{}, Asks: []ledger.PriceLevel{}}
	}
	type levelKey struct {
		market string
		side   wal.Side
		price  int64
	}
	grouped := make(map[levelKey][]ledger.Order)
	for _, order := range r.orders {
		if order.OrderType != wal.OrderLimit ||
			(order.Status != ledger.OrderOpen && order.Status != ledger.OrderPartiallyFilled) {
			continue
		}
		key := levelKey{market: order.Market, side: order.Side, price: order.Price}
		grouped[key] = append(grouped[key], order)
	}
	type marketSide struct {
		side  wal.Side
		price int64
	}
	keysByMarket := make(map[string][]marketSide)
	for key := range grouped {
		keysByMarket[key.market] = append(keysByMarket[key.market], marketSide{side: key.side, price: key.price})
	}
	for market, keys := range keysByMarket {
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].side == wal.SideBid && keys[j].side == wal.SideBid {
				return keys[i].price > keys[j].price
			}
			if keys[i].side == wal.SideAsk && keys[j].side == wal.SideAsk {
				return keys[i].price < keys[j].price
			}
			return keys[i].side == wal.SideBid
		})
		for _, key := range keys {
			orders := grouped[levelKey{market: market, side: key.side, price: key.price}]
			sort.Slice(orders, func(i, j int) bool {
				if orders[i].PlacementSeq != orders[j].PlacementSeq {
					return orders[i].PlacementSeq < orders[j].PlacementSeq
				}
				return orders[i].OrderID < orders[j].OrderID
			})
			level := ledger.PriceLevel{Price: key.price}
			for _, order := range orders {
				level.OrderIDs = append(level.OrderIDs, order.OrderID)
				level.TotalVolume += order.RemainingSize
			}
			if key.side == wal.SideBid {
				books[market].Bids = append(books[market].Bids, level)
			} else {
				books[market].Asks = append(books[market].Asks, level)
			}
		}
	}
	return books
}

// assertFixedSeedReferenceMatches compares every state collection field by field
// and reports the seed plus the generated operation sequence on mismatch.
func assertFixedSeedReferenceMatches(t *testing.T, seed int64, opLog []string, ref *fixedSeedReference, got *ledger.StateStore) {
	t.Helper()
	fail := func(name string, detail string) {
		t.Fatalf("seed=%d reference mismatch on %s: %s\nop sequence:\n%s",
			seed, name, detail, strings.Join(opLog, "\n"))
	}
	if !reflect.DeepEqual(ref.accounts, got.Accounts) {
		fail("Accounts", fmt.Sprintf("ref=%+v got=%+v", ref.accounts, got.Accounts))
	}
	if !reflect.DeepEqual(ref.assets, got.Assets) {
		fail("Assets", fmt.Sprintf("ref=%+v got=%+v", ref.assets, got.Assets))
	}
	if !reflect.DeepEqual(ref.balances, got.Balances) {
		fail("Balances", fmt.Sprintf("ref=%+v got=%+v", ref.balances, got.Balances))
	}
	if !reflect.DeepEqual(ref.systemBalances, got.SystemBalances) {
		fail("SystemBalances", fmt.Sprintf("ref=%+v got=%+v", ref.systemBalances, got.SystemBalances))
	}
	if !reflect.DeepEqual(ref.journals, got.Journals) {
		fail("Journals", fmt.Sprintf("ref=%+v got=%+v", ref.journals, got.Journals))
	}
	if !reflect.DeepEqual(ref.journalSources, got.JournalSources) {
		fail("JournalSources", fmt.Sprintf("ref=%+v got=%+v", ref.journalSources, got.JournalSources))
	}
	if !reflect.DeepEqual(ref.credits, got.Credits) {
		fail("Credits", fmt.Sprintf("ref=%+v got=%+v", ref.credits, got.Credits))
	}
	if !reflect.DeepEqual(ref.reservations, got.Reservations) {
		fail("Reservations", fmt.Sprintf("ref=%+v got=%+v", ref.reservations, got.Reservations))
	}
	if !reflect.DeepEqual(ref.reservationEntries, got.ReservationEntries) {
		fail("ReservationEntries", fmt.Sprintf("ref=%+v got=%+v", ref.reservationEntries, got.ReservationEntries))
	}
	if !reflect.DeepEqual(ref.reservationEntrySources, got.ReservationEntrySources) {
		fail("ReservationEntrySources", fmt.Sprintf("ref=%+v got=%+v", ref.reservationEntrySources, got.ReservationEntrySources))
	}
	if !reflect.DeepEqual(ref.orders, got.Orders) {
		fail("Orders", fmt.Sprintf("ref=%+v got=%+v", ref.orders, got.Orders))
	}
	if !reflect.DeepEqual(ref.trades, got.Trades) {
		fail("Trades", fmt.Sprintf("ref=%+v got=%+v", ref.trades, got.Trades))
	}
	if ref.lastPlacementSeq != got.LastPlacementSeq {
		fail("LastPlacementSeq", fmt.Sprintf("ref=%d got=%d", ref.lastPlacementSeq, got.LastPlacementSeq))
	}
	if !reflect.DeepEqual(ref.control, got.Control) {
		fail("Control", fmt.Sprintf("ref=%+v got=%+v", ref.control, got.Control))
	}
	if !reflect.DeepEqual(ref.cursors, got.Cursors) {
		fail("Cursors", fmt.Sprintf("ref=%+v got=%+v", ref.cursors, got.Cursors))
	}
	if !reflect.DeepEqual(ref.idempotencyIndex, got.IdempotencyIndex) {
		fail("IdempotencyIndex", fmt.Sprintf("ref entries=%d got entries=%d", len(ref.idempotencyIndex), len(got.IdempotencyIndex)))
	}
	if !reflect.DeepEqual(ref.markets, got.Markets) || ref.maxIdempotencyEntries != got.MaxIdempotencyEntries {
		fail("Config", fmt.Sprintf("ref markets=%d max=%d got markets=%d max=%d",
			len(ref.markets), ref.maxIdempotencyEntries, len(got.Markets), got.MaxIdempotencyEntries))
	}
	refBooks := ref.orderbooks()
	if !reflect.DeepEqual(refBooks, got.Orderbooks) {
		fail("Orderbooks", fmt.Sprintf("ref=%+v got=%+v", refBooks, got.Orderbooks))
	}
	if got.Cursors.LastAppliedWALSequence != uint64(len(got.IdempotencyIndex)) {
		fail("CursorIndex", fmt.Sprintf("wal=%d index=%d", got.Cursors.LastAppliedWALSequence, len(got.IdempotencyIndex)))
	}
}

// TestStage36FixedSeedModelReference verifies the fixed-seed model test: a
// deterministic PRNG (seed 20261224) drives management, credit, limit/market
// orders, cancellation and read-only queries against the Engine while an
// independent test-local reference reconstructs the full ledger state from the
// emitted WAL records without using production Planner/Apply helpers. It checks
// independent RequestHash canonical encoding, DEC-10 SYSTEM account selection,
// orders/trades/settlements/reservations/journals/balances/orderbooks/cursors/
// idempotency index field-by-field, and reports the seed plus operation sequence
// on failure.
func TestStage36FixedSeedModelReference(t *testing.T) {
	const seed int64 = 20261224
	bindingVector := ledger.MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}
	if got := fmt.Sprintf("%x", fixedSeedRefBindingHash(bindingVector)); got !=
		"988eb860606e4992cbb970c7f77607629f152ceaeb0f47baf0d86898ec749759" {
		t.Fatalf("seed=%d independent binding hash vector mismatch: %s", seed, got)
	}
	if got := fmt.Sprintf("%x", fixedSeedRefMarketsHash([]ledger.MarketBinding{bindingVector})); got !=
		"699d3832b04089cc5d876933649ec287e7b646a41e1ba99b7eb1aa591e68e319" {
		t.Fatalf("seed=%d independent markets hash vector mismatch: %s", seed, got)
	}

	rng := rand.New(rand.NewSource(seed))
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	commandHashes := make(map[ledger.IdempotencyKey][32]byte)
	var opLog []string
	recordCommand := func(op int, cmd Command) (Reply, error) {
		scope, err := fixedSeedRefScope(cmd)
		if err != nil {
			return Reply{}, err
		}
		hash, err := fixedSeedRefRequestHash(cmd, scope)
		if err != nil {
			return Reply{}, err
		}
		key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: scope, Key: cmd.IdempotencyKey}
		if _, exists := commandHashes[key]; exists {
			return Reply{}, fmt.Errorf("duplicate idempotency key %+v", key)
		}
		commandHashes[key] = hash
		return eng.Submit(context.Background(), cmd)
	}

	var expectedWAL, expectedCmd uint64
	for i, cmd := range bootstrapCommands() {
		cmd = withMeta(cmd, i+1)
		reply, err := recordCommand(-1, cmd)
		if err != nil {
			t.Fatalf("seed=%d bootstrap op=%d submit: %v", seed, i, err)
		}
		if reply.Err != nil || reply.ManagementResult == nil {
			t.Fatalf("seed=%d bootstrap op=%d reply=%+v err=%v", seed, i, reply, reply.Err)
		}
		expectedWAL++
		expectedCmd++
		if reply.WALSequence != expectedWAL || reply.CommandSequence != expectedCmd {
			t.Fatalf("seed=%d bootstrap op=%d sequences wal=%d cmd=%d want %d/%d",
				seed, i, reply.WALSequence, reply.CommandSequence, expectedWAL, expectedCmd)
		}
	}

	var resting []fixedSeedRestingOrder
	var managedAccounts []uint64
	accountStatus := make(map[uint64]string)
	var limitOps, marketOps, cancelOps, queryOps, managementOps int
	for step := 0; step < 48; step++ {
		kind := rng.Intn(6)
		switch kind {
		case 0, 1:
			limitOps++
			bid := rng.Intn(2) == 0
			accountID := uint64(2)
			price := int64(100_000 + rng.Intn(5)*1000)
			if !bid {
				accountID = 3
				price = int64(2_000_000 + rng.Intn(5)*1000)
			}
			qty := int64(100 * (1 + rng.Intn(3)))
			cmd := limitOrderCommand(accountID, fmt.Sprintf("seed-cid-%d", step), fmt.Sprintf("seed-order-%d", step), bid, price, qty)
			opLog = append(opLog, fmt.Sprintf("step=%d place_limit acct=%d bid=%v price=%d qty=%d", step, accountID, bid, price, qty))
			reply, err := recordCommand(step, cmd)
			if err != nil {
				t.Fatalf("seed=%d step=%d place limit submit: %v\n%s", seed, step, err, strings.Join(opLog, "\n"))
			}
			if reply.Err != nil || reply.OrderID == 0 {
				t.Fatalf("seed=%d step=%d place limit reply=%+v err=%v\n%s", seed, step, reply, reply.Err, strings.Join(opLog, "\n"))
			}
			expectedWAL++
			expectedCmd++
			if reply.WALSequence != expectedWAL || reply.CommandSequence != expectedCmd {
				t.Fatalf("seed=%d step=%d sequences wal=%d cmd=%d want %d/%d", seed, step,
					reply.WALSequence, reply.CommandSequence, expectedWAL, expectedCmd)
			}
			resting = append(resting, fixedSeedRestingOrder{orderID: reply.OrderID, accountID: accountID})
		case 2:
			if len(resting) == 0 {
				opLog = append(opLog, fmt.Sprintf("step=%d cancel_skipped_no_resting", step))
				continue
			}
			idx := rng.Intn(len(resting))
			target := resting[idx]
			cmd := cancelOrderCommand(target.accountID, target.orderID, MarketETH, fmt.Sprintf("seed-cancel-%d", step))
			opLog = append(opLog, fmt.Sprintf("step=%d cancel acct=%d order=%d", step, target.accountID, target.orderID))
			reply, err := recordCommand(step, cmd)
			if err != nil {
				t.Fatalf("seed=%d step=%d cancel submit: %v\n%s", seed, step, err, strings.Join(opLog, "\n"))
			}
			if reply.Err != nil || reply.OrderID != target.orderID {
				t.Fatalf("seed=%d step=%d cancel reply=%+v err=%v\n%s", seed, step, reply, reply.Err, strings.Join(opLog, "\n"))
			}
			expectedWAL++
			expectedCmd++
			if reply.WALSequence != expectedWAL || reply.CommandSequence != expectedCmd {
				t.Fatalf("seed=%d step=%d sequences wal=%d cmd=%d want %d/%d", seed, step,
					reply.WALSequence, reply.CommandSequence, expectedWAL, expectedCmd)
			}
			cancelOps++
			resting = append(resting[:idx], resting[idx+1:]...)
		case 3:
			marketOps++
			buy := rng.Intn(2) == 0
			qty := int64(100 * (1 + rng.Intn(2)))
			price := int64(1_000_000 + rng.Intn(5)*1000)
			makerAccount := uint64(3)
			makerBid := false
			takerAccount := uint64(2)
			if !buy {
				makerAccount = 2
				makerBid = true
				takerAccount = 3
			}
			makerCmd := limitOrderCommand(makerAccount, fmt.Sprintf("seed-temp-cid-%d", step),
				fmt.Sprintf("seed-temp-%d", step), makerBid, price, qty)
			opLog = append(opLog, fmt.Sprintf("step=%d temp_maker acct=%d bid=%v price=%d qty=%d", step, makerAccount, makerBid, price, qty))
			makerReply, err := recordCommand(step, makerCmd)
			if err != nil || makerReply.Err != nil || makerReply.OrderID == 0 {
				t.Fatalf("seed=%d step=%d temp maker reply=%+v err=%v/%v\n%s", seed, step, makerReply, err, makerReply.Err, strings.Join(opLog, "\n"))
			}
			expectedWAL++
			expectedCmd++
			marketCmd := marketOrderCommand(takerAccount, fmt.Sprintf("seed-mkt-cid-%d", step),
				fmt.Sprintf("seed-market-%d", step), buy, qty)
			opLog = append(opLog, fmt.Sprintf("step=%d market acct=%d buy=%v qty=%d", step, takerAccount, buy, qty))
			marketReply, err := recordCommand(step, marketCmd)
			if err != nil || marketReply.Err != nil || marketReply.OrderID == 0 {
				t.Fatalf("seed=%d step=%d market reply=%+v err=%v/%v\n%s", seed, step, marketReply, err, marketReply.Err, strings.Join(opLog, "\n"))
			}
			expectedWAL++
			expectedCmd++
			if marketReply.WALSequence != expectedWAL || marketReply.CommandSequence != expectedCmd {
				t.Fatalf("seed=%d step=%d sequences wal=%d cmd=%d want %d/%d", seed, step,
					marketReply.WALSequence, marketReply.CommandSequence, expectedWAL, expectedCmd)
			}
			if len(marketReply.MatchesSummary) != 1 ||
				marketReply.MatchesSummary[0].MakerOrderID != makerReply.OrderID ||
				marketReply.MatchesSummary[0].Price != price || marketReply.MatchesSummary[0].Size != qty {
				t.Fatalf("seed=%d step=%d unexpected market matches=%+v maker=%d price=%d qty=%d\n%s",
					seed, step, marketReply.MatchesSummary, makerReply.OrderID, price, qty, strings.Join(opLog, "\n"))
			}
		case 4:
			queryOps++
			beforeWAL := eng.StateSnapshot().Cursors.LastAppliedWALSequence
			reply := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
			afterWAL := eng.StateSnapshot().Cursors.LastAppliedWALSequence
			opLog = append(opLog, fmt.Sprintf("step=%d query", step))
			if reply.Book == nil || afterWAL != beforeWAL {
				t.Fatalf("seed=%d step=%d query invalid book=%v wal %d->%d\n%s",
					seed, step, reply.Book != nil, beforeWAL, afterWAL, strings.Join(opLog, "\n"))
			}
		case 5:
			sub := rng.Intn(4)
			if sub == 0 || len(managedAccounts) == 0 {
				accountID := uint64(100 + step)
				cmd := Command{
					Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: accountID, AccountType: wal.AccountUser},
					IdempotencyKey: fmt.Sprintf("seed-account-%d", step), ClientID: "client-test",
					RequestID: fmt.Sprintf("req-seed-account-%d", step),
				}
				opLog = append(opLog, fmt.Sprintf("step=%d create_account acct=%d", step, accountID))
				reply, err := recordCommand(step, cmd)
				if err != nil || reply.Err != nil || reply.ManagementResult == nil {
					t.Fatalf("seed=%d step=%d create account reply=%+v err=%v/%v\n%s", seed, step, reply, err, reply.Err, strings.Join(opLog, "\n"))
				}
				expectedWAL++
				expectedCmd++
				managementOps++
				managedAccounts = append(managedAccounts, accountID)
				accountStatus[accountID] = "ACTIVE"
			} else if sub == 1 || sub == 2 {
				assetID := "ETH"
				if rng.Intn(2) == 0 {
					assetID = "USDT"
				}
				target := uint64(2)
				if rng.Intn(2) == 0 {
					target = 3
				}
				amount := int64(1000 * (1 + rng.Intn(5)))
				cmd := Command{
					Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: target, AssetID: assetID, Amount: amount},
					IdempotencyKey: fmt.Sprintf("seed-credit-%d", step), ClientID: "client-test",
					RequestID: fmt.Sprintf("req-seed-credit-%d", step),
				}
				opLog = append(opLog, fmt.Sprintf("step=%d simulated_credit acct=%d asset=%s amount=%d", step, target, assetID, amount))
				reply, err := recordCommand(step, cmd)
				if err != nil || reply.Err != nil || reply.ManagementResult == nil {
					t.Fatalf("seed=%d step=%d credit reply=%+v err=%v/%v\n%s", seed, step, reply, err, reply.Err, strings.Join(opLog, "\n"))
				}
				expectedWAL++
				expectedCmd++
				managementOps++
			} else {
				idx := rng.Intn(len(managedAccounts))
				accountID := managedAccounts[idx]
				current := accountStatus[accountID]
				next := "FROZEN"
				if current == "FROZEN" {
					next = "ACTIVE"
				}
				cmd := Command{
					Type: CmdChangeAccountStatus,
					ChangeAccountStatus: &ChangeAccountStatusArgs{
						AccountID: accountID, ExpectedStatus: current, NewStatus: next,
						Reason: "seed-status", Actor: wal.ActorSystem,
					},
					IdempotencyKey: fmt.Sprintf("seed-status-%d", step), ClientID: "client-test",
					RequestID: fmt.Sprintf("req-seed-status-%d", step),
				}
				opLog = append(opLog, fmt.Sprintf("step=%d change_account_status acct=%d %s->%s", step, accountID, current, next))
				reply, err := recordCommand(step, cmd)
				if err != nil || reply.Err != nil || reply.ManagementResult == nil {
					t.Fatalf("seed=%d step=%d status reply=%+v err=%v/%v\n%s", seed, step, reply, err, reply.Err, strings.Join(opLog, "\n"))
				}
				expectedWAL++
				expectedCmd++
				managementOps++
				accountStatus[accountID] = next
			}
		}
	}

	if limitOps == 0 || marketOps == 0 || cancelOps == 0 || queryOps == 0 || managementOps == 0 {
		t.Fatalf("seed=%d operation coverage incomplete: limit=%d market=%d cancel=%d query=%d management=%d\n%s",
			seed, limitOps, marketOps, cancelOps, queryOps, managementOps, strings.Join(opLog, "\n"))
	}
	engineState := eng.StateSnapshot()
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("seed=%d CloseWithError: %v", seed, err)
	}
	records := strictWALRecords(t, path, cfg)
	if uint64(len(records)) != expectedWAL {
		t.Fatalf("seed=%d WAL records=%d want %d", seed, len(records), expectedWAL)
	}
	if len(commandHashes) != len(records) {
		t.Fatalf("seed=%d command hashes=%d want %d", seed, len(commandHashes), len(records))
	}
	ref := newFixedSeedReference(cfg)
	for _, record := range records {
		if err := ref.applyRecord(record, commandHashes); err != nil {
			t.Fatalf("seed=%d reference replay WAL %d: %v\nop sequence:\n%s", seed, record.WALSequence, err, strings.Join(opLog, "\n"))
		}
	}
	assertFixedSeedReferenceMatches(t, seed, opLog, ref, engineState)
}
