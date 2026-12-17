package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

func testWALPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "wal.log")
}

func testSpec() domain.MarketSpec {
	return DefaultMarketSpec()
}

func testPrice(t *testing.T, text string) domain.PriceTicks {
	t.Helper()
	p, err := domain.ParsePriceTicks(text, testSpec())
	if err != nil {
		t.Fatalf("parse price %q: %v", text, err)
	}
	return p
}

func testQty(t *testing.T, text string) domain.QtyUnits {
	t.Helper()
	q, err := domain.ParseQtyUnits(text, testSpec())
	if err != nil {
		t.Fatalf("parse qty %q: %v", text, err)
	}
	return q
}

func testLimitCmd(bid bool, price, size string) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type:          LimitOrder,
			Bid:           bid,
			Market:        MarketETH,
			UseFixedPoint: true,
			PriceTicks:    mustPrice(price),
			QtyUnits:      mustQty(size),
		},
	}
}

func testMarketCmd(bid bool, size string) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type:          MarketOrder,
			Bid:           bid,
			Market:        MarketETH,
			UseFixedPoint: true,
			QtyUnits:      mustQty(size),
		},
	}
}

func testCancelCmd(orderID uint64) Command {
	return Command{
		Type:   CmdCancelOrder,
		Cancel: &CancelOrderArgs{Market: MarketETH, OrderID: int64(orderID)},
	}
}

func testWithIdem(cmd Command, key, clientID string) Command {
	cmd.IdempotencyKey = key
	cmd.ClientID = clientID
	return cmd
}

func mustPrice(text string) domain.PriceTicks {
	p, err := domain.ParsePriceTicks(text, testSpec())
	if err != nil {
		panic(err)
	}
	return p
}

func mustQty(text string) domain.QtyUnits {
	q, err := domain.ParseQtyUnits(text, testSpec())
	if err != nil {
		panic(err)
	}
	return q
}

func openTestEngine(t *testing.T, path string) *Engine {
	t.Helper()
	eng, err := OpenEngine(path)
	if err != nil {
		t.Fatalf("OpenEngine(%s): %v", path, err)
	}
	return eng
}

func closeTestEngine(t *testing.T, eng *Engine) {
	t.Helper()
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
}

func testSubmit(t *testing.T, eng *Engine, cmd Command) Reply {
	t.Helper()
	reply, err := eng.Submit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}
	return reply
}

func testSnapshot(t *testing.T, eng *Engine) *domain.StateStore {
	t.Helper()
	state := eng.StateSnapshot()
	if state == nil {
		t.Fatal("nil state snapshot")
	}
	if err := state.ValidateInvariants(); err != nil {
		t.Fatalf("state invariant violation: %v", err)
	}
	return state
}

func testBook(t *testing.T, eng *Engine) BookSnapshot {
	t.Helper()
	reply := testSubmit(t, eng, Command{
		Type:    CmdGetBook,
		GetBook: &GetBookArgs{Market: MarketETH},
	})
	if reply.Book == nil {
		t.Fatal("nil book snapshot")
	}
	return *reply.Book
}

// replayWALReferenceForTest builds a StateStore only by reading persisted WAL
// batches and applying each batch through domain.StateStore.ApplyBatch. It does
// not use Engine recovery code or matching.
func replayWALReferenceForTest(t *testing.T, walPath string) (*domain.StateStore, []domain.EventBatch) {
	t.Helper()
	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("reference open WAL %s: %v", walPath, err)
	}
	batches, err := w.ReadAll()
	if err != nil {
		_ = w.Close()
		t.Fatalf("reference read WAL %s: %v", walPath, err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("reference close WAL %s: %v", walPath, err)
	}
	_, domainSpecs := buildMarketMaps(defaultMarketSpecs())
	state := domain.NewStateStore(domainSpecs)
	for i, batch := range batches {
		next, err := state.ApplyBatch(batch)
		if err != nil {
			t.Fatalf("reference apply WAL batch %d (walSeq=%d): %v", i, batch.WALSequence, err)
		}
		state = next
	}
	return state, batches
}

