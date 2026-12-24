package ledger

import (
	"errors"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestCalcFPrecisionAndFloor(t *testing.T) {
	value, err := calcF(100, 5, 100000000, 100, 100)
	if err != nil || value != 5000000 {
		t.Fatalf("calcF = %d, %v", value, err)
	}
	value, err = calcF(3, 1, 1, 2, 2)
	if err != nil || value != 0 {
		t.Fatalf("floor calcF = %d, %v", value, err)
	}
	value, err = calcF(10, 0, 1, 1, 1)
	if err != nil || value != 0 {
		t.Fatalf("zero qty calcF = %d, %v", value, err)
	}
	if _, err := calcF(-1, 1, 1, 1, 1); err == nil {
		t.Fatal("expected negative price error")
	}
}

func TestJournalPostingsMatch(t *testing.T) {
	postings := []Posting{
		{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "USDT", Direction: wal.DirectionDebit, Amount: 100},
		{AccountID: 2, LedgerAccountCode: wal.LedgerUserReserved, AssetID: "USDT", Direction: wal.DirectionCredit, Amount: 100},
	}
	journal := Journal{Postings: postings}
	if !journalPostingsMatch(journal, postings) {
		t.Fatal("expected postings match")
	}
	bad := append([]Posting(nil), postings...)
	bad[1].AccountID = 3
	if journalPostingsMatch(journal, bad) {
		t.Fatal("expected postings mismatch")
	}
}

// TestStage36SettlementTradeOrderbookCrossInvariant verifies the cross
// invariants among Trade, TradeSettlement, Journals, Orders and Orderbooks:
// positive crossing settlement closes amounts/links and orderbook FIFO/levels,
// and tampering settlement fields, journal links/postings, orderbook entries or
// book membership is rejected by validateInvariants.
func TestStage36SettlementTradeOrderbookCrossInvariant(t *testing.T) {
	state := setupFZScaleZeroFundedState(t)
	maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "cross-maker", "req-maker")
	state = mustApplyForTest(t, state, maker, maker.WALSequence)
	crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "cross-taker", "cross-maker", "req-cross")
	state = mustApplyForTest(t, state, crossing, crossing.WALSequence)

	trade, ok := state.Trades[1]
	if !ok || trade.Settlement == nil {
		t.Fatalf("trade 1 / settlement missing: %+v", trade)
	}
	settlement := trade.Settlement
	buyer := state.Orders[trade.TakerOrderID]
	seller := state.Orders[trade.MakerOrderID]
	if buyer.AccountID != 1 || seller.AccountID != 2 {
		t.Fatalf("unexpected buyer/seller orders: %+v / %+v", buyer, seller)
	}
	if settlement.TradeID != trade.TradeID || settlement.SettlementGroupID != trade.TradeID ||
		settlement.SettlementGroupID != 1 {
		t.Fatalf("settlement ids invalid: %+v trade=%+v", settlement, trade)
	}
	if settlement.BuyerAccountID != buyer.AccountID || settlement.SellerAccountID != seller.AccountID ||
		settlement.BuyerReservationID != buyer.ReservationID || settlement.SellerReservationID != seller.ReservationID {
		t.Fatalf("settlement account/reservation links mismatch: %+v", settlement)
	}
	binding := state.Markets[trade.Market]
	if settlement.BaseAssetID != binding.BaseAssetID || settlement.QuoteAssetID != binding.QuoteAssetID {
		t.Fatalf("settlement assets mismatch: %+v binding=%+v", settlement, binding)
	}
	if settlement.BaseAmount != trade.Quantity || settlement.BaseAmount != 4 ||
		settlement.QuoteAmount != 400 || settlement.BuyerConsumedQuote != 400 ||
		settlement.BuyerReleasedQuote != 0 || settlement.SellerConsumedBase != 4 ||
		settlement.SellerBaseReleased != 0 {
		t.Fatalf("settlement amounts not closed: %+v", settlement)
	}

	quoteJournal, ok := state.Journals[settlement.QuoteJournalID]
	if !ok {
		t.Fatal("quote journal missing")
	}
	if quoteJournal.SourceType != wal.JournalTradeSettlement || quoteJournal.SourceID != trade.TradeID ||
		quoteJournal.SourceOrdinal != 1 || quoteJournal.ReservationID != buyer.ReservationID ||
		quoteJournal.AssetID != binding.QuoteAssetID {
		t.Fatalf("quote journal links mismatch: %+v", quoteJournal)
	}
	if err := validateJournalFields(quoteJournal); err != nil {
		t.Fatalf("quote journal fields: %v", err)
	}
	baseJournal, ok := state.Journals[settlement.BaseJournalID]
	if !ok {
		t.Fatal("base journal missing")
	}
	if baseJournal.SourceType != wal.JournalTradeSettlement || baseJournal.SourceID != trade.TradeID ||
		baseJournal.SourceOrdinal != 2 || baseJournal.ReservationID != seller.ReservationID ||
		baseJournal.AssetID != binding.BaseAssetID {
		t.Fatalf("base journal links mismatch: %+v", baseJournal)
	}
	if err := validateJournalFields(baseJournal); err != nil {
		t.Fatalf("base journal fields: %v", err)
	}
	if err := validateTradeSettlementRecord(state, trade); err != nil {
		t.Fatalf("valid trade settlement record rejected: %v", err)
	}

	// Add a second ask at the same price and a bid, then verify FIFO and levels.
	secondAsk := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 5, "cross-ask-2", "req-ask-2")
	state = mustApplyForTest(t, state, secondAsk, secondAsk.WALSequence)
	bid := makeRestingLimitBatch(t, state, 1, wal.SideBid, 90, 7, "cross-bid", "req-bid")
	state = mustApplyForTest(t, state, bid, bid.WALSequence)

	book := state.Orderbooks["BTCUSDT"]
	if book == nil || len(book.Asks) != 1 || book.Asks[0].Price != 100 ||
		book.Asks[0].TotalVolume != 11 || len(book.Asks[0].OrderIDs) != 2 ||
		book.Asks[0].OrderIDs[0] != 1 || book.Asks[0].OrderIDs[1] != 3 {
		t.Fatalf("asks cross invariant failed: %+v", book)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 90 || book.Bids[0].TotalVolume != 7 ||
		len(book.Bids[0].OrderIDs) != 1 || book.Bids[0].OrderIDs[0] != 4 {
		t.Fatalf("bids cross invariant failed: %+v", book)
	}
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("positive cross invariant state invalid: %v", err)
	}

	mutationCases := []struct {
		name   string
		mutate func(*StateStore)
	}{
		{"trade_settlement_missing", func(s *StateStore) {
			trade := s.Trades[1]
			trade.Settlement = nil
			s.Trades[1] = trade
		}},
		{"settlement_trade_id", func(s *StateStore) { s.Trades[1].Settlement.TradeID = 2 }},
		{"settlement_group_id", func(s *StateStore) { s.Trades[1].Settlement.SettlementGroupID = 2 }},
		{"settlement_buyer_account", func(s *StateStore) { s.Trades[1].Settlement.BuyerAccountID = 3 }},
		{"settlement_seller_account", func(s *StateStore) { s.Trades[1].Settlement.SellerAccountID = 1 }},
		{"settlement_buyer_reservation", func(s *StateStore) { s.Trades[1].Settlement.BuyerReservationID = 1 }},
		{"settlement_seller_reservation", func(s *StateStore) { s.Trades[1].Settlement.SellerReservationID = 2 }},
		{"settlement_base_asset", func(s *StateStore) { s.Trades[1].Settlement.BaseAssetID = "ETH" }},
		{"settlement_quote_asset", func(s *StateStore) { s.Trades[1].Settlement.QuoteAssetID = "ERC" }},
		{"settlement_base_amount", func(s *StateStore) { s.Trades[1].Settlement.BaseAmount = 3 }},
		{"settlement_quote_amount", func(s *StateStore) { s.Trades[1].Settlement.QuoteAmount = 399 }},
		{"settlement_buyer_consumed_quote", func(s *StateStore) { s.Trades[1].Settlement.BuyerConsumedQuote = 399 }},
		{"settlement_buyer_released_quote", func(s *StateStore) { s.Trades[1].Settlement.BuyerReleasedQuote = 1 }},
		{"settlement_seller_consumed_base", func(s *StateStore) { s.Trades[1].Settlement.SellerConsumedBase = 3 }},
		{"settlement_seller_base_released", func(s *StateStore) { s.Trades[1].Settlement.SellerBaseReleased = 1 }},
		{"quote_journal_missing", func(s *StateStore) {
			delete(s.Journals, s.Trades[1].Settlement.QuoteJournalID)
		}},
		{"base_journal_missing", func(s *StateStore) {
			delete(s.Journals, s.Trades[1].Settlement.BaseJournalID)
		}},
		{"quote_journal_posting_amount", func(s *StateStore) {
			id := s.Trades[1].Settlement.QuoteJournalID
			journal := s.Journals[id]
			journal.Postings[0].Amount = 399
			s.Journals[id] = journal
		}},
		{"base_journal_source_ordinal", func(s *StateStore) {
			id := s.Trades[1].Settlement.BaseJournalID
			journal := s.Journals[id]
			journal.SourceOrdinal = 3
			s.Journals[id] = journal
		}},
		{"orderbook_missing_order", func(s *StateStore) {
			book := s.Orderbooks["BTCUSDT"]
			book.Asks[0].OrderIDs = []uint64{3}
			book.Asks[0].TotalVolume = 5
		}},
		{"orderbook_duplicate_order", func(s *StateStore) {
			book := s.Orderbooks["BTCUSDT"]
			book.Asks[0].OrderIDs = append(book.Asks[0].OrderIDs, 1)
		}},
		{"orderbook_wrong_volume", func(s *StateStore) {
			s.Orderbooks["BTCUSDT"].Asks[0].TotalVolume = 10
		}},
		{"orderbook_wrong_fifo", func(s *StateStore) {
			book := s.Orderbooks["BTCUSDT"]
			book.Asks[0].OrderIDs[0], book.Asks[0].OrderIDs[1] = book.Asks[0].OrderIDs[1], book.Asks[0].OrderIDs[0]
		}},
		{"orderbook_missing_bid", func(s *StateStore) {
			s.Orderbooks["BTCUSDT"].Bids = []PriceLevel{}
		}},
		{"orderbook_missing_book", func(s *StateStore) {
			delete(s.Orderbooks, "BTCUSDT")
		}},
		{"orderbook_unknown_market", func(s *StateStore) {
			s.Orderbooks["ETH"] = &Orderbook{Market: "ETH"}
		}},
	}
	for _, tc := range mutationCases {
		t.Run(tc.name, func(t *testing.T) {
			corrupt := state.Clone()
			tc.mutate(corrupt)
			if err := corrupt.validateInvariants(); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("error = %v, want ErrInvalidState", err)
			}
		})
	}
}
