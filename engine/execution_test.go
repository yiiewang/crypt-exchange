package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

// encodeWALRecordForBatchForTest encodes a real, complete WAL record for batch
// by using a temporary WAL with preceding dummy records to reach the batch's
// WALSequence. It is test-only and never touches the target WAL file.
func encodeWALRecordForBatchForTest(batch domain.EventBatch) ([]byte, error) {
	if batch.WALSequence == 0 {
		return nil, errors.New("batch WALSequence must be non-zero")
	}
	dir, err := os.MkdirTemp("", "crypto-exchange-wal-record-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	tmpPath := filepath.Join(dir, "wal.log")
	tmpWAL, err := wal.Open(tmpPath)
	if err != nil {
		return nil, err
	}
	closeOnErr := func(cause error) ([]byte, error) {
		_ = tmpWAL.Close()
		return nil, cause
	}
	for seq := uint64(1); seq < batch.WALSequence; seq++ {
		dummy := batch
		dummy.WALSequence = seq
		dummy.CommandSequence = seq
		dummy.IdempotencyKey = ""
		dummy.IdempotencyResult = nil
		if err := tmpWAL.Append(dummy); err != nil {
			return closeOnErr(err)
		}
	}
	if err := tmpWAL.Append(batch); err != nil {
		return closeOnErr(err)
	}
	if err := tmpWAL.Close(); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(tmpPath)
	if err != nil {
		return nil, err
	}
	var last []byte
	for offset := 0; offset < len(raw); {
		if offset+wal.HeaderSize > len(raw) {
			return nil, fmt.Errorf("truncated record header at offset %d", offset)
		}
		payloadLen := int(binary.BigEndian.Uint32(raw[offset+24 : offset+28]))
		end := offset + wal.HeaderSize + payloadLen
		if end > len(raw) {
			return nil, fmt.Errorf("truncated record payload at offset %d", offset)
		}
		last = append([]byte(nil), raw[offset:end]...)
		offset = end
	}
	if len(last) == 0 {
		return nil, errors.New("no WAL record encoded")
	}
	return last, nil
}

func TestWritePathPersistsBeforePublishAndGetBookWritesNoWAL(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)

	emptyBookReply := testSubmit(t, eng, Command{
		Type:    CmdGetBook,
		GetBook: &GetBookArgs{Market: MarketETH},
	})
	if emptyBookReply.Book == nil || emptyBookReply.CommandSequence != 0 ||
		emptyBookReply.WALSequence != 0 || emptyBookReply.EventSequenceStart != 0 ||
		emptyBookReply.EventSequenceEnd != 0 {
		t.Fatalf("unexpected empty get book reply: %+v", emptyBookReply)
	}
	if records := readRawWALRecords(t, path); len(records) != 0 {
		t.Fatalf("get book wrote WAL records: %d", len(records))
	}

	reply := testSubmit(t, eng, testLimitCmd(true, "10000", "10"))
	if reply.OrderID != 1 || reply.CommandSequence != 1 || reply.WALSequence != 1 ||
		reply.EventSequenceStart != 1 || reply.EventSequenceEnd != 2 {
		t.Fatalf("unexpected place reply: %+v", reply)
	}
	recordsAfterPlace := readRawWALRecords(t, path)
	if len(recordsAfterPlace) != 1 {
		t.Fatalf("WAL record count after place = %d want 1", len(recordsAfterPlace))
	}
	stateBeforeQueries := testSnapshot(t, eng)
	rawBeforeQueries, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}

	for i := 0; i < 5; i++ {
		bookReply := testSubmit(t, eng, Command{
			Type:    CmdGetBook,
			GetBook: &GetBookArgs{Market: MarketETH},
		})
		if bookReply.Book == nil || len(bookReply.Book.Bids) != 1 ||
			bookReply.Book.Bids[0].Size != 10 {
			t.Fatalf("unexpected get book reply %d: %+v", i, bookReply)
		}
		if bookReply.CommandSequence != 0 || bookReply.WALSequence != 0 ||
			bookReply.EventSequenceStart != 0 || bookReply.EventSequenceEnd != 0 {
			t.Fatalf("get book consumed domain sequences: %+v", bookReply)
		}
	}
	rawAfterQueries, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL after queries: %v", err)
	}
	if string(rawAfterQueries) != string(rawBeforeQueries) {
		t.Fatal("GET /book modified WAL file")
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(stateBeforeQueries, after) {
		t.Fatal("GET /book mutated domain state")
	}
	closeTestEngine(t, eng)
}