func readRawWALRecords(t *testing.T, path string) [][]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL file: %v", err)
	}
	var records [][]byte
	var offset int
	for offset < len(data) {
		if offset+wal.HeaderSize > len(data) {
			t.Fatalf("truncated header at offset %d", offset)
		}
		header := data[offset : offset+wal.HeaderSize]
		if string(header[0:4]) != wal.Magic {
			t.Fatalf("bad magic at offset %d: %q", offset, header[0:4])
		}
		payloadLen := int(binary.BigEndian.Uint32(header[24:28]))
		end := offset + wal.HeaderSize + payloadLen
		if end > len(data) {
			t.Fatalf("truncated payload at offset %d", offset)
		}
		record := append([]byte(nil), data[offset:end]...)
		records = append(records, record)
		offset = end
	}
	return records
}

func walRecordSeqs(t *testing.T, path string) []uint64 {
	t.Helper()
	records := readRawWALRecords(t, path)
	seqs := make([]uint64, 0, len(records))
	for _, record := range records {
		seqs = append(seqs, binary.BigEndian.Uint64(record[8:16]))
	}
	return seqs
}

func mutateRawRecord(t *testing.T, path string, index int,
	mutate func(header, payload []byte) ([]byte, []byte)) {
	t.Helper()
	records := readRawWALRecords(t, path)
	if index < 0 || index >= len(records) {
		t.Fatalf("record index %d out of range", index)
	}
	header := append([]byte(nil), records[index][:wal.HeaderSize]...)
	payload := append([]byte(nil), records[index][wal.HeaderSize:]...)
	header, payload = mutate(header, payload)
	binary.BigEndian.PutUint32(header[24:28], uint32(len(payload)))
	h := crc32.NewIEEE()
	_, _ = h.Write(header[:28])
	_, _ = h.Write(payload)
	binary.BigEndian.PutUint32(header[28:32], h.Sum32())
	records[index] = append(header, payload...)
	if err := os.WriteFile(path, bytes.Join(records, nil), 0o600); err != nil {
		t.Fatalf("write mutated WAL: %v", err)
	}
}

func replacePayloadField(t *testing.T, payload []byte, old, new string) []byte {
	t.Helper()
	if len(old) != len(new) {
		t.Fatal("replacement must preserve length")
	}
	text := string(payload)
	if strings.Count(text, old) != 1 {
		t.Fatalf("field %q appeared %d times in payload", old, strings.Count(text, old))
	}
	return []byte(strings.Replace(text, old, new, 1))
}

type faultWAL struct {
	walHandle
	appendFn func(domain.EventBatch) error
	closeFn  func() error
}

func (f *faultWAL) Append(batch domain.EventBatch) error {
	if f.appendFn != nil {
		return f.appendFn(batch)
	}
	return f.walHandle.Append(batch)
}

func (f *faultWAL) Close() error {
	baseErr := f.walHandle.Close()
	if f.closeFn != nil {
		return errors.Join(baseErr, f.closeFn())
	}
	return baseErr
}

func TestOpenEngineCreatesNewWALAndEmptyState(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if eng.Failure() != nil {
		t.Fatalf("new engine failure = %v", eng.Failure())
	}
	state := testSnapshot(t, eng)
	if state.NextOrderID != 1 || state.NextTradeID != 1 || state.LastPlacementSeq != 0 ||
		state.LastAppliedEventSeq != 0 || state.LastAppliedWALSequence != 0 ||
		state.LastAppliedCommandSequence != 0 || len(state.Orders) != 0 || len(state.Trades) != 0 {
		t.Fatalf("unexpected fresh state: %+v", state)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat new WAL: %v", err)
	}
	if info.Size() != 0 {
		t.Fatalf("new WAL size = %d want 0", info.Size())
	}
	closeTestEngine(t, eng)
}

