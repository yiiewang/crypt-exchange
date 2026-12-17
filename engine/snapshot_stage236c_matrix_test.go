package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

func stage236CCancelCmdForMarket(market Market, orderID uint64) Command {
	return Command{
		Type:   CmdCancelOrder,
		Cancel: &CancelOrderArgs{Market: market, OrderID: int64(orderID)},
	}
}

type stage236CC7Fixture struct {
	dir               string
	path              string
	splitSnapshotPath string
	specs             map[Market]domain.MarketSpec
	firstLimitReply   Reply
	firstMarketReply  Reply
	snapshotBytes     []byte
	walBytes          []byte
}

// buildStage236CC7Fixture executes the full multi-market C7-a scenario,
// saving Snapshot@20? No: Snapshot@10 (S=10) and continuing to N=18.
func buildStage236CC7Fixture(t *testing.T) stage236CC7Fixture {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	specs := testSnapshotSpecs()
	eng, err := OpenEngineWithMarketSpecs(path, specs)
	if err != nil {
		t.Fatalf("OpenEngineWithMarketSpecs: %v", err)
	}
	firstLimitCmd := testWithIdem(testLimitCmd(false, "10000", "10"), "c7-ask-low", "c7")
	firstLimitReply := testSubmit(t, eng, firstLimitCmd)  // batch 1, order 1 ask 10000x10
	testSubmit(t, eng, testLimitCmd(false, "10000", "5")) // batch 2, order 2 ask 10000x5
	testSubmit(t, eng, testLimitCmd(false, "10500", "8")) // batch 3, order 3 ask 10500x8
	firstMarketCmd := testWithIdem(testMarketCmd(true, "18"), "c7-market-buy", "c7")
	firstMarketReply := testSubmit(t, eng, firstMarketCmd)                                    // batch 4, order 4; trades 1,2,3
	testSubmit(t, eng, testLimitCmd(true, "9000", "20"))                                      // batch 5, order 5 bid 9000x20
	testSubmit(t, eng, testLimitCmd(true, "9000", "4"))                                       // batch 6, order 6 bid 9000x4
	testSubmit(t, eng, testMarketCmd(false, "7"))                                             // batch 7, order 7; trade 4
	testSubmit(t, eng, testLimitCmd(true, "8500", "6"))                                       // batch 8, order 8 bid 8500x6
	testSubmit(t, eng, testWithIdem(testLimitCmd(false, "11000", "12"), "c7-ask-high", "c7")) // batch 9, order 9
	testSubmit(t, eng, testMarketCmd(true, "5"))                                              // batch 10, order 10; trade 5
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot@10: %v", err)
	}
	snapPath := eng.SnapshotPath()
	snapshotBytes, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot@10: %v", err)
	}
	// Tail batches 11..18 (retry/conflict do not append WAL).
	testSubmit(t, eng, testWithIdem(testCancelCmd(5), "c7-cancel", "c7"))                 // batch 11, cancel partially filled order5
	testSubmit(t, eng, testWithIdem(testLimitCmd(true, "8000", "9"), "c7-bid-low", "c7")) // batch 12, order 11
	retryLimit := testSubmit(t, eng, firstLimitCmd)
	if !retryLimit.IdempotentReplay || retryLimit.OrderID != firstLimitReply.OrderID {
		t.Fatalf("in-fixture idempotent limit retry mismatch: %+v", retryLimit)
	}
	if _, err := eng.Submit(context.Background(), testWithIdem(testLimitCmd(false, "10000", "11"), "c7-ask-low", "c7")); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("in-fixture idempotency conflict error = %v", err)
	}
	btcAsk1 := testWithIdem(limitCmdForMarket(Market("BTC"), false, 110000, 800), "c7-btc-ask-1", "c7")
	testSubmit(t, eng, btcAsk1)                                              // batch 13, order 12
	testSubmit(t, eng, limitCmdForMarket(Market("BTC"), false, 110000, 200)) // batch 14, order 13
	btcBid := testWithIdem(limitCmdForMarket(Market("BTC"), true, 100000, 500), "c7-btc-bid", "c7")
	testSubmit(t, eng, btcBid) // batch 15, order 14
	btcSell := testWithIdem(marketCmdForMarket(Market("BTC"), false, 500), "c7-btc-sell", "c7")
	testSubmit(t, eng, btcSell)                                                            // batch 16, order 15; trade 6
	testSubmit(t, eng, testWithIdem(testLimitCmd(true, "7000", "3"), "c7-tail-bid", "c7")) // batch 17, order 16
	testSubmit(t, eng, testWithIdem(testCancelCmd(11), "c7-cancel-tail", "c7"))            // batch 18, cancel order 11
	closeTestEngine(t, eng)
	walBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	return stage236CC7Fixture{
		dir:               dir,
		path:              path,
		splitSnapshotPath: snapPath,
		specs:             specs,
		firstLimitReply:   firstLimitReply,
		firstMarketReply:  firstMarketReply,
		snapshotBytes:     snapshotBytes,
		walBytes:          walBytes,
	}
}