func TestFailStopOnWALAppendError(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	first := testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
	if first.OrderID != 1 || first.WALSequence != 1 {
		t.Fatalf("unexpected first reply: %+v", first)
	}
	before := testSnapshot(t, eng)
	base := eng.wal
	eng.wal = &faultWAL{
		walHandle: base,
		appendFn: func(domain.EventBatch) error {
			return fmt.Errorf("%w: injected append failure", wal.ErrWriteFailed)
		},
	}

	_, err := eng.Submit(context.Background(), testLimitCmd(true, "10001", "1"))
	if err == nil {
		t.Fatal("write succeeded despite WAL append failure")
	}
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) ||
		!errors.Is(err, wal.ErrWriteFailed) {
		t.Fatalf("append failure error = %v, want fail-stop/internal/write failure", err)
	}
	if errors.Is(err, ErrInvalidCommand) || errors.Is(err, ErrInsufficientLiquidity) ||
		errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("internal fail-stop error was classified as business rejection: %v", err)
	}
	if eng.Failure() == nil {
		t.Fatal("engine not marked failed after WAL append failure")
	}
	if base.LastWALSequence() != 1 {
		t.Fatalf("underlying WAL sequence = %d want 1", base.LastWALSequence())
	}
	if records := readRawWALRecords(t, path); len(records) != 1 {
		t.Fatalf("WAL records after append failure = %d want 1", len(records))
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("WAL append failure mutated published state")
	}

	// All subsequent write commands must be rejected without allocating IDs/seqs.
	for i, cmd := range []Command{
		testLimitCmd(true, "10002", "1"),
		testCancelCmd(1),
	} {
		if _, err := eng.Submit(context.Background(), cmd); !errors.Is(err, ErrEngineFailed) {
			t.Fatalf("write %d after fail-stop error = %v, want %v", i, err, ErrEngineFailed)
		}
	}
	if records := readRawWALRecords(t, path); len(records) != 1 {
		t.Fatalf("fail-stop writes appended WAL records: %d", len(records))
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("write after fail-stop mutated state")
	}
	// Safe query remains allowed and observes the last published state.
	book := testBook(t, eng)
	if len(book.Bids) != 1 || book.Bids[0].ID != 1 || book.Bids[0].Price != 10000 ||
		book.TotalBidVolume != 1 {
		t.Fatalf("safe query after fail-stop returned unexpected book: %+v", book)
	}
	closeTestEngine(t, eng)

	// Restart recovers the durable WAL; the failed append did not consume ID/seq.
	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	state := testSnapshot(t, eng)
	if len(state.Orders) != 1 || state.NextOrderID != 2 || state.LastAppliedWALSequence != 1 {
		t.Fatalf("unexpected recovered state after append failure: %+v", state)
	}
	next := testSubmit(t, eng, testLimitCmd(true, "10002", "1"))
	if next.OrderID != 2 || next.CommandSequence != 2 || next.WALSequence != 2 ||
		next.EventSequenceStart != 3 || next.EventSequenceEnd != 4 {
		t.Fatalf("post-restart command did not reuse unallocated IDs/sequences: %+v", next)
	}
}

func TestFailStopOnWALFsyncError(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	base := eng.wal
	eng.wal = &faultWAL{
		walHandle: base,
		appendFn: func(domain.EventBatch) error {
			return fmt.Errorf("%w: injected fsync failure", wal.ErrSyncFailed)
		},
	}

	_, err := eng.Submit(context.Background(), testLimitCmd(true, "10000", "1"))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) ||
		!errors.Is(err, wal.ErrSyncFailed) {
		t.Fatalf("fsync failure error = %v, want fail-stop/internal/sync failure", err)
	}
	if eng.Failure() == nil {
		t.Fatal("engine not marked failed after fsync failure")
	}
	state := testSnapshot(t, eng)
	if len(state.Orders) != 0 || state.LastAppliedWALSequence != 0 || state.NextOrderID != 1 {
		t.Fatalf("fsync failure mutated state: %+v", state)
	}
	if records := readRawWALRecords(t, path); len(records) != 0 {
		t.Fatalf("fsync failure left WAL records: %d", len(records))
	}
	if _, err := eng.Submit(context.Background(), testLimitCmd(true, "10001", "1")); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("write after fsync fail-stop = %v, want %v", err, ErrEngineFailed)
	}
	if book := testBook(t, eng); len(book.Bids) != 0 || book.TotalBidVolume != 0 {
		t.Fatalf("safe query after fsync fail-stop returned dirty book: %+v", book)
	}
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	next := testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
	if next.OrderID != 1 || next.CommandSequence != 1 || next.WALSequence != 1 ||
		next.EventSequenceStart != 1 || next.EventSequenceEnd != 2 {
		t.Fatalf("post-restart command after fsync failure = %+v", next)
	}
}

