package engine

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func TestEngineConcurrentPlaceLimitOrders(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	baseState := eng.StateSnapshot()
	baseSeq := baseState.Cursors.LastAppliedWALSequence

	start := make(chan struct{})
	const n = 16
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			account := uint64(2)
			bid := true
			price := int64(800_000 + i*1000)
			if i%2 == 1 {
				account = 3
				bid = false
				price = int64(1_200_000 + i*1000)
			}
			cmd := limitOrderCommand(account, fmt.Sprintf("conc-cid-%d", i), fmt.Sprintf("conc-key-%d", i), bid, price, 100)
			_, err := eng.Submit(context.Background(), cmd)
			errs[i] = err
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent order %d failed: %v", i, err)
		}
	}
	state := eng.StateSnapshot()
	if state.Cursors.LastAppliedWALSequence != baseSeq+n {
		t.Fatalf("WAL sequence = %d, want %d", state.Cursors.LastAppliedWALSequence, baseSeq+n)
	}
	if len(state.Orders) != n {
		t.Fatalf("order count = %d, want %d", len(state.Orders), n)
	}
	for id := uint64(1); id <= n; id++ {
		if _, ok := state.Orders[id]; !ok {
			t.Fatalf("missing order id %d", id)
		}
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid: %v", err)
	}
}

func TestEngineSubmitAfterClose(t *testing.T) {
	eng := newTestEngine(t)
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	_, err := eng.Submit(context.Background(), Command{
		Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH},
	})
	if !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("GetBook after close error = %v, want ErrEngineClosed", err)
	}
	_, err = eng.Submit(context.Background(), limitOrderCommand(2, "cid", "after-close", true, 1_000_000, 100))
	if !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("write after close error = %v, want ErrEngineClosed", err)
	}
	reply := make(chan Reply, 1)
	if err := eng.Enqueue(Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}, Reply: reply}); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Enqueue after close error = %v, want ErrEngineClosed", err)
	}
}

func TestEngineCloseDrainsQueuedCommands(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)

	entered := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	eng.applyFn = func(state *ledger.StateStore, batch wal.EventBatch, expected uint64) (*ledger.StateStore, error) {
		once.Do(func() {
			close(entered)
			<-gate
		})
		return ledger.ApplyBatch(state, batch, expected)
	}

	reply1 := make(chan Reply, 1)
	cmd1 := limitOrderCommand(2, "drain-1", "drain-key-1", true, 1_000_000, 100)
	cmd1.Reply = reply1
	if err := eng.Enqueue(cmd1); err != nil {
		t.Fatalf("Enqueue cmd1: %v", err)
	}
	<-entered

	reply2 := make(chan Reply, 1)
	cmd2 := limitOrderCommand(2, "drain-2", "drain-key-2", true, 1_100_000, 100)
	cmd2.Reply = reply2
	if err := eng.Enqueue(cmd2); err != nil {
		t.Fatalf("Enqueue cmd2: %v", err)
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- eng.CloseWithError() }()
	<-eng.stop
	close(gate)

	select {
	case res := <-reply1:
		if res.Err != nil {
			t.Fatalf("cmd1 reply error: %v", res.Err)
		}
	case <-closeDone:
		t.Fatal("engine closed before cmd1 replied")
	}
	result2, err := eng.Wait(context.Background(), reply2)
	if err != nil {
		t.Fatalf("cmd2 not drained before close: %v", err)
	}
	if result2.Err != nil {
		t.Fatalf("cmd2 reply error: %v", result2.Err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	state := eng.StateSnapshot()
	if len(state.Orders) != 2 {
		t.Fatalf("drained orders = %d, want 2", len(state.Orders))
	}
}

func TestEngineClientCancelDoesNotAbortEnqueuedCommand(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	entered := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	eng.applyFn = func(state *ledger.StateStore, batch wal.EventBatch, expected uint64) (*ledger.StateStore, error) {
		once.Do(func() {
			close(entered)
			<-gate
		})
		return ledger.ApplyBatch(state, batch, expected)
	}

	ctx, cancel := context.WithCancel(context.Background())
	type result struct {
		reply Reply
		err   error
	}
	resCh := make(chan result, 1)
	go func() {
		reply, err := eng.Submit(ctx, limitOrderCommand(2, "cancel-ctx", "cancel-ctx-key", true, 1_000_000, 100))
		resCh <- result{reply: reply, err: err}
	}()
	<-entered
	cancel()
	res := <-resCh
	if !errors.Is(res.err, context.Canceled) {
		t.Fatalf("Submit error = %v, want context.Canceled", res.err)
	}
	close(gate)
	// The command stays queued/executing and must still publish.
	waitForState(t, eng, func(s *ledger.StateStore) bool { return len(s.Orders) == 1 })
}

func waitForState(t *testing.T, eng *Engine, cond func(*ledger.StateStore) bool) *ledger.StateStore {
	t.Helper()
	for {
		state := eng.StateSnapshot()
		if cond(state) {
			return state
		}
		// A bounded spin using another command round-trip avoids sleeps and
		// ensures the single-writer goroutine has processed the pending command.
		reply := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
		_ = reply
		state = eng.StateSnapshot()
		if cond(state) {
			return state
		}
		t.Fatal("condition not reached")
	}
}

func TestStage36StateSnapshotIsolation(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "snap-cid", "snap-key", true, 1_000_000, 100))
	original := eng.StateSnapshot()

	snap := eng.StateSnapshot()
	acct := snap.Accounts[2]
	acct.Status = wal.AccountFrozen
	snap.Accounts[2] = acct
	order := snap.Orders[1]
	order.Status = ledger.OrderCanceled
	snap.Orders[1] = order
	delete(snap.Markets, "ETH")
	snap.Control.FundsTradingEnabled = false
	for key, record := range snap.IdempotencyIndex {
		if record.Result.MatchesSummary != nil && len(*record.Result.MatchesSummary) == 0 {
			_ = record
		}
		record.Result.RetentionPolicy = "mutated"
		snap.IdempotencyIndex[key] = record
		break
	}
	live := eng.StateSnapshot()
	if !reflect.DeepEqual(original, live) {
		t.Fatal("mutating StateSnapshot affected published engine state")
	}
	if live.Accounts[2].Status != wal.AccountActive || live.Orders[1].Status != ledger.OrderOpen {
		t.Fatalf("published state corrupted: acct=%+v order=%+v", live.Accounts[2], live.Orders[1])
	}
}