func TestRestartRestoresBookOrdersTradesAndCursors(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)

	r1 := testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	if r1.OrderID != 1 || r1.CommandSequence != 1 || r1.WALSequence != 1 ||
		r1.EventSequenceStart != 1 || r1.EventSequenceEnd != 2 {
		t.Fatalf("unexpected place 1 reply: %+v", r1)
	}
	r2 := testSubmit(t, eng, testMarketCmd(true, "4"))
	if r2.OrderID != 2 || r2.CommandSequence != 2 || r2.WALSequence != 2 ||
		r2.EventSequenceStart != 3 || r2.EventSequenceEnd != 6 ||
		len(r2.Matches) != 1 || r2.Matches[0].ID != 1 ||
		r2.Matches[0].Price != 10000 || r2.Matches[0].Size != 4 {
		t.Fatalf("unexpected market reply: %+v", r2)
	}
	r3 := testSubmit(t, eng, testLimitCmd(true, "9000", "20"))
	if r3.OrderID != 3 || r3.CommandSequence != 3 || r3.WALSequence != 3 ||
		r3.EventSequenceStart != 7 || r3.EventSequenceEnd != 8 {
		t.Fatalf("unexpected place 3 reply: %+v", r3)
	}
	r4 := testSubmit(t, eng, testLimitCmd(true, "8000", "5"))
	if r4.OrderID != 4 || r4.CommandSequence != 4 || r4.WALSequence != 4 ||
		r4.EventSequenceStart != 9 || r4.EventSequenceEnd != 10 {
		t.Fatalf("unexpected place 4 reply: %+v", r4)
	}
	r5 := testSubmit(t, eng, testCancelCmd(4))
	if r5.OrderID != 4 || r5.CommandSequence != 5 || r5.WALSequence != 5 ||
		r5.EventSequenceStart != 11 || r5.EventSequenceEnd != 11 {
		t.Fatalf("unexpected cancel reply: %+v", r5)
	}
	before := testSnapshot(t, eng)
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	state := testSnapshot(t, eng)
	if !reflect.DeepEqual(state, before) {
		t.Fatalf("restored state mismatch:\n got=%+v\nwant=%+v", state, before)
	}

	maker := state.Orders[1]
	if maker == nil || maker.Status != domain.StatusPartiallyFilled || maker.Version != 3 ||
		maker.Price != testPrice(t, "10000") || maker.OriginalSize != testQty(t, "10") ||
		maker.FilledSize != testQty(t, "4") || maker.RemainingSize != testQty(t, "6") ||
		maker.CanceledSize != 0 || maker.PlacementSeq != 1 ||
		maker.Limit == nil || maker.Limit.TotalVolume != testQty(t, "6") {
		t.Fatalf("restored maker order = %+v", maker)
	}
	taker := state.Orders[2]
	if taker == nil || taker.Status != domain.StatusFilled || taker.Version != 2 ||
		taker.OriginalSize != testQty(t, "4") || taker.FilledSize != testQty(t, "4") ||
		taker.RemainingSize != 0 || taker.CanceledSize != 0 || taker.Limit != nil ||
		taker.OrderType != domain.OrderTypeMarket || taker.Price != 0 {
		t.Fatalf("restored taker order = %+v", taker)
	}
	openBid := state.Orders[3]
	if openBid == nil || openBid.Status != domain.StatusOpen || openBid.Version != 2 ||
		openBid.Price != testPrice(t, "9000") || openBid.OriginalSize != testQty(t, "20") ||
		openBid.RemainingSize != testQty(t, "20") || openBid.PlacementSeq != 2 ||
		openBid.Limit == nil || openBid.Limit.TotalVolume != testQty(t, "20") {
		t.Fatalf("restored open bid = %+v", openBid)
	}
	canceled := state.Orders[4]
	if canceled == nil || canceled.Status != domain.StatusCanceled || canceled.Version != 3 ||
		canceled.OriginalSize != testQty(t, "5") || canceled.FilledSize != 0 ||
		canceled.CanceledSize != testQty(t, "5") || canceled.RemainingSize != 0 ||
		canceled.Limit != nil || canceled.PlacementSeq != 3 {
		t.Fatalf("restored canceled order = %+v", canceled)
	}
	trade := state.Trades[1]
	if trade == nil || trade.TradeID != 1 || trade.Market != string(MarketETH) ||
		trade.TakerOrderID != 2 || trade.MakerOrderID != 1 ||
		trade.Price != testPrice(t, "10000") || trade.Size != testQty(t, "4") ||
		trade.EventSequence != 4 || trade.TakerSide != domain.SideBid ||
		trade.MakerSide != domain.SideAsk || trade.TakerVersionBefore != 1 ||
		trade.MakerVersionBefore != 2 || trade.CommandSequence != 2 {
		t.Fatalf("restored trade = %+v", trade)
	}
	if state.LastAppliedEventSeq != 11 || state.LastAppliedWALSequence != 5 ||
		state.LastAppliedCommandSequence != 5 || state.NextOrderID != 5 ||
		state.NextTradeID != 2 || state.LastPlacementSeq != 3 {
		t.Fatalf("restored cursors = %+v", state)
	}

	book := testBook(t, eng)
	if len(book.Asks) != 1 || book.Asks[0].ID != 1 || book.Asks[0].Price != 10000 ||
		book.Asks[0].Size != 6 || len(book.Bids) != 1 || book.Bids[0].ID != 3 ||
		book.Bids[0].Price != 9000 || book.Bids[0].Size != 20 ||
		book.TotalAskVolume != 6 || book.TotalBidVolume != 20 {
		t.Fatalf("restored book = %+v", book)
	}

	r6 := testSubmit(t, eng, testLimitCmd(true, "7000", "1"))
	if r6.OrderID != 5 || r6.CommandSequence != 6 || r6.WALSequence != 6 ||
		r6.EventSequenceStart != 12 || r6.EventSequenceEnd != 13 {
		t.Fatalf("unexpected reply after restart: %+v", r6)
	}
	state = testSnapshot(t, eng)
	if state.NextOrderID != 6 || state.NextTradeID != 2 ||
		state.LastPlacementSeq != 4 || state.LastAppliedWALSequence != 6 ||
		state.Orders[5] == nil || state.Orders[5].PlacementSeq != 4 {
		t.Fatalf("unexpected state after post-restart append: %+v", state)
	}
	closeTestEngine(t, eng)

	seqs := walRecordSeqs(t, path)
	want := []uint64{1, 2, 3, 4, 5, 6}
	if !reflect.DeepEqual(seqs, want) {
		t.Fatalf("on-disk WAL sequences = %v want %v", seqs, want)
	}
}