func TestFailStopOnApplyBatchFailureAfterWAL(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	first := testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
	if first.OrderID != 1 {
		t.Fatalf("unexpected first reply: %+v", first)
	}
	before := testSnapshot(t, eng)

	var sawWALRecord bool
	eng.applyFn = func(state *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
		sawWALRecord = eng.wal.LastWALSequence() == batch.WALSequence
		return nil, errors.New("injected apply failure")
	}
	_, err := eng.Submit(context.Background(), testLimitCmd(true, "10001", "1"))
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("apply failure error = %v, want fail-stop/internal error", err)
	}
	if !sawWALRecord {
		t.Fatal("ApplyBatch was not invoked after WAL record became durable")
	}
	if eng.Failure() == nil {
		t.Fatal("engine not marked failed after ApplyBatch failure")
	}
	if records := readRawWALRecords(t, path); len(records) != 2 {
		t.Fatalf("WAL records after apply failure = %d want 2", len(records))
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("ApplyBatch failure published state after WAL success")
	}

	for i, cmd := range []Command{
		testLimitCmd(true, "10002", "1"),
		testCancelCmd(1),
	} {
		if _, err := eng.Submit(context.Background(), cmd); !errors.Is(err, ErrEngineFailed) {
			t.Fatalf("write %d after fail-stop error = %v, want %v", i, err, ErrEngineFailed)
		}
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("write after apply fail-stop mutated state")
	}
	book := testBook(t, eng)
	if len(book.Bids) != 1 || book.Bids[0].ID != 1 || book.TotalBidVolume != 1 {
		t.Fatalf("safe query after apply fail-stop = %+v", book)
	}
	closeTestEngine(t, eng)

	// The durable second record is replayed on restart; replay uses real ApplyBatch.
	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	state := testSnapshot(t, eng)
	if len(state.Orders) != 2 || state.NextOrderID != 3 ||
		state.LastAppliedWALSequence != 2 || state.LastAppliedEventSeq != 4 {
		t.Fatalf("unexpected state after replaying WAL record whose first apply failed: %+v", state)
	}
	recoveredBook := testBook(t, eng)
	if len(recoveredBook.Bids) != 2 || recoveredBook.TotalBidVolume != 2 {
		t.Fatalf("unexpected recovered book: %+v", recoveredBook)
	}
}

func TestInternalPanicFailStopsAndIsNotBusinessError(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testLimitCmd(true, "10000", "1")); reply.OrderID != 1 {
		t.Fatalf("unexpected first reply: %+v", reply)
	}
	before := testSnapshot(t, eng)

	eng.applyFn = func(*domain.StateStore, domain.EventBatch) (*domain.StateStore, error) {
		panic("injected panic")
	}
	_, err := eng.Submit(context.Background(), testLimitCmd(true, "10001", "1"))
	if err == nil {
		t.Fatal("command succeeded despite internal panic")
	}
	if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
		t.Fatalf("panic error = %v, want fail-stop internal error", err)
	}
	if errors.Is(err, ErrInvalidCommand) || errors.Is(err, ErrInsufficientLiquidity) ||
		errors.Is(err, ErrOrderNotFound) || errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("internal panic was wrapped as business error: %v", err)
	}
	if eng.Failure() == nil {
		t.Fatal("engine not marked failed after internal panic")
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("internal panic published partial state")
	}
	if records := readRawWALRecords(t, path); len(records) != 2 {
		t.Fatalf("WAL records after panic = %d want 2", len(records))
	}
	if _, err := eng.Submit(context.Background(), testLimitCmd(true, "10002", "1")); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("write after panic fail-stop = %v, want %v", err, ErrEngineFailed)
	}
	book := testBook(t, eng)
	if len(book.Bids) != 1 || book.Bids[0].ID != 1 || book.TotalBidVolume != 1 {
		t.Fatalf("safe query after panic fail-stop = %+v", book)
	}
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	state := testSnapshot(t, eng)
	if len(state.Orders) != 2 || state.LastAppliedWALSequence != 2 {
		t.Fatalf("restart did not replay valid batch after panic: %+v", state)
	}
}