func TestStage236C7ACompleteMultiMarketStateRestores(t *testing.T) {
	fx := buildStage236CC7Fixture(t)
	batches := readWALBatchesForTest(t, fx.path)
	if len(batches) != 18 {
		t.Fatalf("WAL batches = %d want 18", len(batches))
	}
	for i, batch := range batches {
		if batch.WALSequence != uint64(i+1) || batch.CommandSequence != uint64(i+1) {
			t.Fatalf("batch %d sequences wal=%d command=%d want %d",
				i, batch.WALSequence, batch.CommandSequence, i+1)
		}
	}
	prefix10 := applyWALPrefixForTest(t, fx.specs, batches, 10)
	expected18 := applyWALPrefixForTest(t, fx.specs, batches, 18)
	if err := checkStateGraph(prefix10); err != nil {
		t.Fatalf("prefix10 state graph: %v", err)
	}
	if err := checkStateGraph(expected18); err != nil {
		t.Fatalf("expected18 state graph: %v", err)
	}
	loadedSnapshot := fx.snapshotBytes
	snapBytesOnDisk, err := os.ReadFile(fx.splitSnapshotPath)
	if err != nil {
		t.Fatalf("read snapshot file: %v", err)
	}
	if !bytes.Equal(snapBytesOnDisk, loadedSnapshot) {
		t.Fatal("snapshot file bytes changed after tail commands")
	}
	loaded, err := loadSnapshot(fx.splitSnapshotPath)
	if err != nil {
		t.Fatalf("load Snapshot@10: %v", err)
	}
	if loaded.LastAppliedWALSequence != 10 || loaded.LastAppliedCommandSequence != 10 {
		t.Fatalf("Snapshot@10 cursors mismatch: %+v", loaded)
	}
	assertStateGraph(t, loaded)
	if err := checkStateEqual(prefix10, loaded); err != nil {
		t.Fatalf("Snapshot@10 mismatch vs independent prefix@10: %v", err)
	}

	eng := openTestEngineWithSpecs(t, fx.path, fx.specs)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, expected18, restored)
	assertNoRematch(t, expected18, restored)
	if restored.LastAppliedWALSequence != 18 || restored.LastAppliedCommandSequence != 18 ||
		restored.NextOrderID != 17 || restored.NextTradeID != 7 ||
		len(restored.Orders) != 16 || len(restored.Trades) != 6 {
		t.Fatalf("restored end-state counts/cursors mismatch: %+v", restored)
	}

	// Explicit FIFO and trade evidence.
	asks := restored.Orderbooks["ETH"].Asks
	if len(asks) != 1 || asks[0].Price != testPrice(t, "11000") ||
		len(asks[0].Orders) != 1 || asks[0].Orders[0].OrderID != 9 ||
		asks[0].TotalVolume != testQty(t, "12") {
		t.Fatalf("ETH asks final state mismatch: %+v", asks)
	}
	bids := restored.Orderbooks["ETH"].Bids
	if len(bids) != 3 ||
		bids[0].Price != testPrice(t, "9000") || len(bids[0].Orders) != 1 || bids[0].Orders[0].OrderID != 6 ||
		bids[1].Price != testPrice(t, "8500") || len(bids[1].Orders) != 1 || bids[1].Orders[0].OrderID != 8 ||
		bids[2].Price != testPrice(t, "7000") || len(bids[2].Orders) != 1 || bids[2].Orders[0].OrderID != 16 {
		t.Fatalf("ETH bids final state/FIFO mismatch: %+v", bids)
	}
	btcAsks := restored.Orderbooks["BTC"].Asks
	if len(btcAsks) != 1 || btcAsks[0].Price != 110000 || btcAsks[0].TotalVolume != 1000 ||
		len(btcAsks[0].Orders) != 2 || btcAsks[0].Orders[0].OrderID != 12 || btcAsks[0].Orders[1].OrderID != 13 {
		t.Fatalf("BTC asks final state/FIFO mismatch: %+v", btcAsks)
	}
	if len(restored.Orderbooks["BTC"].Bids) != 0 {
		t.Fatalf("BTC bids should be empty after trade, got %+v", restored.Orderbooks["BTC"].Bids)
	}
	if o := restored.Orders[5]; o == nil || o.Status != domain.StatusCanceled ||
		o.FilledSize != testQty(t, "7") || o.CanceledSize != testQty(t, "13") || o.Limit != nil {
		t.Fatalf("partially-filled-canceled order5 mismatch: %+v", o)
	}
	if o := restored.Orders[3]; o == nil || o.Status != domain.StatusFilled || o.Limit != nil {
		t.Fatalf("multi-level filled maker order3 mismatch: %+v", o)
	}
	wantTrades := []struct {
		id, maker, taker uint64
		price, size      int64
	}{
		{1, 1, 4, int64(testPrice(t, "10000")), int64(testQty(t, "10"))},
		{2, 2, 4, int64(testPrice(t, "10000")), int64(testQty(t, "5"))},
		{3, 3, 4, int64(testPrice(t, "10500")), int64(testQty(t, "3"))},
		{4, 5, 7, int64(testPrice(t, "9000")), int64(testQty(t, "7"))},
		{5, 3, 10, int64(testPrice(t, "10500")), int64(testQty(t, "5"))},
		{6, 14, 15, 100000, 500},
	}
	for _, want := range wantTrades {
		tr := restored.Trades[want.id]
		if tr == nil || tr.MakerOrderID != want.maker || tr.TakerOrderID != want.taker ||
			int64(tr.Price) != want.price || int64(tr.Size) != want.size {
			t.Fatalf("trade %d mismatch: %+v want %+v", want.id, tr, want)
		}
	}

	// Idempotent retries and conflict after restart must preserve responses and WAL bytes.
	rawBefore, err := os.ReadFile(fx.path)
	if err != nil {
		t.Fatalf("read WAL before retry: %v", err)
	}
	retryLimit := testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "c7-ask-low", "c7"))
	if !retryLimit.IdempotentReplay || retryLimit.OrderID != fx.firstLimitReply.OrderID ||
		retryLimit.WALSequence != fx.firstLimitReply.WALSequence {
		t.Fatalf("limit idempotent retry mismatch: got=%+v want=%+v", retryLimit, fx.firstLimitReply)
	}
	retryMarket := testSubmit(t, eng, testWithIdem(testMarketCmd(true, "18"), "c7-market-buy", "c7"))
	if !retryMarket.IdempotentReplay || retryMarket.OrderID != fx.firstMarketReply.OrderID ||
		!reflect.DeepEqual(retryMarket.Matches, fx.firstMarketReply.Matches) {
		t.Fatalf("market idempotent retry mismatch: got=%+v want=%+v", retryMarket, fx.firstMarketReply)
	}
	if _, err := eng.Submit(context.Background(), testWithIdem(testMarketCmd(true, "5"), "c7-market-buy", "c7")); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict error = %v want %v", err, ErrIdempotencyConflict)
	}
	if rawAfter, err := os.ReadFile(fx.path); err != nil || !bytes.Equal(rawAfter, rawBefore) {
		t.Fatalf("retry/conflict appended WAL or failed: err=%v", err)
	}
	if now := snapshotStateForAssertion(t, eng); len(now.Trades) != 6 || now.LastAppliedWALSequence != 18 {
		t.Fatalf("retry/conflict changed restored state: %+v", now)
	}
	// Cancellation idempotency metadata must come from the snapshot/WAL correctly.
	cancelCmd := testWithIdem(testCancelCmd(5), "c7-cancel", "c7")
	cancelRetry := testSubmit(t, eng, cancelCmd)
	if !cancelRetry.IdempotentReplay || cancelRetry.OrderID != 5 {
		t.Fatalf("cancel idempotent retry mismatch: %+v", cancelRetry)
	}
	closeTestEngine(t, eng)
}