func TestRestartRestoresIdempotencyReplayAndConflict(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)

	limitCmd := testWithIdem(testLimitCmd(true, "10000", "10"), "limit-key", "client-a")
	firstLimit := testSubmit(t, eng, limitCmd)
	if firstLimit.OrderID != 1 || firstLimit.IdempotentReplay ||
		firstLimit.CommandSequence != 1 || firstLimit.WALSequence != 1 ||
		firstLimit.EventSequenceStart != 1 || firstLimit.EventSequenceEnd != 2 {
		t.Fatalf("unexpected first limit reply: %+v", firstLimit)
	}
	askReply := testSubmit(t, eng, testLimitCmd(false, "11000", "5"))
	if askReply.OrderID != 2 {
		t.Fatalf("unexpected ask reply: %+v", askReply)
	}
	marketCmd := testWithIdem(testMarketCmd(true, "2"), "market-key", "client-m")
	firstMarket := testSubmit(t, eng, marketCmd)
	if firstMarket.OrderID != 3 || firstMarket.IdempotentReplay ||
		len(firstMarket.Matches) != 1 || firstMarket.Matches[0].ID != 2 ||
		firstMarket.Matches[0].Price != 11000 || firstMarket.Matches[0].Size != 2 {
		t.Fatalf("unexpected first market reply: %+v", firstMarket)
	}
	cancelCmd := testWithIdem(testCancelCmd(2), "cancel-key", "client-c")
	firstCancel := testSubmit(t, eng, cancelCmd)
	if firstCancel.OrderID != 2 || firstCancel.IdempotentReplay {
		t.Fatalf("unexpected first cancel reply: %+v", firstCancel)
	}
	closeTestEngine(t, eng)

	beforeRestartReplay := readRawWALRecords(t, path)
	if len(beforeRestartReplay) != 4 {
		t.Fatalf("WAL record count = %d want 4", len(beforeRestartReplay))
	}

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	state := testSnapshot(t, eng)
	if len(state.IdempotencyIndex) != 3 {
		t.Fatalf("restored idempotency index size = %d want 3", len(state.IdempotencyIndex))
	}
	for _, tc := range []struct {
		clientID string
		scope    domain.IdempotencyScope
		key      string
	}{
		{"client-a", domain.ScopePlaceLimit, "limit-key"},
		{"client-m", domain.ScopePlaceMarket, "market-key"},
		{"client-c", domain.ScopeCancel, "cancel-key"},
	} {
		if _, ok := state.LookupIdempotency(tc.clientID, tc.scope, tc.key); !ok {
			t.Fatalf("idempotency entry missing after restart: %+v", tc)
		}
	}
	limitRes, _ := state.LookupIdempotency("client-a", domain.ScopePlaceLimit, "limit-key")
	if limitRes.ExecutionStatus != domain.IdempotencySucceeded || limitRes.OrderID != 1 ||
		limitRes.WALSequence != 1 || limitRes.CommandSequence != 1 ||
		limitRes.EventSequenceStart != 1 || limitRes.EventSequenceEnd != 2 ||
		limitRes.RequestHash == ([32]byte{}) || len(limitRes.MatchesSummary) != 0 ||
		limitRes.OriginalResponseSummary != (domain.ResponseSummary{
			HTTPStatus: 200, Outcome: "LIMIT_PLACED", Message: "limit order placed",
		}) {
		t.Fatalf("restored limit idempotency metadata mismatch: %+v", limitRes)
	}
	marketRes, _ := state.LookupIdempotency("client-m", domain.ScopePlaceMarket, "market-key")
	if marketRes.ExecutionStatus != domain.IdempotencySucceeded || marketRes.OrderID != 3 ||
		marketRes.WALSequence != 3 || marketRes.CommandSequence != 3 ||
		marketRes.EventSequenceStart != 5 || marketRes.EventSequenceEnd != 8 ||
		marketRes.RequestHash == ([32]byte{}) ||
		marketRes.OriginalResponseSummary != (domain.ResponseSummary{
			HTTPStatus: 200, Outcome: "MARKET_MATCHED",
		}) ||
		len(marketRes.MatchesSummary) != 1 ||
		marketRes.MatchesSummary[0] != (domain.MatchSummary{
			MakerOrderID: 2, Price: testPrice(t, "11000"), Size: testQty(t, "2"),
		}) {
		t.Fatalf("restored market idempotency metadata mismatch: %+v", marketRes)
	}
	cancelRes, _ := state.LookupIdempotency("client-c", domain.ScopeCancel, "cancel-key")
	if cancelRes.ExecutionStatus != domain.IdempotencySucceeded || cancelRes.OrderID != 2 ||
		cancelRes.WALSequence != 4 || cancelRes.CommandSequence != 4 ||
		cancelRes.EventSequenceStart != 9 || cancelRes.EventSequenceEnd != 9 ||
		cancelRes.RequestHash == ([32]byte{}) || len(cancelRes.MatchesSummary) != 0 ||
		cancelRes.OriginalResponseSummary != (domain.ResponseSummary{
			HTTPStatus: 200, Outcome: "CANCELED", Message: "order cancelled",
		}) {
		t.Fatalf("restored cancel idempotency metadata mismatch: %+v", cancelRes)
	}
	if len(state.Trades) != 1 {
		t.Fatalf("restored trade count = %d want 1", len(state.Trades))
	}

	rawBefore := readRawWALRecords(t, path)
	stateBefore := testSnapshot(t, eng)

	replayLimit := testSubmit(t, eng, limitCmd)
	if !replayLimit.IdempotentReplay || replayLimit.OrderID != 1 ||
		replayLimit.CommandSequence != 1 || replayLimit.WALSequence != 1 ||
		replayLimit.EventSequenceStart != 1 || replayLimit.EventSequenceEnd != 2 {
		t.Fatalf("unexpected limit replay: %+v", replayLimit)
	}
	replayMarket := testSubmit(t, eng, marketCmd)
	if !replayMarket.IdempotentReplay || replayMarket.OrderID != 3 ||
		!reflect.DeepEqual(replayMarket.Matches, firstMarket.Matches) ||
		replayMarket.CommandSequence != firstMarket.CommandSequence ||
		replayMarket.WALSequence != firstMarket.WALSequence ||
		replayMarket.EventSequenceStart != firstMarket.EventSequenceStart ||
		replayMarket.EventSequenceEnd != firstMarket.EventSequenceEnd {
		t.Fatalf("unexpected market replay: first=%+v replay=%+v", firstMarket, replayMarket)
	}
	replayCancel := testSubmit(t, eng, cancelCmd)
	if !replayCancel.IdempotentReplay || replayCancel.OrderID != 2 ||
		replayCancel.CommandSequence != firstCancel.CommandSequence ||
		replayCancel.WALSequence != firstCancel.WALSequence ||
		replayCancel.EventSequenceStart != firstCancel.EventSequenceStart ||
		replayCancel.EventSequenceEnd != firstCancel.EventSequenceEnd {
		t.Fatalf("unexpected cancel replay: first=%+v replay=%+v", firstCancel, replayCancel)
	}

	conflictLimit := testWithIdem(testLimitCmd(true, "10001", "10"), "limit-key", "client-a")
	if _, err := eng.Submit(context.Background(), conflictLimit); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict limit error = %v, want %v", err, ErrIdempotencyConflict)
	}
	conflictMarket := testWithIdem(testMarketCmd(true, "3"), "market-key", "client-m")
	if _, err := eng.Submit(context.Background(), conflictMarket); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict market error = %v, want %v", err, ErrIdempotencyConflict)
	}
	conflictCancel := testWithIdem(testCancelCmd(3), "cancel-key", "client-c")
	if _, err := eng.Submit(context.Background(), conflictCancel); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict cancel error = %v, want %v", err, ErrIdempotencyConflict)
	}

	if after := testSnapshot(t, eng); !reflect.DeepEqual(stateBefore, after) {
		t.Fatal("idempotent replay or conflict mutated state")
	}
	if after := testSnapshot(t, eng); len(after.Trades) != 1 {
		t.Fatalf("idempotent retry produced extra trades: %d", len(after.Trades))
	}
	if after := readRawWALRecords(t, path); !reflect.DeepEqual(rawBefore, after) {
		t.Fatal("idempotent replay or conflict appended WAL records")
	}
}