func TestConcurrentCommandsDuringFailStopDoNotModifyState(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testLimitCmd(true, "10000", "1")); reply.OrderID != 1 {
		t.Fatalf("unexpected first reply: %+v", reply)
	}
	before := testSnapshot(t, eng)

	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	eng.applyFn = func(*domain.StateStore, domain.EventBatch) (*domain.StateStore, error) {
		close(applyStarted)
		<-releaseApply
		return nil, errors.New("injected apply failure while commands queued")
	}
	failingErrCh := make(chan error, 1)
	go func() {
		_, err := eng.Submit(context.Background(), testLimitCmd(true, "10001", "1"))
		failingErrCh <- err
	}()
	select {
	case <-applyStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for failing command to reach ApplyBatch")
	}

	const queuedWrites = 8
	var wg sync.WaitGroup
	queuedErrCh := make(chan error, queuedWrites)
	for i := 0; i < queuedWrites; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			var cmd Command
			if i%2 == 0 {
				cmd = testLimitCmd(true, "10002", "1")
			} else {
				cmd = testCancelCmd(1)
			}
			_, err := eng.Submit(context.Background(), cmd)
			queuedErrCh <- err
		}()
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(eng.cmds) < queuedWrites && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if queued := len(eng.cmds); queued < queuedWrites {
		t.Fatalf("only %d/%d concurrent commands queued before fail-stop", queued, queuedWrites)
	}
	close(releaseApply)

	failingErr := <-failingErrCh
	if !errors.Is(failingErr, ErrEngineFailed) || !errors.Is(failingErr, ErrInternalState) {
		t.Fatalf("failing command error = %v, want fail-stop/internal error", failingErr)
	}
	wg.Wait()
	close(queuedErrCh)
	for err := range queuedErrCh {
		if !errors.Is(err, ErrEngineFailed) {
			t.Fatalf("queued command after fail-stop error = %v, want %v", err, ErrEngineFailed)
		}
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("concurrent commands modified state after fail-stop")
	}
	// Record 1 succeeded; record 2 became durable before the injected ApplyBatch
	// failure; the 8 queued writes after fail-stop must not add WAL records.
	if records := readRawWALRecords(t, path); len(records) != 2 {
		t.Fatalf("WAL records after concurrent fail-stop = %d want 2", len(records))
	}
	book := testBook(t, eng)
	if len(book.Bids) != 1 || book.Bids[0].ID != 1 || book.TotalBidVolume != 1 {
		t.Fatalf("unexpected safe query after concurrent fail-stop: %+v", book)
	}
	closeTestEngine(t, eng)
}

func TestBusinessRejectionsDoNotFailStopOrWriteWAL(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	before := testSnapshot(t, eng)

	rejectedCommands := []struct {
		name string
		cmd  Command
		want error
	}{
		{
			name: "invalid_order_type",
			cmd: Command{Type: CmdPlaceOrder, Place: &PlaceOrderArgs{
				Type: OrderType("STOP"), Bid: true, Market: MarketETH,
				UseFixedPoint: true, PriceTicks: mustPrice("10000"), QtyUnits: mustQty("1"),
			}},
			want: ErrInvalidOrderType,
		},
		{
			name: "unknown_market_place",
			cmd: Command{Type: CmdPlaceOrder, Place: &PlaceOrderArgs{
				Type: LimitOrder, Bid: true, Market: Market("UNKNOWN"),
				UseFixedPoint: true, PriceTicks: mustPrice("10000"), QtyUnits: mustQty("1"),
			}},
			want: ErrMarketNotFound,
		},
		{
			name: "zero_price",
			cmd: Command{Type: CmdPlaceOrder, Place: &PlaceOrderArgs{
				Type: LimitOrder, Bid: true, Market: MarketETH,
				UseFixedPoint: true, PriceTicks: 0, QtyUnits: mustQty("1"),
			}},
			want: ErrInvalidCommand,
		},
		{
			name: "zero_qty",
			cmd: Command{Type: CmdPlaceOrder, Place: &PlaceOrderArgs{
				Type: LimitOrder, Bid: true, Market: MarketETH,
				UseFixedPoint: true, PriceTicks: mustPrice("10000"), QtyUnits: 0,
			}},
			want: ErrInvalidCommand,
		},
		{
			name: "cancel_order_not_found",
			cmd:  testCancelCmd(999),
			want: ErrOrderNotFound,
		},
		{
			name: "unknown_market_cancel",
			cmd: Command{Type: CmdCancelOrder, Cancel: &CancelOrderArgs{
				Market: Market("UNKNOWN"), OrderID: 1,
			}},
			want: ErrMarketNotFound,
		},
		{
			name: "unknown_market_getbook",
			cmd: Command{Type: CmdGetBook, GetBook: &GetBookArgs{
				Market: Market("UNKNOWN"),
			}},
			want: ErrMarketNotFound,
		},
	}
	for _, tc := range rejectedCommands {
		_, err := eng.Submit(context.Background(), tc.cmd)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s error = %v, want %v", tc.name, err, tc.want)
		}
		if errors.Is(err, ErrEngineFailed) || errors.Is(err, ErrInternalState) {
			t.Fatalf("%s triggered fail-stop: %v", tc.name, err)
		}
		if eng.Failure() != nil {
			t.Fatalf("%s marked engine failed: %v", tc.name, eng.Failure())
		}
		if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
			t.Fatalf("%s mutated state", tc.name)
		}
	}
	if records := readRawWALRecords(t, path); len(records) != 0 {
		t.Fatalf("business rejections wrote %d WAL records", len(records))
	}

	keyed := testWithIdem(testLimitCmd(true, "10000", "1"), "key-1", "client-1")
	if reply := testSubmit(t, eng, keyed); reply.OrderID != 1 {
		t.Fatalf("unexpected keyed reply: %+v", reply)
	}
	afterKeyed := testSnapshot(t, eng)
	conflict := testWithIdem(testLimitCmd(true, "10001", "1"), "key-1", "client-1")
	if _, err := eng.Submit(context.Background(), conflict); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("idempotency conflict error = %v", err)
	}
	if errors.Is(eng.Failure(), ErrEngineFailed) || eng.Failure() != nil {
		t.Fatalf("idempotency conflict triggered fail-stop: %v", eng.Failure())
	}
	if after := testSnapshot(t, eng); !reflect.DeepEqual(afterKeyed, after) {
		t.Fatal("idempotency conflict mutated state")
	}
	if records := readRawWALRecords(t, path); len(records) != 1 {
		t.Fatalf("idempotency conflict wrote WAL: %d records", len(records))
	}
	next := testSubmit(t, eng, testLimitCmd(true, "10002", "1"))
	if next.OrderID != 2 || next.WALSequence != 2 || next.CommandSequence != 2 {
		t.Fatalf("engine stopped after business rejection: %+v", next)
	}
	closeTestEngine(t, eng)

	seqs := walRecordSeqs(t, path)
	if !reflect.DeepEqual(seqs, []uint64{1, 2}) {
		t.Fatalf("on-disk WAL sequences = %v want [1 2]", seqs)
	}
}

