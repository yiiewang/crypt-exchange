package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

func testSnapshotSpecs() map[Market]domain.MarketSpec {
	return map[Market]domain.MarketSpec{
		MarketETH: DefaultMarketSpec(),
		Market("BTC"): {
			PriceScale: 1000,
			QtyScale:   1000,
			TickSize:   1,
			LotSize:    1,
		},
	}
}

func limitCmdForMarket(market Market, bid bool, price domain.PriceTicks, qty domain.QtyUnits) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type:          LimitOrder,
			Bid:           bid,
			Market:        market,
			UseFixedPoint: true,
			PriceTicks:    price,
			QtyUnits:      qty,
		},
	}
}

func marketCmdForMarket(market Market, bid bool, qty domain.QtyUnits) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type:          MarketOrder,
			Bid:           bid,
			Market:        market,
			UseFixedPoint: true,
			QtyUnits:      qty,
		},
	}
}

func readSnapshotParts(t *testing.T, path string) ([]byte, []byte) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	if len(data) < SnapshotHeaderSize {
		t.Fatalf("snapshot too short: %d", len(data))
	}
	payloadLen := int(binary.BigEndian.Uint32(data[8:12]))
	if len(data) != SnapshotHeaderSize+payloadLen {
		t.Fatalf("snapshot length %d != header+payload %d", len(data), SnapshotHeaderSize+payloadLen)
	}
	return append([]byte(nil), data[:SnapshotHeaderSize]...),
		append([]byte(nil), data[SnapshotHeaderSize:]...)
}

func rebuildSnapshotPayloadBytes(t *testing.T, snapBytes []byte, mutate func(*snapshotPayload)) []byte {
	t.Helper()
	if len(snapBytes) < SnapshotHeaderSize {
		t.Fatal("snapshot too short")
	}
	payload := snapBytes[SnapshotHeaderSize:]
	var p snapshotPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		t.Fatalf("unmarshal snapshot payload: %v", err)
	}
	mutate(&p)
	newPayload, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal mutated snapshot payload: %v", err)
	}
	rec, err := buildSnapshotRecord(newPayload)
	if err != nil {
		t.Fatalf("build mutated snapshot record: %v", err)
	}
	return rec
}

func testTempFilePrefix(snapshotPath string) string {
	return filepath.Base(snapshotPath) + ".tmp-"
}

func assertNoSnapshotTempFiles(t *testing.T, dir, snapshotPath string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	prefix := testTempFilePrefix(snapshotPath)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			t.Fatalf("leftover snapshot temp file: %s", entry.Name())
		}
	}
}

func TestSnapshotEmptyStateSaveAndLoad(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	before := testSnapshot(t, eng)

	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotPath := eng.SnapshotPath()
	if snapshotPath != SnapshotPathForWAL(path) {
		t.Fatalf("snapshot path = %q want %q", snapshotPath, SnapshotPathForWAL(path))
	}
	info, err := os.Stat(snapshotPath)
	if err != nil {
		t.Fatalf("stat snapshot: %v", err)
	}
	if info.Size() < SnapshotHeaderSize {
		t.Fatalf("snapshot size = %d", info.Size())
	}
	header, _ := readSnapshotParts(t, snapshotPath)
	if string(header[0:4]) != SnapshotMagic || header[4] != SnapshotFormatVersion ||
		header[5] != domain.SchemaVersionV1 {
		t.Fatalf("unexpected snapshot header: %x", header)
	}
	loaded, err := loadSnapshot(snapshotPath)
	if err != nil {
		t.Fatalf("loadSnapshot: %v", err)
	}
	if !reflect.DeepEqual(before, loaded) {
		t.Fatalf("loaded empty snapshot mismatch:\n got=%+v\nwant=%+v", loaded, before)
	}
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatalf("restored empty state mismatch: %+v", after)
	}
	if len(walRecordSeqs(t, path)) != 0 {
		t.Fatal("empty snapshot startup wrote WAL records")
	}
}

func TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket(t *testing.T) {
	path := testWALPath(t)
	specs := testSnapshotSpecs()
	eng, err := OpenEngineWithMarketSpecs(path, specs)
	if err != nil {
		t.Fatalf("OpenEngineWithMarketSpecs: %v", err)
	}

	limitCmd := testWithIdem(testLimitCmd(false, "10000", "10"), "limit-key", "client-a")
	firstLimit := testSubmit(t, eng, limitCmd)
	if firstLimit.OrderID != 1 || firstLimit.CommandSequence != 1 || firstLimit.WALSequence != 1 {
		t.Fatalf("unexpected first limit reply: %+v", firstLimit)
	}
	marketCmd := testWithIdem(testMarketCmd(true, "4"), "market-key", "client-m")
	firstMarket := testSubmit(t, eng, marketCmd)
	if firstMarket.OrderID != 2 || len(firstMarket.Matches) != 1 ||
		firstMarket.Matches[0].ID != 1 || firstMarket.Matches[0].Price != 10000 ||
		firstMarket.Matches[0].Size != 4 {
		t.Fatalf("unexpected first market reply: %+v", firstMarket)
	}
	bidOpen := testSubmit(t, eng, testLimitCmd(true, "9000", "20"))
	if bidOpen.OrderID != 3 {
		t.Fatalf("unexpected bid reply: %+v", bidOpen)
	}
	bidCancel := testSubmit(t, eng, testLimitCmd(true, "8000", "5"))
	if bidCancel.OrderID != 4 {
		t.Fatalf("unexpected cancel-target reply: %+v", bidCancel)
	}
	cancelCmd := testWithIdem(testCancelCmd(4), "cancel-key", "client-c")
	firstCancel := testSubmit(t, eng, cancelCmd)
	if firstCancel.OrderID != 4 || firstCancel.WALSequence != 5 {
		t.Fatalf("unexpected cancel reply: %+v", firstCancel)
	}
	btcBid := testSubmit(t, eng, limitCmdForMarket(Market("BTC"), true, 100000, 500))
	if btcBid.OrderID != 5 {
		t.Fatalf("unexpected BTC bid reply: %+v", btcBid)
	}
	btcAsk := testSubmit(t, eng, limitCmdForMarket(Market("BTC"), false, 110000, 300))
	if btcAsk.OrderID != 6 {
		t.Fatalf("unexpected BTC ask reply: %+v", btcAsk)
	}
	btcMarket := testSubmit(t, eng, marketCmdForMarket(Market("BTC"), true, 100))
	if btcMarket.OrderID != 7 || btcMarket.WALSequence != 8 ||
		len(btcMarket.Matches) != 1 || btcMarket.Matches[0].ID != 6 {
		t.Fatalf("unexpected BTC market reply: %+v", btcMarket)
	}

	beforeSnapshot := testSnapshot(t, eng)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotPath := eng.SnapshotPath()
	loaded, err := loadSnapshot(snapshotPath)
	if err != nil {
		t.Fatalf("loadSnapshot: %v", err)
	}
	if !reflect.DeepEqual(beforeSnapshot, loaded) {
		t.Fatalf("snapshot content does not match published state")
	}
	if len(loaded.MarketSpecs) != 2 || loaded.MarketSpecs["BTC"] != specs[Market("BTC")] {
		t.Fatalf("market specs not preserved: %+v", loaded.MarketSpecs)
	}
	if loaded.LastAppliedWALSequence != 8 || loaded.LastAppliedCommandSequence != 8 ||
		loaded.LastAppliedEventSeq != 19 || loaded.NextOrderID != 8 ||
		loaded.NextTradeID != 3 || loaded.LastPlacementSeq != 5 {
		t.Fatalf("snapshot cursors mismatch: %+v", loaded)
	}
	if len(loaded.Orders) != 7 || len(loaded.Trades) != 2 ||
		len(loaded.Orderbooks) != 2 || len(loaded.IdempotencyIndex) != 3 {
		t.Fatalf("snapshot content counts mismatch: orders=%d trades=%d books=%d idem=%d",
			len(loaded.Orders), len(loaded.Trades), len(loaded.Orderbooks), len(loaded.IdempotencyIndex))
	}
	if o := loaded.Orders[1]; o == nil || o.Status != domain.StatusPartiallyFilled ||
		o.FilledSize != testQty(t, "4") || o.RemainingSize != testQty(t, "6") ||
		o.Limit == nil || o.Limit.TotalVolume != testQty(t, "6") {
		t.Fatalf("partial order not preserved: %+v", o)
	}
	if o := loaded.Orders[4]; o == nil || o.Status != domain.StatusCanceled || o.Limit != nil {
		t.Fatalf("canceled order not preserved: %+v", o)
	}
	if o := loaded.Orders[2]; o == nil || o.Status != domain.StatusFilled || o.Price != 0 {
		t.Fatalf("filled market order not preserved: %+v", o)
	}
	if tr := loaded.Trades[1]; tr == nil || tr.Size != testQty(t, "4") ||
		tr.MakerOrderID != 1 || tr.TakerOrderID != 2 {
		t.Fatalf("trade 1 not preserved: %+v", tr)
	}
	if tr := loaded.Trades[2]; tr == nil || tr.Market != "BTC" ||
		tr.Size != 100 || tr.Price != 110000 || tr.MakerOrderID != 6 || tr.TakerOrderID != 7 {
		t.Fatalf("trade 2 not preserved: %+v", tr)
	}
	if book := loaded.Orderbooks["BTC"]; book == nil || len(book.Asks) != 1 ||
		book.Asks[0].Price != 110000 || book.Asks[0].TotalVolume != 200 ||
		len(book.Bids) != 1 || book.Bids[0].Price != 100000 {
		t.Fatalf("BTC orderbook not preserved: %+v", book)
	}
	limitRes, ok := loaded.LookupIdempotency("client-a", domain.ScopePlaceLimit, "limit-key")
	if !ok || limitRes.ExecutionStatus != domain.IdempotencySucceeded ||
		limitRes.OrderID != 1 || limitRes.RequestHash == ([32]byte{}) ||
		limitRes.OriginalResponseSummary.HTTPStatus != 200 ||
		limitRes.OriginalResponseSummary.Outcome != "LIMIT_PLACED" ||
		limitRes.OriginalResponseSummary.Message != "limit order placed" {
		t.Fatalf("limit idempotency not preserved: %+v", limitRes)
	}
	marketRes, ok := loaded.LookupIdempotency("client-m", domain.ScopePlaceMarket, "market-key")
	if !ok || marketRes.OrderID != 2 || len(marketRes.MatchesSummary) != 1 ||
		marketRes.MatchesSummary[0] != (domain.MatchSummary{
			MakerOrderID: 1, Price: testPrice(t, "10000"), Size: testQty(t, "4"),
		}) || marketRes.OriginalResponseSummary.Outcome != "MARKET_MATCHED" {
		t.Fatalf("market idempotency/matches not preserved: %+v", marketRes)
	}
	cancelRes, ok := loaded.LookupIdempotency("client-c", domain.ScopeCancel, "cancel-key")
	if !ok || cancelRes.OrderID != 4 || cancelRes.OriginalResponseSummary.Outcome != "CANCELED" {
		t.Fatalf("cancel idempotency not preserved: %+v", cancelRes)
	}
	closeTestEngine(t, eng)
	wantState := beforeSnapshot

	// Prove startup actually uses the snapshot instead of replaying old WAL:
	// mutate the first WAL record's commandSequence (structurally valid WAL,
	// invalid ApplyBatch). If it were replayed, startup would fail.
	mutateRawRecord(t, path, 0, func(header, payload []byte) ([]byte, []byte) {
		payload = replacePayloadField(t, payload, `"commandSequence":1`, `"commandSequence":5`)
		return header, payload
	})

	eng, err = OpenEngineWithMarketSpecs(path, specs)
	if err != nil {
		t.Fatalf("restart from snapshot failed: %v", err)
	}
	afterRestart := testSnapshot(t, eng)
	if !reflect.DeepEqual(wantState, afterRestart) {
		t.Fatalf("restored state mismatch after snapshot load")
	}

	// Idempotent replays restore original responses and do not add trades/WAL.
	rawBefore := readRawWALRecords(t, path)
	replayLimit := testSubmit(t, eng, limitCmd)
	if !replayLimit.IdempotentReplay || replayLimit.OrderID != 1 ||
		replayLimit.CommandSequence != firstLimit.CommandSequence ||
		replayLimit.WALSequence != firstLimit.WALSequence {
		t.Fatalf("unexpected limit replay after snapshot restart: %+v", replayLimit)
	}
	replayMarket := testSubmit(t, eng, marketCmd)
	if !replayMarket.IdempotentReplay || replayMarket.OrderID != 2 ||
		!reflect.DeepEqual(replayMarket.Matches, firstMarket.Matches) ||
		replayMarket.CommandSequence != firstMarket.CommandSequence ||
		replayMarket.WALSequence != firstMarket.WALSequence {
		t.Fatalf("unexpected market replay after snapshot restart: first=%+v replay=%+v", firstMarket, replayMarket)
	}
	replayCancel := testSubmit(t, eng, cancelCmd)
	if !replayCancel.IdempotentReplay || replayCancel.OrderID != 4 ||
		replayCancel.WALSequence != firstCancel.WALSequence {
		t.Fatalf("unexpected cancel replay after snapshot restart: %+v", replayCancel)
	}
	conflict := testWithIdem(testMarketCmd(true, "5"), "market-key", "client-m")
	if _, err := eng.Submit(context.Background(), conflict); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("idempotency conflict error = %v, want %v", err, ErrIdempotencyConflict)
	}
	if stateNow := testSnapshot(t, eng); !reflect.DeepEqual(wantState, stateNow) ||
		len(stateNow.Trades) != 2 {
		t.Fatalf("idempotent retry changed state or duplicated trades: trades=%d", len(stateNow.Trades))
	}
	if afterRaw := readRawWALRecords(t, path); !reflect.DeepEqual(rawBefore, afterRaw) {
		t.Fatal("idempotent retry after snapshot restart appended WAL records")
	}

	// Continue after snapshot restart: verify ID/TradeID/sequence continuity.
	ask8 := testSubmit(t, eng, testLimitCmd(false, "12000", "1"))
	if ask8.OrderID != 8 || ask8.CommandSequence != 9 || ask8.WALSequence != 9 ||
		ask8.EventSequenceStart != 20 || ask8.EventSequenceEnd != 21 {
		t.Fatalf("unexpected post-snapshot limit reply: %+v", ask8)
	}
	taker9 := testSubmit(t, eng, testMarketCmd(true, "1"))
	if taker9.OrderID != 9 || taker9.CommandSequence != 10 || taker9.WALSequence != 10 ||
		taker9.EventSequenceStart != 22 || taker9.EventSequenceEnd != 25 {
		t.Fatalf("unexpected post-snapshot market reply: %+v", taker9)
	}
	finalState := testSnapshot(t, eng)
	if finalState.Trades[3] == nil || finalState.Trades[3].TradeID != 3 ||
		finalState.NextOrderID != 10 || finalState.NextTradeID != 4 ||
		finalState.LastPlacementSeq != 6 || finalState.LastAppliedEventSeq != 25 ||
		finalState.LastAppliedWALSequence != 10 || finalState.LastAppliedCommandSequence != 10 {
		t.Fatalf("unexpected final state after post-snapshot continuation: %+v", finalState)
	}
	closeTestEngine(t, eng)
}