func TestOpenEngineRejectsCorruptedWALAndReleasesLock(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func([]byte)
		want   error
	}{
		{"magic", func(b []byte) { b[0] = 'X' }, wal.ErrInvalidMagic},
		{"crc32", func(b []byte) { b[len(b)-1] ^= 0xff }, wal.ErrCRCMismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := testWALPath(t)
			eng := openTestEngine(t, path)
			testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
			closeTestEngine(t, eng)

			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read WAL: %v", err)
			}
			corrupted := append([]byte(nil), raw...)
			tc.mutate(corrupted)
			if err := os.WriteFile(path, corrupted, 0o600); err != nil {
				t.Fatalf("write corrupted WAL: %v", err)
			}

			eng2, err := OpenEngine(path)
			if err == nil {
				closeTestEngine(t, eng2)
				t.Fatal("OpenEngine succeeded on corrupted WAL")
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("OpenEngine error = %v, want %v", err, tc.want)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read WAL after failed open: %v", err)
			}
			if !bytes.Equal(after, corrupted) {
				t.Fatal("failed OpenEngine modified corrupted WAL")
			}
			w, walErr := wal.Open(path)
			if w != nil {
				_ = w.Close()
			}
			if !errors.Is(walErr, tc.want) {
				t.Fatalf("WAL lock not released after startup failure: %v", walErr)
			}
		})
	}
}