func TestStage236B1WALAppendFailureBeforeWrite(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)

	// Build a non-trivial initial state with orders, a trade, and idempotency.
	if reply := testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "b1-limit", "client-b1")); reply.OrderID != 1 {
		t.Fatalf("unexpected initial limit reply: %+v", reply)
	}
	if reply := testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "b1-market", "client-b1")); reply.OrderID != 2 {
		t.Fatalf("unexpected initial market reply: %+v", reply)
	}
	before := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, before)
	rawBefore, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL before failure: %v", err)
	}
	seqsBefore := walRecordSeqs(t, path)
	if !reflect.DeepEqual(seqsBefore, []uint64{1, 2}) {
		t.Fatalf("initial WAL sequences = %v want [1 2]", seqsBefore)
	}

	base := eng.wal
	var observedCandidateSeq uint64
	eng.wal = &faultWAL{
		walHandle: base,
		appendFn: func(batch domain.EventBatch) error {
			observedCandidateSeq = batch.WALSequence
			return fmt.Errorf("%w: injected failure before writing WAL bytes", wal.ErrWriteFailed)
		},
	}
	failKey := "b1-fail-key"
	failClient := "client-b1-fail"
	failingCmd := testWithIdem(testLimitCmd(true, "9000", "5"), failKey, failClient)
	if _, err := eng.Submit(context.Background(), failingCmd); !errors.Is(err, ErrEngineFailed) ||
		!errors.Is(err, ErrInternalState) || !errors.Is(err, wal.ErrWriteFailed) {
		t.Fatalf("B1 append failure error = %v, want fail-stop/internal/write failure", err)
	}
	if observedCandidateSeq != before.LastAppliedWALSequence+1 {
		t.Fatalf("candidate WALSequence = %d want %d", observedCandidateSeq, before.LastAppliedWALSequence+1)
	}
	if eng.Failure() == nil {
		t.Fatal("B1 failure did not mark engine failed")
	}
	if _, ok := eng.StateSnapshot().LookupIdempotency(failClient, domain.ScopePlaceLimit, failKey); ok {
		t.Fatal("B1 failed command polluted published idempotency index")
	}
	current := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, current)
	assertStateEqual(t, before, current)
	assertNoRematch(t, before, current)
	if rawAfter, err := os.ReadFile(path); err != nil {
		t.Fatalf("read WAL after failure: %v", err)
	} else if !bytes.Equal(rawAfter, rawBefore) {
		t.Fatal("B1 WAL file changed despite pre-write failure")
	}
	if seqs := walRecordSeqs(t, path); !reflect.DeepEqual(seqs, seqsBefore) {
		t.Fatalf("B1 WAL sequences after failure = %v want %v", seqs, seqsBefore)
	}

	// Subsequent writes must be rejected; safe GET /book still sees old state.
	if _, err := eng.Submit(context.Background(), testLimitCmd(true, "8000", "1")); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("B1 write after fail-stop error = %v want %v", err, ErrEngineFailed)
	}
	book := testBook(t, eng)
	if len(book.Asks) != 1 || book.Asks[0].ID != 1 || book.Asks[0].Size != 6 ||
		book.TotalAskVolume != 6 || len(book.Bids) != 0 {
		t.Fatalf("B1 safe query after fail-stop returned unexpected book: %+v", book)
	}
	if after := snapshotStateForAssertion(t, eng); checkStateEqual(before, after) != nil {
		t.Fatalf("B1 write after fail-stop mutated state: %v", checkStateEqual(before, after))
	}
	closeTestEngine(t, eng)

	// Reopen real Engine from WAL; the failed command must have no effect.
	eng = openTestEngine(t, path)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, before, restored)
	assertNoRematch(t, before, restored)
	if _, ok := restored.LookupIdempotency(failClient, domain.ScopePlaceLimit, failKey); ok {
		t.Fatal("B1 failed command appeared in idempotency index after restart")
	}
	if rawRestored, err := os.ReadFile(path); err != nil {
		t.Fatalf("read WAL after reopen: %v", err)
	} else if !bytes.Equal(rawRestored, rawBefore) {
		t.Fatal("B1 WAL changed during restart recovery")
	}
	next := testSubmit(t, eng, testLimitCmd(true, "8000", "1"))
	if next.OrderID != before.NextOrderID ||
		next.CommandSequence != before.LastAppliedCommandSequence+1 ||
		next.WALSequence != before.LastAppliedWALSequence+1 ||
		next.EventSequenceStart != before.LastAppliedEventSeq+1 {
		t.Fatalf("B1 failed command polluted IDs/sequences across restart: %+v", next)
	}
	closeTestEngine(t, eng)
}