func TestSnapshotAppendWALAfterSnapshotAndRestart(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	ask := testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	if ask.OrderID != 1 || ask.WALSequence != 1 {
		t.Fatalf("unexpected ask reply: %+v", ask)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotPath := eng.SnapshotPath()
	snapshotState, err := loadSnapshot(snapshotPath)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if snapshotState.LastAppliedWALSequence != 1 ||
		len(snapshotState.Trades) != 0 || snapshotState.NextOrderID != 2 {
		t.Fatalf("unexpected snapshot state before post-snapshot WAL: %+v", snapshotState)
	}
	mkt := testSubmit(t, eng, testMarketCmd(true, "4"))
	if mkt.WALSequence != 2 || mkt.OrderID != 2 {
		t.Fatalf("unexpected market reply: %+v", mkt)
	}
	bid := testSubmit(t, eng, testLimitCmd(true, "9000", "5"))
	if bid.WALSequence != 3 || bid.OrderID != 3 {
		t.Fatalf("unexpected bid reply: %+v", bid)
	}
	beforeClose := testSnapshot(t, eng)
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	afterRestart := testSnapshot(t, eng)
	if !reflect.DeepEqual(beforeClose, afterRestart) {
		t.Fatalf("state after snapshot + WAL tail replay mismatch:\n got=%+v\nwant=%+v", afterRestart, beforeClose)
	}
	if afterRestart.LastAppliedWALSequence != 3 || afterRestart.LastAppliedEventSeq != 8 ||
		afterRestart.LastAppliedCommandSequence != 3 || len(afterRestart.Trades) != 1 ||
		afterRestart.Orders[1].Status != domain.StatusPartiallyFilled ||
		afterRestart.Orders[1].RemainingSize != testQty(t, "6") {
		t.Fatalf("unexpected restored cursors/orders: %+v", afterRestart)
	}
	if loaded, err := loadSnapshot(snapshotPath); err != nil {
		t.Fatalf("load snapshot after restart: %v", err)
	} else if loaded.LastAppliedWALSequence != 1 {
		t.Fatalf("snapshot file was changed implicitly: seq=%d want 1", loaded.LastAppliedWALSequence)
	}
	next := testSubmit(t, eng, testLimitCmd(true, "8000", "1"))
	if next.OrderID != 4 || next.CommandSequence != 4 || next.WALSequence != 4 ||
		next.EventSequenceStart != 9 || next.EventSequenceEnd != 10 {
		t.Fatalf("unexpected reply after snapshot+WAL restart: %+v", next)
	}
}

func TestSnapshotSaveFailureAtomicityAndCleanup(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testLimitCmd(true, "10000", "1")); reply.OrderID != 1 {
		t.Fatalf("unexpected order 1: %+v", reply)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("initial SaveSnapshot: %v", err)
	}
	snapshotPath := eng.SnapshotPath()
	oldBytes, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatalf("read old snapshot: %v", err)
	}
	oldState, err := loadSnapshot(snapshotPath)
	if err != nil {
		t.Fatalf("load old snapshot: %v", err)
	}
	if reply := testSubmit(t, eng, testLimitCmd(true, "9000", "1")); reply.OrderID != 2 {
		t.Fatalf("unexpected order 2: %+v", reply)
	}
	newState := testSnapshot(t, eng)
	dir := filepath.Dir(snapshotPath)

	failures := []struct {
		name      string
		inject    func(hooks *snapshotHooks, injected error)
		oldIntact bool
		checkNew  bool
	}{
		{
			name: "create_temp_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.createTemp = func(string, string) (*os.File, error) {
					return nil, injected
				}
			},
			oldIntact: true,
		},
		{
			name: "temp_write_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.writeFile = func(*os.File, []byte) error { return injected }
			},
			oldIntact: true,
		},
		{
			name: "temp_short_write_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.writeFile = func(f *os.File, data []byte) error {
					if len(data) < 2 {
						return injected
					}
					if _, err := f.Write(data[:len(data)/2]); err != nil {
						return err
					}
					return injected
				}
			},
			oldIntact: true,
		},
		{
			name: "fsync_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.syncFile = func(*os.File) error { return injected }
			},
			oldIntact: true,
		},
		{
			name: "close_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.closeFile = func(f *os.File) error {
					_ = f.Close()
					return injected
				}
			},
			oldIntact: true,
		},
		{
			name: "rename_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.rename = func(string, string) error { return injected }
			},
			oldIntact: true,
		},
		{
			name: "parent_dir_sync_failure",
			inject: func(hooks *snapshotHooks, injected error) {
				hooks.syncDir = func(string) error { return injected }
			},
			oldIntact: false,
			checkNew:  true,
		},
	}
	for _, tc := range failures {
		t.Run(tc.name, func(t *testing.T) {
			injected := errors.New("injected " + tc.name)
			eng.snapshotHooks = defaultSnapshotHooks()
			tc.inject(&eng.snapshotHooks, injected)
			err := eng.SaveSnapshot()
			if !errors.Is(err, injected) {
				t.Fatalf("SaveSnapshot error = %v, want %v", err, injected)
			}
			assertNoSnapshotTempFiles(t, dir, snapshotPath)
			if eng.Failure() != nil {
				t.Fatalf("snapshot save failure marked engine failed: %v", eng.Failure())
			}
			if tc.oldIntact {
				after, err := os.ReadFile(snapshotPath)
				if err != nil {
					t.Fatalf("read snapshot after failure: %v", err)
				}
				if !bytes.Equal(after, oldBytes) {
					t.Fatal("old snapshot was modified by failed snapshot save")
				}
				loaded, err := loadSnapshot(snapshotPath)
				if err != nil {
					t.Fatalf("old snapshot unreadable: %v", err)
				}
				if !reflect.DeepEqual(loaded, oldState) {
					t.Fatal("old snapshot content changed")
				}
			}
			if tc.checkNew {
				loaded, err := loadSnapshot(snapshotPath)
				if err != nil {
					t.Fatalf("new snapshot unreadable after dir fsync failure: %v", err)
				}
				if !reflect.DeepEqual(loaded, newState) {
					t.Fatal("renamed snapshot content mismatch after dir fsync failure")
				}
			}
		})
	}
	// Default hooks recover and report success; no temp left.
	eng.snapshotHooks = defaultSnapshotHooks()
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot with default hooks: %v", err)
	}
	assertNoSnapshotTempFiles(t, dir, snapshotPath)
	loaded, err := loadSnapshot(snapshotPath)
	if err != nil || !reflect.DeepEqual(loaded, newState) {
		t.Fatalf("final snapshot mismatch: err=%v loaded=%+v", err, loaded)
	}
	closeTestEngine(t, eng)
}