func TestOpenEngineRejectsSequenceGapAndReplayFailure(t *testing.T) {
	t.Run("wal_sequence_gap", func(t *testing.T) {
		path := testWALPath(t)
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
		testSubmit(t, eng, testLimitCmd(true, "10001", "1"))
		closeTestEngine(t, eng)

		mutateRawRecord(t, path, 1, func(header, payload []byte) ([]byte, []byte) {
			binary.BigEndian.PutUint64(header[8:16], 3)
			payload = replacePayloadField(t, payload, `"walSequence":2`, `"walSequence":3`)
			return header, payload
		})

		eng2, err := OpenEngine(path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine succeeded on WAL sequence gap")
		}
		if !errors.Is(err, wal.ErrSequenceGap) {
			t.Fatalf("OpenEngine error = %v, want %v", err, wal.ErrSequenceGap)
		}
		if eng2 != nil {
			t.Fatal("engine must not be ready after sequence gap")
		}
		w, walErr := wal.Open(path)
		if w != nil {
			_ = w.Close()
		}
		if !errors.Is(walErr, wal.ErrSequenceGap) {
			t.Fatalf("lock not released after sequence gap failure: %v", walErr)
		}
	})

	t.Run("replay_apply_failure", func(t *testing.T) {
		path := testWALPath(t)
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
		testSubmit(t, eng, testLimitCmd(true, "10001", "1"))
		testSubmit(t, eng, testLimitCmd(true, "10002", "1"))
		closeTestEngine(t, eng)

		// Corrupt the middle record's command sequence while keeping WAL frame,
		// CRC, header/payload WALSequence and WAL sequence continuity structurally valid.
		mutateRawRecord(t, path, 1, func(header, payload []byte) ([]byte, []byte) {
			payload = replacePayloadField(t, payload, `"commandSequence":2`, `"commandSequence":5`)
			return header, payload
		})

		eng2, err := OpenEngine(path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine succeeded despite replay ApplyBatch failure")
		}
		if eng2 != nil {
			t.Fatal("engine must not be ready when replay ApplyBatch fails")
		}
		if !errors.Is(err, ErrInternalState) || !errors.Is(err, domain.ErrInvalidSequence) {
			t.Fatalf("OpenEngine error = %v, want internal replay failure wrapping %v", err, domain.ErrInvalidSequence)
		}
		w, walErr := wal.Open(path)
		if walErr != nil {
			t.Fatalf("WAL lock not released after replay failure: %v", walErr)
		}
		batches, err := w.ReadAll()
		if err != nil || len(batches) != 3 {
			_ = w.Close()
			t.Fatalf("expected structurally valid WAL (3 records), batches=%d err=%v", len(batches), err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
	})
}

func TestOpenEngineSingleInstanceLock(t *testing.T) {
	path := testWALPath(t)
	eng1 := openTestEngine(t, path)
	eng2, err := OpenEngine(path)
	if err == nil {
		closeTestEngine(t, eng2)
		t.Fatal("second OpenEngine succeeded while first held lock")
	}
	if !errors.Is(err, wal.ErrLocked) {
		t.Fatalf("second OpenEngine error = %v, want %v", err, wal.ErrLocked)
	}
	closeTestEngine(t, eng1)
	eng3 := openTestEngine(t, path)
	closeTestEngine(t, eng3)
}

func TestCloseWithErrorPropagatesWALCloseError(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	testSubmit(t, eng, testLimitCmd(true, "10000", "1"))

	injected := errors.New("injected WAL close failure")
	base := eng.wal
	eng.wal = &faultWAL{
		walHandle: base,
		closeFn:   func() error { return injected },
	}
	err := eng.CloseWithError()
	if !errors.Is(err, injected) {
		t.Fatalf("CloseWithError = %v, want %v", err, injected)
	}
	if err2 := eng.CloseWithError(); !errors.Is(err2, injected) {
		t.Fatalf("second CloseWithError = %v, want %v", err2, injected)
	}
	// The underlying WAL must still have been closed and its lock released.
	w, err := wal.Open(path)
	if err != nil {
		t.Fatalf("WAL lock not released after CloseWithError: %v", err)
	}
	batches, err := w.ReadAll()
	if err != nil || len(batches) != 1 {
		_ = w.Close()
		t.Fatalf("WAL recover after close error: batches=%d err=%v", len(batches), err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close WAL: %v", err)
	}
}