func TestStage236B3WALFsyncFailureWithCompleteRecordOnDisk(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "b3-limit", "client-b3")); reply.OrderID != 1 {
		t.Fatalf("unexpected initial limit reply: %+v", reply)
	}
	before := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, before)
	rawBefore, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL before fsync failure: %v", err)
	}

	base := eng.wal
	var capturedBatch domain.EventBatch
	var injectedRecord []byte
	eng.wal = &faultWAL{
		walHandle: base,
		appendFn: func(batch domain.EventBatch) error {
			capturedBatch = batch
			record, encodeErr := encodeWALRecordForBatchForTest(batch)
			if encodeErr != nil {
				return fmt.Errorf("test encode complete WAL record: %w", encodeErr)
			}
			f, openErr := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
			if openErr != nil {
				return openErr
			}
			written := 0
			for written < len(record) {
				n, writeErr := f.Write(record[written:])
				if n > 0 {
					written += n
				}
				if writeErr != nil {
					_ = f.Close()
					return writeErr
				}
				if n == 0 {
					_ = f.Close()
					return errors.New("short write while injecting complete WAL record")
				}
			}
			if closeErr := f.Close(); closeErr != nil {
				return closeErr
			}
			injectedRecord = record
			return fmt.Errorf("%w: injected fsync failure after complete record bytes written", wal.ErrSyncFailed)
		},
	}
	triggerCmd := testWithIdem(testMarketCmd(true, "4"), "b3-market", "client-b3-m")
	if _, err := eng.Submit(context.Background(), triggerCmd); !errors.Is(err, ErrEngineFailed) ||
		!errors.Is(err, ErrInternalState) || !errors.Is(err, wal.ErrSyncFailed) {
		t.Fatalf("B3 fsync failure error = %v, want fail-stop/internal/sync failure", err)
	}
	if eng.Failure() == nil {
		t.Fatal("B3 fsync failure did not mark engine failed")
	}
	// Published state must not contain the unconfirmed command.
	published := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, published)
	assertStateEqual(t, before, published)
	assertNoRematch(t, before, published)
	if _, ok := published.LookupIdempotency("client-b3-m", domain.ScopePlaceMarket, "b3-market"); ok {
		t.Fatal("B3 unconfirmed command leaked into published idempotency index")
	}
	if _, err := eng.Submit(context.Background(), testCancelCmd(1)); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("B3 write after fail-stop = %v want %v", err, ErrEngineFailed)
	}
	book := testBook(t, eng)
	if len(book.Asks) != 1 || book.Asks[0].ID != 1 || book.Asks[0].Size != 10 || book.TotalAskVolume != 10 {
		t.Fatalf("B3 safe query after fail-stop returned unexpected book: %+v", book)
	}

	// Actual WAL bytes contain the complete second record even though Append
	// reported fsync failure. Verify disk fact instead of assuming no data.
	rawAfterFailure, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL after fsync failure: %v", err)
	}
	if !bytes.Equal(rawAfterFailure, append(append([]byte(nil), rawBefore...), injectedRecord...)) {
		t.Fatalf("WAL file does not contain the complete injected record: before=%d after=%d record=%d",
			len(rawBefore), len(rawAfterFailure), len(injectedRecord))
	}
	if seqs := walRecordSeqs(t, path); !reflect.DeepEqual(seqs, []uint64{1, 2}) {
		t.Fatalf("B3 WAL sequences = %v want [1 2]", seqs)
	}
	closeTestEngine(t, eng)

	// Restart result is determined by actual WAL bytes: complete record is
	// scanned and replayed, so recovered state includes the command once.
	eng = openTestEngine(t, path)
	restored := snapshotStateForAssertion(t, eng)
	expected := before.Clone()
	expected, err = expected.ApplyBatch(capturedBatch)
	if err != nil {
		t.Fatalf("B3 build expected state from captured batch: %v", err)
	}
	assertStateGraph(t, restored)
	assertStateEqual(t, expected, restored)
	assertNoRematch(t, expected, restored)
	if len(restored.Orders) != 2 || len(restored.Trades) != 1 {
		t.Fatalf("B3 recovered counts orders=%d trades=%d want 2/1",
			len(restored.Orders), len(restored.Trades))
	}
	if restored.Orders[1].Status != domain.StatusPartiallyFilled ||
		restored.Orders[1].RemainingSize != testQty(t, "6") ||
		restored.Orders[1].FilledSize != testQty(t, "4") ||
		restored.Orders[2] == nil || restored.Orders[2].Status != domain.StatusFilled ||
		restored.Trades[1] == nil || restored.Trades[1].Size != testQty(t, "4") {
		t.Fatalf("B3 recovered market trade state mismatch: orders=%v trades=%v", restored.Orders, restored.Trades)
	}
	if res, ok := restored.LookupIdempotency("client-b3-m", domain.ScopePlaceMarket, "b3-market"); !ok ||
		res.OrderID != 2 || len(res.MatchesSummary) != 1 {
		t.Fatalf("B3 recovered idempotency mismatch: %+v ok=%v", res, ok)
	}
	if rawRestored, err := os.ReadFile(path); err != nil {
		t.Fatalf("read WAL after reopen: %v", err)
	} else if !bytes.Equal(rawRestored, rawAfterFailure) {
		t.Fatal("B3 WAL bytes changed when complete record was replayed")
	}
	closeTestEngine(t, eng)
}