func TestSnapshotSaveConcurrentWithWrites(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testLimitCmd(true, "10000", "1")); reply.OrderID != 1 {
		t.Fatalf("unexpected initial order: %+v", reply)
	}
	initialState := testSnapshot(t, eng)
	initialSeq := initialState.LastAppliedWALSequence

	hooks := defaultSnapshotHooks()
	defaultWrite := hooks.writeFile
	started := make(chan struct{})
	release := make(chan struct{})
	hooks.writeFile = func(f *os.File, data []byte) error {
		close(started)
		<-release
		return defaultWrite(f, data)
	}
	eng.snapshotHooks = hooks

	snapErrCh := make(chan error, 1)
	go func() {
		snapErrCh <- eng.SaveSnapshot()
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("snapshot save did not reach write phase")
	}

	// Writes must not be blocked by snapshot saving and must succeed.
	writesDone := make(chan error, 1)
	go func() {
		for i := 0; i < 5; i++ {
			if _, err := eng.Submit(context.Background(), testLimitCmd(true, "9000", "1")); err != nil {
				writesDone <- err
				return
			}
		}
		if _, err := eng.Submit(context.Background(), testCancelCmd(1)); err != nil {
			writesDone <- err
			return
		}
		writesDone <- nil
	}()
	select {
	case err := <-writesDone:
		if err != nil {
			t.Fatalf("concurrent writes failed during snapshot save: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("engine writes were blocked by snapshot saving")
	}

	close(release)
	if err := <-snapErrCh; err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	finalState := testSnapshot(t, eng)
	if finalState.LastAppliedWALSequence <= initialSeq {
		t.Fatalf("expected concurrent writes after snapshot capture: initial=%d final=%d",
			initialSeq, finalState.LastAppliedWALSequence)
	}
	if len(finalState.Orders) != 6 {
		t.Fatalf("unexpected final order count: %d", len(finalState.Orders))
	}

	// The saved snapshot must correspond to the immutable state captured before
	// the concurrent writes started.
	snapshotPath := eng.SnapshotPath()
	loaded, err := loadSnapshot(snapshotPath)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if !reflect.DeepEqual(loaded, initialState) {
		t.Fatalf("snapshot is not a consistent immutable state:\n got=%+v\nwant=%+v", loaded, initialState)
	}
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	restored := testSnapshot(t, eng)
	if !reflect.DeepEqual(restored, finalState) {
		t.Fatalf("restart after concurrent snapshot+writes mismatch")
	}
	if restored.LastAppliedWALSequence != 7 || restored.NextOrderID != 7 ||
		restored.NextTradeID != 1 || restored.LastPlacementSeq != 6 {
		t.Fatalf("unexpected restored cursors: %+v", restored)
	}
	if loaded, err := loadSnapshot(snapshotPath); err != nil {
		t.Fatalf("load snapshot after restart: %v", err)
	} else if !reflect.DeepEqual(loaded, initialState) {
		t.Fatal("snapshot content changed after restart")
	}
}

func TestSnapshotMissingFullReplay(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	testSubmit(t, eng, testMarketCmd(true, "4"))
	before := testSnapshot(t, eng)
	closeTestEngine(t, eng)

	snapshotPath := SnapshotPathForWAL(path)
	if _, err := os.Stat(snapshotPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no snapshot file, stat err=%v", err)
	}
	eng = openTestEngine(t, path)
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("full WAL replay without snapshot mismatch")
	}
	closeTestEngine(t, eng)

	// Existing snapshot removed => full WAL replay remains supported.
	eng = openTestEngine(t, path)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	closeTestEngine(t, eng)
	if err := os.Remove(snapshotPath); err != nil {
		t.Fatalf("remove snapshot: %v", err)
	}
	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	if after := testSnapshot(t, eng); !reflect.DeepEqual(before, after) {
		t.Fatal("full WAL replay after snapshot removal mismatch")
	}
	if _, err := os.Stat(snapshotPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("startup unexpectedly recreated snapshot, stat err=%v", err)
	}
}