func TestEngineMarketBindingFor(t *testing.T) {
	cfg := EngineConfig{
		Markets: []ledger.MarketBinding{
			{Market: "ETH", BaseAssetID: "ETH", QuoteAssetID: "USDT", PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1},
			{Market: "ALT", BaseAssetID: "ALT", QuoteAssetID: "USDT", PriceScale: 1000, QtyScale: 1000, TickSize: 2, LotSize: 3},
		},
		MaxIdempotencyEntries: 100,
	}
	eng := newTestEngineWithConfig(t, cfg)
	binding, ok := eng.MarketBindingFor(Market("ALT"))
	if !ok {
		t.Fatal("ALT binding missing")
	}
	if binding.PriceScale != 1000 || binding.TickSize != 2 || binding.LotSize != 3 {
		t.Fatalf("unexpected ALT binding: %+v", binding)
	}
	if _, ok := eng.MarketBindingFor(Market("NOPE")); ok {
		t.Fatal("unexpected binding for unknown market")
	}
	spec, err := eng.MarketSpecFor(Market("ALT"))
	if err != nil || spec.PriceScale != 1000 || int64(spec.LotSize) != 3 {
		t.Fatalf("MarketSpecFor conversion = %+v err=%v", spec, err)
	}
	if _, err := eng.MarketSpecFor(Market("NOPE")); !errors.Is(err, ErrMarketNotFound) {
		t.Fatalf("unknown MarketSpecFor error = %v", err)
	}
}

func TestStage36QueryNoStateMutation(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "q-cid", "q-key", true, 1_000_000, 100))
	before := eng.StateSnapshot()
	for i := 0; i < 20; i++ {
		reply := submitCommand(t, eng, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
		if reply.Book == nil || reply.Book.TotalBidVolume != 1 {
			t.Fatalf("query %d unexpected book: %+v", i, reply.Book)
		}
	}
	after := eng.StateSnapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("queries mutated state")
	}
	if len(after.IdempotencyIndex) != len(before.IdempotencyIndex) {
		t.Fatal("queries modified idempotency index")
	}
}

func TestStage36DeterministicConcurrencyMatrix(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	base := eng.StateSnapshot().Cursors.LastAppliedWALSequence
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			account := uint64(2)
			bid := true
			price := int64(700_000 + i*1000)
			if i%2 == 1 {
				account = 3
				bid = false
				price = int64(1_300_000 + i*1000)
			}
			_, err := eng.Submit(context.Background(), limitOrderCommand(account, fmt.Sprintf("matrix-cid-%d", i), fmt.Sprintf("matrix-key-%d", i), bid, price, 100))
			if err != nil {
				errs <- err
			}
		}(i)
	}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := eng.Submit(context.Background(), Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
			if err != nil {
				errs <- err
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		if err := eng.SaveSnapshot(); err != nil {
			errs <- err
		}
	}()
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent operation failed: %v", err)
	}
	state := eng.StateSnapshot()
	if state.Cursors.LastAppliedWALSequence != base+8 {
		t.Fatalf("WAL sequence = %d, want %d", state.Cursors.LastAppliedWALSequence, base+8)
	}
	if len(state.Orders) != 8 {
		t.Fatalf("order count = %d, want 8", len(state.Orders))
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid: %v", err)
	}
}