func TestStage236B7PersistentWALCloseDrainsQueuedCommands(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	const commandCount = 8

	entered := make(chan struct{})
	release := make(chan struct{})
	var blockOnce sync.Once
	eng.applyFn = func(state *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
		blockOnce.Do(func() {
			close(entered)
			<-release
		})
		return state.ApplyBatch(batch)
	}

	replies := make([]chan Reply, commandCount)
	makeCmd := func(i int, ch chan Reply) Command {
		return Command{
			Type: CmdPlaceOrder,
			Place: &PlaceOrderArgs{
				Type:          LimitOrder,
				Bid:           true,
				Market:        MarketETH,
				UseFixedPoint: true,
				PriceTicks:    testPrice(t, "10000"),
				QtyUnits:      testQty(t, "1"),
				ClientOrderID: fmt.Sprintf("drain-order-%d", i),
			},
			IdempotencyKey: fmt.Sprintf("drain-key-%d", i),
			ClientID:       "drain-client",
			Reply:          ch,
		}
	}
	replies[0] = make(chan Reply, 1)
	if err := eng.Enqueue(makeCmd(0, replies[0])); err != nil {
		t.Fatalf("enqueue first command: %v", err)
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for first command to reach apply hook")
	}

	var wg sync.WaitGroup
	enqueueErrCh := make(chan error, commandCount-1)
	for i := 1; i < commandCount; i++ {
		i := i
		replies[i] = make(chan Reply, 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := eng.Enqueue(makeCmd(i, replies[i])); err != nil {
				enqueueErrCh <- fmt.Errorf("enqueue command %d: %w", i, err)
			}
		}()
	}
	wg.Wait()
	close(enqueueErrCh)
	for err := range enqueueErrCh {
		close(release)
		t.Fatal(err)
	}
	if queued := len(eng.cmds); queued != commandCount-1 {
		close(release)
		t.Fatalf("queued commands before Close = %d want %d", queued, commandCount-1)
	}

	// Simulate a client whose Wait context is cancelled while the command is
	// still enqueued. Wait returns context.Canceled, but the command must still
	// be drained, committed, and recoverable after Close/restart.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if res, waitErr := eng.Wait(canceledCtx, replies[0]); !errors.Is(waitErr, context.Canceled) || res.Err != nil {
		close(release)
		t.Fatalf("canceled Wait result reply=%+v err=%v, want context.Canceled", res, waitErr)
	}

	closeErrCh := make(chan error, 1)
	go func() {
		closeErrCh <- eng.CloseWithError()
	}()
	select {
	case <-eng.stop:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("CloseWithError did not signal stop")
	}
	close(release)
	select {
	case err := <-closeErrCh:
		if err != nil {
			t.Fatalf("CloseWithError: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for CloseWithError")
	}
	if eng.Failure() != nil {
		t.Fatalf("B7 close drain unexpectedly failed engine: %v", eng.Failure())
	}

	// Every enqueued command, including the client-canceled waiter, must have a
	// deterministic successful reply after Close drains the queue.
	for i, ch := range replies {
		select {
		case reply := <-ch:
			if reply.Err != nil {
				t.Fatalf("drained command %d reply error: %v", i, reply.Err)
			}
			if reply.IdempotentReplay || reply.CommandSequence == 0 ||
				reply.WALSequence == 0 || reply.OrderID == 0 {
				t.Fatalf("drained command %d unexpected reply: %+v", i, reply)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("drained command %d missing reply after Close", i)
		}
	}

	reference, batches := replayWALReferenceForTest(t, path)
	if len(batches) != commandCount {
		t.Fatalf("B7 WAL batches after Close = %d want %d", len(batches), commandCount)
	}
	for i, batch := range batches {
		if batch.WALSequence != uint64(i+1) || batch.CommandSequence != uint64(i+1) {
			t.Fatalf("B7 WAL batch %d sequences wal=%d command=%d want %d",
				i, batch.WALSequence, batch.CommandSequence, i+1)
		}
	}

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, reference, restored)
	assertNoRematch(t, reference, restored)
	if len(restored.Orders) != commandCount ||
		restored.LastAppliedWALSequence != commandCount ||
		restored.LastAppliedCommandSequence != commandCount ||
		restored.NextOrderID != commandCount+1 ||
		restored.LastPlacementSeq != commandCount ||
		restored.LastAppliedEventSeq != 2*commandCount {
		t.Fatalf("B7 restored cursors/counts mismatch: %+v", restored)
	}
	for i := 0; i < commandCount; i++ {
		key := fmt.Sprintf("drain-key-%d", i)
		res, ok := restored.LookupIdempotency("drain-client", domain.ScopePlaceLimit, key)
		if !ok || res.ExecutionStatus != domain.IdempotencySucceeded || res.OrderID == 0 {
			t.Fatalf("B7 restored idempotency %s missing/invalid: %+v ok=%v", key, res, ok)
		}
		order := restored.Orders[res.OrderID]
		if order == nil || order.ClientOrderID != fmt.Sprintf("drain-order-%d", i) {
			t.Fatalf("B7 restored idempotency %s maps to wrong order %+v", key, order)
		}
	}
}