func makeSnapshotFixture(t *testing.T) (walPath, snapPath string, walBytes, snapBytes []byte, state *domain.StateStore) {
	t.Helper()
	dir := t.TempDir()
	walPath = filepath.Join(dir, "wal.log")
	eng := openTestEngine(t, walPath)
	testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
	testSubmit(t, eng, testMarketCmd(true, "4"))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	state = testSnapshot(t, eng)
	snapPath = eng.SnapshotPath()
	closeTestEngine(t, eng)
	var err error
	walBytes, err = os.ReadFile(walPath)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	snapBytes, err = os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	return walPath, snapPath, walBytes, snapBytes, state
}

func writeSnapshotCase(t *testing.T, walBytes, snapBytes []byte) (walPath, snapPath string) {
	t.Helper()
	dir := t.TempDir()
	walPath = filepath.Join(dir, "wal.log")
	snapPath = SnapshotPathForWAL(walPath)
	if err := os.WriteFile(walPath, walBytes, 0o600); err != nil {
		t.Fatalf("write WAL: %v", err)
	}
	if err := os.WriteFile(snapPath, snapBytes, 0o600); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	return walPath, snapPath
}

func assertSnapshotStartupRejected(t *testing.T, walPath, snapPath string, mutated []byte, want error) {
	t.Helper()
	eng, err := OpenEngine(walPath)
	if err == nil {
		closeTestEngine(t, eng)
		t.Fatal("OpenEngine succeeded with invalid snapshot")
	}
	if eng != nil {
		t.Fatal("engine must not be returned on snapshot failure")
	}
	if !errors.Is(err, want) {
		t.Fatalf("OpenEngine error = %v, want %v", err, want)
	}
	after, readErr := os.ReadFile(snapPath)
	if readErr != nil {
		t.Fatalf("read snapshot after failed startup: %v", readErr)
	}
	if !bytes.Equal(after, mutated) {
		t.Fatal("failed startup modified snapshot file")
	}
	w, openErr := wal.Open(walPath)
	if openErr != nil {
		t.Fatalf("WAL lock not released after snapshot failure: %v", openErr)
	}
	batches, err := w.ReadAll()
	if err != nil || len(batches) == 0 {
		_ = w.Close()
		t.Fatalf("WAL unreadable after snapshot failure: batches=%d err=%v", len(batches), err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close WAL: %v", err)
	}
}

func TestSnapshotFileValidationErrors(t *testing.T) {
	_, _, walBytes, snapBytes, _ := makeSnapshotFixture(t)

	clone := func() []byte { return append([]byte(nil), snapBytes...) }
	corrupt := func(mutate func([]byte) []byte) []byte { return mutate(clone()) }

	cases := []struct {
		name string
		want error
		data func(t *testing.T) []byte
	}{
		{
			name: "crc_corrupted",
			want: ErrSnapshotCRCMismatch,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { b[len(b)-1] ^= 0xff; return b })
			},
		},
		{
			name: "magic_error",
			want: ErrSnapshotInvalidMagic,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { b[0] = 'X'; return b })
			},
		},
		{
			name: "header_version_unsupported",
			want: ErrSnapshotUnsupportedVersion,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { b[4] = SnapshotFormatVersion + 1; return b })
			},
		},
		{
			name: "header_schema_incompatible",
			want: ErrSnapshotUnsupportedSchema,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { b[5] = domain.SchemaVersionV1 + 1; return b })
			},
		},
		{
			name: "payload_version_unsupported",
			want: ErrSnapshotUnsupportedVersion,
			data: func(t *testing.T) []byte {
				return rebuildSnapshotPayloadBytes(t, snapBytes, func(p *snapshotPayload) {
					p.SnapshotVersion = SnapshotFormatVersion + 1
				})
			},
		},
		{
			name: "payload_schema_incompatible",
			want: ErrSnapshotUnsupportedSchema,
			data: func(t *testing.T) []byte {
				return rebuildSnapshotPayloadBytes(t, snapBytes, func(p *snapshotPayload) {
					p.SchemaVersion = domain.SchemaVersionV1 + 1
				})
			},
		},
		{
			name: "file_truncated_one_byte",
			want: ErrSnapshotInvalidLength,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { return b[:len(b)-1] })
			},
		},
		{
			name: "file_trailing_byte",
			want: ErrSnapshotInvalidLength,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { return append(b, 0) })
			},
		},
		{
			name: "file_shorter_than_header",
			want: ErrSnapshotInvalidLength,
			data: func(t *testing.T) []byte {
				return corrupt(func(b []byte) []byte { return b[:SnapshotHeaderSize-1] })
			},
		},
		{
			name: "payload_length_too_large",
			want: ErrSnapshotTooLarge,
			data: func(t *testing.T) []byte {
				b := corrupt(func(b []byte) []byte {
					binary.BigEndian.PutUint32(b[8:12], MaxSnapshotPayloadSize+1)
					return b[:SnapshotHeaderSize]
				})
				return b
			},
		},
		{
			name: "invalid_json_payload",
			want: ErrSnapshotInvalidPayload,
			data: func(t *testing.T) []byte {
				rec, err := buildSnapshotRecord([]byte("{invalid json"))
				if err != nil {
					t.Fatalf("buildSnapshotRecord: %v", err)
				}
				return rec
			},
		},
		{
			name: "invalid_state_next_order_id",
			want: ErrSnapshotInvalidState,
			data: func(t *testing.T) []byte {
				return rebuildSnapshotPayloadBytes(t, snapBytes, func(p *snapshotPayload) {
					p.NextOrderID = 0
				})
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mutated := tc.data(t)
			walPath, snapPath := writeSnapshotCase(t, walBytes, mutated)
			assertSnapshotStartupRejected(t, walPath, snapPath, mutated, tc.want)
		})
	}

	t.Run("file_size_exceeds_max", func(t *testing.T) {
		walPath, snapPath := writeSnapshotCase(t, walBytes, snapBytes)
		if err := os.Truncate(snapPath, int64(MaxSnapshotFileSize)+1); err != nil {
			t.Fatalf("truncate snapshot: %v", err)
		}
		eng, err := OpenEngine(walPath)
		if err == nil {
			closeTestEngine(t, eng)
			t.Fatal("OpenEngine accepted oversized snapshot file")
		}
		if !errors.Is(err, ErrSnapshotTooLarge) {
			t.Fatalf("OpenEngine error = %v, want %v", err, ErrSnapshotTooLarge)
		}
	})
}

func TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback(t *testing.T) {
	walPathBase, snapPathBase, walBytes, snapBytes, expected := makeSnapshotFixture(t)
	_ = snapPathBase
	walPath, snapPath := writeSnapshotCase(t, walBytes, snapBytes)
	corrupted := append([]byte(nil), snapBytes...)
	corrupted[len(corrupted)-1] ^= 0xff
	if err := os.WriteFile(snapPath, corrupted, 0o600); err != nil {
		t.Fatalf("write corrupted snapshot: %v", err)
	}

	eng, err := OpenEngine(walPath)
	if err == nil {
		closeTestEngine(t, eng)
		t.Fatal("OpenEngine silently ignored corrupted snapshot")
	}
	if !errors.Is(err, ErrSnapshotCRCMismatch) {
		t.Fatalf("OpenEngine error = %v, want %v", err, ErrSnapshotCRCMismatch)
	}
	if eng != nil {
		t.Fatal("engine returned on corrupted snapshot")
	}
	after, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	if !bytes.Equal(after, corrupted) {
		t.Fatal("corrupted snapshot was modified instead of reported")
	}
	if w, openErr := wal.Open(walPath); openErr != nil {
		t.Fatalf("WAL lock not released: %v", openErr)
	} else if err := w.Close(); err != nil {
		t.Fatalf("close WAL: %v", err)
	}

	// Documented recovery strategy: fail fast by default; explicit removal of
	// the corrupt snapshot allows verified full WAL replay.
	if err := os.Remove(snapPath); err != nil {
		t.Fatalf("remove corrupt snapshot: %v", err)
	}
	eng, err = OpenEngine(walPath)
	if err != nil {
		t.Fatalf("full WAL replay after removing corrupt snapshot failed: %v", err)
	}
	defer closeTestEngine(t, eng)
	if state := testSnapshot(t, eng); !reflect.DeepEqual(expected, state) {
		t.Fatal("full WAL replay after snapshot removal mismatch")
	}
	_ = walPathBase
}