// ---------------------------------------------------------------------------
// C8: Snapshot corruption, invariant failures and temporary file boundaries.
// ---------------------------------------------------------------------------

type stage236CC8Fixture struct {
	walBytes  []byte
	snapBytes []byte
}

func makeStage236CC8Fixture(t *testing.T) stage236CC8Fixture {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openTestEngine(t, path)
	testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "c8-limit", "c8-client"))
	testSubmit(t, eng, testLimitCmd(false, "10000", "5"))
	testSubmit(t, eng, testMarketCmd(true, "4"))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	walBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	snapBytes, err := os.ReadFile(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	closeTestEngine(t, eng)
	return stage236CC8Fixture{walBytes: walBytes, snapBytes: snapBytes}
}

func assertStage236CC8Rejected(t *testing.T, walPath, snapPath string, snapBefore, walBefore []byte, want error) {
	t.Helper()
	eng, err := OpenEngine(walPath)
	if err == nil {
		closeTestEngine(t, eng)
		t.Fatal("OpenEngine succeeded with invalid snapshot")
	}
	if eng != nil {
		t.Fatal("OpenEngine returned non-nil engine with invalid snapshot")
	}
	if !errors.Is(err, want) {
		t.Fatalf("OpenEngine error = %v want %v", err, want)
	}
	if after, readErr := os.ReadFile(snapPath); readErr != nil || !bytes.Equal(after, snapBefore) {
		t.Fatalf("snapshot bytes changed on failed startup: err=%v", readErr)
	}
	if after, readErr := os.ReadFile(walPath); readErr != nil || !bytes.Equal(after, walBefore) {
		t.Fatalf("WAL bytes changed on failed startup: err=%v", readErr)
	}
	assertStage236CNoSnapshotTemps(t, filepath.Dir(snapPath), snapPath)
	w, openErr := wal.Open(walPath)
	if openErr != nil {
		t.Fatalf("WAL lock not released after failed startup: %v", openErr)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close WAL after failed startup: %v", err)
	}
}