func TestConcurrentCommandsPersistAndRecover(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	const initial = 20
	for i := 0; i < initial; i++ {
		reply := testSubmit(t, eng, testLimitCmd(true, "9000", "1"))
		if reply.OrderID != uint64(i+1) {
			t.Fatalf("initial order %d replied id %d", i, reply.OrderID)
		}
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 40)
	for i := 0; i < 10; i++ {
		orderID := uint64(i + 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := eng.Submit(context.Background(), testCancelCmd(orderID)); err != nil {
				errCh <- fmt.Errorf("cancel %d: %w", orderID, err)
			}
		}()
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := eng.Submit(context.Background(), testLimitCmd(true, "8000", "1")); err != nil {
				errCh <- fmt.Errorf("place: %w", err)
			}
		}()
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := eng.Submit(context.Background(), Command{
				Type:    CmdGetBook,
				GetBook: &GetBookArgs{Market: MarketETH},
			}); err != nil {
				errCh <- fmt.Errorf("get book: %w", err)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	before := testSnapshot(t, eng)
	if len(before.Orders) != initial+10 {
		t.Fatalf("orders after concurrent commands = %d want %d", len(before.Orders), initial+10)
	}
	for id := uint64(1); id <= 10; id++ {
		if before.Orders[id] == nil || before.Orders[id].Status != domain.StatusCanceled {
			t.Fatalf("order %d not canceled: %+v", id, before.Orders[id])
		}
	}
	for id := uint64(11); id <= 30; id++ {
		if before.Orders[id] == nil || before.Orders[id].Status != domain.StatusOpen {
			t.Fatalf("order %d not open: %+v", id, before.Orders[id])
		}
	}
	if before.LastAppliedWALSequence != 40 || before.LastAppliedCommandSequence != 40 ||
		before.NextOrderID != 31 || before.LastPlacementSeq != 30 {
		t.Fatalf("unexpected cursors after concurrency: %+v", before)
	}
	book := testBook(t, eng)
	if len(book.Bids) != 20 || book.TotalBidVolume != 20 ||
		len(book.Asks) != 0 || book.TotalAskVolume != 0 {
		t.Fatalf("unexpected book after concurrency: %+v", book)
	}
	levelCounts := map[float64]int{}
	for _, bid := range book.Bids {
		levelCounts[bid.Price]++
	}
	if levelCounts[9000] != 10 || levelCounts[8000] != 10 {
		t.Fatalf("unexpected bid price distribution: %v", levelCounts)
	}
	closeTestEngine(t, eng)

	seqs := walRecordSeqs(t, path)
	if len(seqs) != 40 {
		t.Fatalf("WAL record count = %d want 40", len(seqs))
	}
	for i, seq := range seqs {
		if seq != uint64(i+1) {
			t.Fatalf("WAL sequence at %d = %d want %d", i, seq, i+1)
		}
	}

	eng = openTestEngine(t, path)
	after := testSnapshot(t, eng)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("state after restart differs from pre-close concurrent state")
	}
	next := testSubmit(t, eng, testLimitCmd(true, "7000", "1"))
	if next.OrderID != 31 || next.CommandSequence != 41 || next.WALSequence != 41 ||
		next.EventSequenceStart != 71 || next.EventSequenceEnd != 72 {
		t.Fatalf("unexpected post-restart command metadata: %+v", next)
	}
	closeTestEngine(t, eng)
}