func TestSnapshotWALBoundaryFailures(t *testing.T) {
	t.Run("snapshot_wal_sequence_ahead_of_wal", func(t *testing.T) {
		path := testWALPath(t)
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
		testSubmit(t, eng, testLimitCmd(true, "10001", "1"))
		snapshotState := testSnapshot(t, eng)
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot: %v", err)
		}
		snapPath := eng.SnapshotPath()
		closeTestEngine(t, eng)

		records := readRawWALRecords(t, path)
		if len(records) != 2 {
			t.Fatalf("WAL records = %d want 2", len(records))
		}
		if err := os.WriteFile(path, records[0], 0o600); err != nil {
			t.Fatalf("truncate WAL to first record: %v", err)
		}
		beforeSnap, err := os.ReadFile(snapPath)
		if err != nil {
			t.Fatalf("read snapshot: %v", err)
		}

		eng2, err := OpenEngine(path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine accepted snapshot ahead of WAL")
		}
		if !errors.Is(err, ErrSnapshotWALSequenceAhead) {
			t.Fatalf("OpenEngine error = %v, want %v", err, ErrSnapshotWALSequenceAhead)
		}
		if eng2 != nil {
			t.Fatal("engine returned when snapshot ahead of WAL")
		}
		afterSnap, err := os.ReadFile(snapPath)
		if err != nil || !bytes.Equal(beforeSnap, afterSnap) {
			t.Fatal("snapshot modified on ahead-of-WAL failure")
		}
		w, openErr := wal.Open(path)
		if openErr != nil {
			t.Fatalf("WAL lock not released: %v", openErr)
		}
		batches, err := w.ReadAll()
		if err != nil || len(batches) != 1 {
			_ = w.Close()
			t.Fatalf("WAL unreadable after failure: batches=%d err=%v", len(batches), err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
		_ = snapshotState
	})

	t.Run("wal_sequence_gap_after_snapshot", func(t *testing.T) {
		path := testWALPath(t)
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot: %v", err)
		}
		snapPath := eng.SnapshotPath()
		testSubmit(t, eng, testLimitCmd(true, "10001", "1"))
		closeTestEngine(t, eng)
		beforeSnap, _ := os.ReadFile(snapPath)

		// Turn WAL into seq 1 then 3 (valid frames, sequence gap).
		mutateRawRecord(t, path, 1, func(header, payload []byte) ([]byte, []byte) {
			binary.BigEndian.PutUint64(header[8:16], 3)
			payload = replacePayloadField(t, payload, `"walSequence":2`, `"walSequence":3`)
			return header, payload
		})
		eng2, err := OpenEngine(path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine accepted WAL sequence gap after snapshot")
		}
		if !errors.Is(err, wal.ErrSequenceGap) {
			t.Fatalf("OpenEngine error = %v, want %v", err, wal.ErrSequenceGap)
		}
		if eng2 != nil {
			t.Fatal("engine returned on WAL sequence gap")
		}
		afterSnap, _ := os.ReadFile(snapPath)
		if !bytes.Equal(beforeSnap, afterSnap) {
			t.Fatal("snapshot modified on WAL sequence gap")
		}
		if w, openErr := wal.Open(path); openErr == nil {
			_ = w.Close()
		} else if errors.Is(openErr, wal.ErrLocked) {
			t.Fatalf("WAL lock was not released after gap failure: %v", openErr)
		} else if !errors.Is(openErr, wal.ErrSequenceGap) {
			t.Fatalf("unexpected WAL error after gap failure: %v", openErr)
		}
		_ = snapPath
	})

	t.Run("replay_apply_failure_after_snapshot", func(t *testing.T) {
		path := testWALPath(t)
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(true, "10000", "1"))
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot: %v", err)
		}
		snapPath := eng.SnapshotPath()
		testSubmit(t, eng, testLimitCmd(true, "10001", "1"))
		closeTestEngine(t, eng)
		beforeSnap, _ := os.ReadFile(snapPath)

		// Structurally valid WAL record whose payload commandSequence breaks replay.
		mutateRawRecord(t, path, 1, func(header, payload []byte) ([]byte, []byte) {
			payload = replacePayloadField(t, payload, `"commandSequence":2`, `"commandSequence":5`)
			return header, payload
		})
		eng2, err := OpenEngine(path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine accepted WAL replay Apply failure after snapshot")
		}
		if !errors.Is(err, ErrInternalState) || !errors.Is(err, domain.ErrInvalidSequence) {
			t.Fatalf("OpenEngine error = %v, want internal sequence replay failure", err)
		}
		if eng2 != nil {
			t.Fatal("engine returned on replay failure")
		}
		afterSnap, _ := os.ReadFile(snapPath)
		if !bytes.Equal(beforeSnap, afterSnap) {
			t.Fatal("snapshot modified on replay failure")
		}
		if w, openErr := wal.Open(path); openErr != nil {
			t.Fatalf("WAL lock not released after replay failure: %v", openErr)
		} else if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
		_ = snapPath
	})
}