func TestStage236C8SnapshotCorruptionAndTempBoundaries(t *testing.T) {
	fx := makeStage236CC8Fixture(t)

	t.Run("C8-a_CRC_error", func(t *testing.T) {
		corrupted := append([]byte(nil), fx.snapBytes...)
		corrupted[len(corrupted)-1] ^= 0xff
		walPath, snapPath := writeSnapshotCase(t, fx.walBytes, corrupted)
		assertStage236CC8Rejected(t, walPath, snapPath, corrupted, fx.walBytes, ErrSnapshotCRCMismatch)
	})

	t.Run("C8-b_truncation_and_length", func(t *testing.T) {
		cases := []struct {
			name string
			data func() []byte
			want error
		}{
			{"truncated_one_byte", func() []byte {
				return append([]byte(nil), fx.snapBytes[:len(fx.snapBytes)-1]...)
			}, ErrSnapshotInvalidLength},
			{"shorter_than_header", func() []byte {
				return append([]byte(nil), fx.snapBytes[:SnapshotHeaderSize-1]...)
			}, ErrSnapshotInvalidLength},
			{"trailing_byte", func() []byte {
				return append(append([]byte(nil), fx.snapBytes...), 0)
			}, ErrSnapshotInvalidLength},
			{"payload_length_too_large", func() []byte {
				b := append([]byte(nil), fx.snapBytes[:SnapshotHeaderSize]...)
				binary.BigEndian.PutUint32(b[8:12], MaxSnapshotPayloadSize+1)
				return b
			}, ErrSnapshotTooLarge},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				mutated := tc.data()
				walPath, snapPath := writeSnapshotCase(t, fx.walBytes, mutated)
				assertStage236CC8Rejected(t, walPath, snapPath, mutated, fx.walBytes, tc.want)
			})
		}
	})

	t.Run("C8-c_version_and_schema", func(t *testing.T) {
		cases := []struct {
			name string
			data func() []byte
			want error
		}{
			{"header_snapshot_version", func() []byte {
				b := append([]byte(nil), fx.snapBytes...)
				b[4] = SnapshotFormatVersion + 1
				return b
			}, ErrSnapshotUnsupportedVersion},
			{"header_schema_version", func() []byte {
				b := append([]byte(nil), fx.snapBytes...)
				b[5] = domain.SchemaVersionV1 + 1
				return b
			}, ErrSnapshotUnsupportedSchema},
			{"payload_snapshot_version", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					p.SnapshotVersion = SnapshotFormatVersion + 1
				})
			}, ErrSnapshotUnsupportedVersion},
			{"payload_schema_version", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					p.SchemaVersion = domain.SchemaVersionV1 + 1
				})
			}, ErrSnapshotUnsupportedSchema},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				mutated := tc.data()
				walPath, snapPath := writeSnapshotCase(t, fx.walBytes, mutated)
				assertStage236CC8Rejected(t, walPath, snapPath, mutated, fx.walBytes, tc.want)
			})
		}
	})

	t.Run("C8-d_invariant_and_structural_mutations", func(t *testing.T) {
		cases := []struct {
			name string
			data func() []byte
			want error
		}{
			{"next_order_id_zero", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					p.NextOrderID = 0
				})
			}, ErrSnapshotInvalidState},
			{"limit_total_volume_mismatch", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					for i := range p.Orderbooks {
						if p.Orderbooks[i].Market == "ETH" && len(p.Orderbooks[i].Asks) > 0 {
							p.Orderbooks[i].Asks[0].TotalVolume++
							return
						}
					}
					t.Fatal("fixture has no ETH ask level")
				})
			}, ErrSnapshotInvalidState},
			{"order_filled_size_vs_trade_ledger", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					for i := range p.Orders {
						if p.Orders[i].OrderID == 1 {
							p.Orders[i].FilledSize++
							return
						}
					}
					t.Fatal("fixture has no order 1")
				})
			}, ErrSnapshotInvalidState},
			{"fifo_order_reversed", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					for i := range p.Orderbooks {
						if p.Orderbooks[i].Market == "ETH" && len(p.Orderbooks[i].Asks) > 0 &&
							len(p.Orderbooks[i].Asks[0].OrderIDs) >= 2 {
							ids := p.Orderbooks[i].Asks[0].OrderIDs
							ids[0], ids[1] = ids[1], ids[0]
							return
						}
					}
					t.Fatal("fixture has no FIFO level with two orders")
				})
			}, ErrSnapshotInvalidState},
			{"idempotency_sequence_invalid", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					if len(p.IdempotencyIndex) == 0 {
						t.Fatal("fixture missing idempotency entry")
					}
					p.IdempotencyIndex[0].Result.WALSequence = p.LastAppliedWALSequence + 1
				})
			}, ErrSnapshotInvalidState},
			{"duplicate_order_entity", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					if len(p.Orders) == 0 {
						t.Fatal("fixture missing orders")
					}
					p.Orders = append(p.Orders, p.Orders[0])
				})
			}, ErrSnapshotInvalidPayload},
			{"missing_order_reference", func() []byte {
				return rebuildSnapshotPayloadBytes(t, fx.snapBytes, func(p *snapshotPayload) {
					for i := range p.Orderbooks {
						if p.Orderbooks[i].Market == "ETH" && len(p.Orderbooks[i].Asks) > 0 &&
							len(p.Orderbooks[i].Asks[0].OrderIDs) > 0 {
							p.Orderbooks[i].Asks[0].OrderIDs[0] = 999999
							return
						}
					}
					t.Fatal("fixture has no book order reference")
				})
			}, ErrSnapshotInvalidPayload},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				mutated := tc.data()
				walPath, snapPath := writeSnapshotCase(t, fx.walBytes, mutated)
				assertStage236CC8Rejected(t, walPath, snapPath, mutated, fx.walBytes, tc.want)
			})
		}
	})

	t.Run("C8-e_temp_residue_ignored_and_not_promoted", func(t *testing.T) {
		// 1) corrupt formal + valid temp must fail fast, not load temp.
		t.Run("corrupt_formal_with_valid_temp", func(t *testing.T) {
			corrupted := append([]byte(nil), fx.snapBytes...)
			corrupted[len(corrupted)-1] ^= 0xff
			dir := t.TempDir()
			walPath := filepath.Join(dir, "wal.log")
			snapPath := SnapshotPathForWAL(walPath)
			if err := os.WriteFile(walPath, fx.walBytes, 0o600); err != nil {
				t.Fatalf("write WAL: %v", err)
			}
			if err := os.WriteFile(snapPath, corrupted, 0o600); err != nil {
				t.Fatalf("write corrupt snapshot: %v", err)
			}
			tempPath := snapPath + ".tmp-valid"
			if err := os.WriteFile(tempPath, fx.snapBytes, 0o600); err != nil {
				t.Fatalf("write temp: %v", err)
			}
			eng, err := OpenEngine(walPath)
			if err == nil {
				closeTestEngine(t, eng)
				t.Fatal("OpenEngine loaded valid temp instead of rejecting corrupt formal snapshot")
			}
			if !errors.Is(err, ErrSnapshotCRCMismatch) {
				t.Fatalf("OpenEngine error = %v want %v", err, ErrSnapshotCRCMismatch)
			}
			if after, readErr := os.ReadFile(snapPath); readErr != nil || !bytes.Equal(after, corrupted) {
				t.Fatalf("corrupt formal changed/deleted: err=%v", readErr)
			}
			if after, readErr := os.ReadFile(tempPath); readErr != nil || !bytes.Equal(after, fx.snapBytes) {
				t.Fatalf("temp changed/deleted on error path: err=%v", readErr)
			}
			w, openErr := wal.Open(walPath)
			if openErr != nil {
				t.Fatalf("WAL lock not released: %v", openErr)
			}
			if err := w.Close(); err != nil {
				t.Fatalf("close WAL: %v", err)
			}
		})

		// 2) no formal + valid temp: ignore temp, full WAL replay, no promotion.
		t.Run("no_formal_with_valid_temp", func(t *testing.T) {
			dir := t.TempDir()
			walPath := filepath.Join(dir, "wal.log")
			snapPath := SnapshotPathForWAL(walPath)
			if err := os.WriteFile(walPath, fx.walBytes, 0o600); err != nil {
				t.Fatalf("write WAL: %v", err)
			}
			tempPath := snapPath + ".tmp-valid"
			if err := os.WriteFile(tempPath, fx.snapBytes, 0o600); err != nil {
				t.Fatalf("write temp: %v", err)
			}
			reference := applyWALPrefixForTest(t, defaultMarketSpecs(), readWALBatchesForTest(t, walPath), 3)
			eng := openTestEngine(t, walPath)
			restored := snapshotStateForAssertion(t, eng)
			assertStateGraph(t, restored)
			assertStateEqual(t, reference, restored)
			assertNoRematch(t, reference, restored)
			closeTestEngine(t, eng)
			if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("temp was promoted/formal created: err=%v", err)
			}
			if after, err := os.ReadFile(tempPath); err != nil || !bytes.Equal(after, fx.snapBytes) {
				t.Fatalf("temp bytes changed/deleted: err=%v", err)
			}
		})

		// 3) valid formal@2 + temp: load formal@2 + replay tail, temp untouched.
		t.Run("valid_formal_with_temp", func(t *testing.T) {
			oldFx := setupStage236COldSnapshotAt2WAL3(t)
			newPayload, err := encodeSnapshotPayload(oldFx.currentState)
			if err != nil {
				t.Fatalf("encode new snapshot payload: %v", err)
			}
			newSnapBytes, err := buildSnapshotRecord(newPayload)
			if err != nil {
				t.Fatalf("build new snapshot record: %v", err)
			}
			tempPath := oldFx.snapPath + ".tmp-residual"
			if err := os.WriteFile(tempPath, newSnapBytes, 0o600); err != nil {
				t.Fatalf("write temp: %v", err)
			}
			reference := applyWALPrefixForTest(t, oldFx.specs, readWALBatchesForTest(t, oldFx.path), 3)
			eng := openTestEngine(t, oldFx.path)
			restored := snapshotStateForAssertion(t, eng)
			assertStateGraph(t, restored)
			assertStateEqual(t, reference, restored)
			assertNoRematch(t, reference, restored)
			closeTestEngine(t, eng)
			if after, err := os.ReadFile(oldFx.snapPath); err != nil || !bytes.Equal(after, oldFx.oldSnapBytes) {
				t.Fatalf("formal snapshot@2 changed: err=%v", err)
			}
			if after, err := os.ReadFile(tempPath); err != nil || !bytes.Equal(after, newSnapBytes) {
				t.Fatalf("temp file changed/deleted: err=%v", err)
			}
		})
	})

	t.Run("C8-f_explicit_remove_corrupt_then_full_replay", func(t *testing.T) {
		corrupted := append([]byte(nil), fx.snapBytes...)
		corrupted[len(corrupted)-1] ^= 0xff
		walPath, snapPath := writeSnapshotCase(t, fx.walBytes, corrupted)
		if eng, err := OpenEngine(walPath); err == nil {
			closeTestEngine(t, eng)
			t.Fatal("OpenEngine accepted corrupt snapshot before explicit removal")
		} else if !errors.Is(err, ErrSnapshotCRCMismatch) {
			t.Fatalf("expected CRC failure before explicit removal, got %v", err)
		}
		if after, err := os.ReadFile(snapPath); err != nil || !bytes.Equal(after, corrupted) {
			t.Fatalf("corrupt snapshot changed before removal: err=%v", err)
		}
		if err := os.Remove(snapPath); err != nil {
			t.Fatalf("explicitly remove corrupt snapshot: %v", err)
		}
		batches := readWALBatchesForTest(t, walPath)
		reference := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, len(batches))
		eng := openTestEngine(t, walPath)
		restored := snapshotStateForAssertion(t, eng)
		assertStateGraph(t, restored)
		assertStateEqual(t, reference, restored)
		assertNoRematch(t, reference, restored)
		closeTestEngine(t, eng)
		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("startup recreated snapshot after explicit removal: err=%v", err)
		}
	})
}