type snapshotShortWriter struct {
	buf bytes.Buffer
	max int
}

func (w *snapshotShortWriter) Write(p []byte) (int, error) {
	if len(p) > w.max {
		p = p[:w.max]
	}
	return w.buf.Write(p)
}

type snapshotZeroWriter struct{}

func (snapshotZeroWriter) Write([]byte) (int, error) { return 0, nil }

type snapshotErrWriter struct{ err error }

func (w snapshotErrWriter) Write([]byte) (int, error) { return 0, w.err }

func TestSnapshotWriteFullHandlesShortWrites(t *testing.T) {
	want := []byte("snapshot-record-full-content-for-short-write-test")
	sw := &snapshotShortWriter{max: 3}
	if err := writeFull(sw, want); err != nil {
		t.Fatalf("writeFull short writer: %v", err)
	}
	if !bytes.Equal(sw.buf.Bytes(), want) {
		t.Fatalf("short writer collected %q want %q", sw.buf.Bytes(), want)
	}
	if err := writeFull(snapshotZeroWriter{}, want); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("zero writer error = %v, want %v", err, io.ErrShortWrite)
	}
	injected := errors.New("injected writer error")
	if err := writeFull(snapshotErrWriter{err: injected}, want); !errors.Is(err, injected) {
		t.Fatalf("error writer error = %v, want %v", err, injected)
	}
}

func TestConcurrentSaveSnapshotSerializedAndNewestWins(t *testing.T) {
	stage236CRunLegacyConcurrentSaveSnapshotDeterministic(t)
}

func TestSnapshotSaveFailureDoesNotAffectCommittedTrades(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	if reply := testSubmit(t, eng, testLimitCmd(false, "10000", "10")); reply.OrderID != 1 {
		t.Fatalf("unexpected ask: %+v", reply)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("initial SaveSnapshot: %v", err)
	}
	snapshotPath := eng.SnapshotPath()
	oldBytes, _ := os.ReadFile(snapshotPath)

	hooks := defaultSnapshotHooks()
	injected := errors.New("injected snapshot failure")
	hooks.writeFile = func(*os.File, []byte) error { return injected }
	eng.snapshotHooks = hooks
	if err := eng.SaveSnapshot(); !errors.Is(err, injected) {
		t.Fatalf("failing SaveSnapshot error = %v, want %v", err, injected)
	}
	if eng.Failure() != nil {
		t.Fatalf("snapshot save failure fail-stopped engine: %v", eng.Failure())
	}
	if after, _ := os.ReadFile(snapshotPath); !bytes.Equal(after, oldBytes) {
		t.Fatal("failed snapshot save destroyed old snapshot")
	}

	// A committed trade after the failed snapshot save must succeed normally.
	reply := testSubmit(t, eng, testMarketCmd(true, "4"))
	if reply.OrderID != 2 || len(reply.Matches) != 1 || reply.Matches[0].ID != 1 ||
		reply.Matches[0].Size != 4 {
		t.Fatalf("trade after snapshot save failure failed: %+v", reply)
	}
	state := testSnapshot(t, eng)
	if len(state.Trades) != 1 || state.Trades[1] == nil ||
		state.Trades[1].Size != testQty(t, "4") ||
		state.Orders[1].Status != domain.StatusPartiallyFilled {
		t.Fatalf("unexpected state after trade following snapshot failure: %+v", state)
	}
	if err := eng.SaveSnapshot(); !errors.Is(err, injected) {
		t.Fatalf("second failing SaveSnapshot error = %v, want %v", err, injected)
	}
	eng.snapshotHooks = defaultSnapshotHooks()
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot after restoring hooks: %v", err)
	}
	loaded, err := loadSnapshot(snapshotPath)
	if err != nil || !reflect.DeepEqual(loaded, state) {
		t.Fatalf("final snapshot mismatch: err=%v loaded=%+v", err, loaded)
	}
	closeTestEngine(t, eng)

	eng = openTestEngine(t, path)
	defer closeTestEngine(t, eng)
	if restored := testSnapshot(t, eng); !reflect.DeepEqual(restored, state) {
		t.Fatal("restart after snapshot failure + trade mismatch")
	}
}

func TestSnapshotSaveAfterCloseReturnsClosed(t *testing.T) {
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	closeTestEngine(t, eng)
	if err := eng.SaveSnapshot(); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("SaveSnapshot after Close = %v, want %v", err, ErrEngineClosed)
	}
}
