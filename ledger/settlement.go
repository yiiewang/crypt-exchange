package ledger

import (
	"fmt"
	"math/big"

	"github.com/cloakscn/crypto-exchange/wal"
)

type Trade struct {
	TradeID              uint64
	Market               string
	TakerOrderID         uint64
	MakerOrderID         uint64
	Price                int64
	Quantity             int64
	TakerSide            wal.Side
	MakerSide            wal.Side
	EventSequence        uint64
	CommandSequence      uint64
	TakerRemainingBefore int64
	TakerRemainingAfter  int64
	MakerRemainingBefore int64
	MakerRemainingAfter  int64
	Settlement           *TradeSettlement
}

type TradeSettlement struct {
	TradeID             uint64
	SettlementGroupID   uint64
	BuyerAccountID      uint64
	SellerAccountID     uint64
	BuyerReservationID  uint64
	SellerReservationID uint64
	BaseAssetID         string
	QuoteAssetID        string
	BaseAmount          int64
	QuoteAmount         int64
	BuyerConsumedQuote  int64
	BuyerReleasedQuote  int64
	SellerConsumedBase  int64
	SellerBaseReleased  int64
	QuoteJournalID      uint64
	BaseJournalID       uint64
}

func calcF(price, qty, quoteScale, priceScale, qtyScale int64) (int64, error) {
	if price <= 0 || qty < 0 || quoteScale <= 0 || priceScale <= 0 || qtyScale <= 0 {
		return 0, fmt.Errorf("%w: invalid F inputs", ErrInvalidOrder)
	}
	if qty == 0 {
		return 0, nil
	}
	numerator := big.NewInt(price)
	numerator.Mul(numerator, big.NewInt(qty))
	numerator.Mul(numerator, big.NewInt(quoteScale))
	denominator := big.NewInt(priceScale)
	denominator.Mul(denominator, big.NewInt(qtyScale))
	quotient := new(big.Int)
	quotient.Quo(numerator, denominator)
	if !quotient.IsInt64() {
		return 0, fmt.Errorf("%w: F overflow", ErrInvalidOrder)
	}
	return quotient.Int64(), nil
}

func quoteAmount(binding MarketBinding, quoteAsset Asset, price, qty int64) (int64, error) {
	return calcF(price, qty, quoteScaleFor(quoteAsset), binding.PriceScale, binding.QtyScale)
}

func journalPostingsMatch(journal Journal, expected []Posting) bool {
	if len(journal.Postings) != len(expected) {
		return false
	}
	counts := make(map[Posting]int, len(expected))
	for _, p := range expected {
		counts[p]++
	}
	for _, p := range journal.Postings {
		if counts[p] == 0 {
			return false
		}
		counts[p]--
	}
	return true
}

func validateTradeSettlementRecord(state *StateStore, trade Trade) error {
	if trade.TradeID == 0 || trade.TakerOrderID == 0 || trade.MakerOrderID == 0 ||
		trade.TakerOrderID == trade.MakerOrderID || trade.Price <= 0 || trade.Quantity <= 0 ||
		trade.EventSequence == 0 || trade.CommandSequence == 0 {
		return fmt.Errorf("%w: trade %d fields invalid", ErrInvalidState, trade.TradeID)
	}
	if trade.TakerSide == trade.MakerSide {
		return fmt.Errorf("%w: trade %d sides not opposite", ErrInvalidState, trade.TradeID)
	}
	binding, ok := state.Markets[trade.Market]
	if !ok {
		return fmt.Errorf("%w: trade %d market %q missing", ErrInvalidState, trade.TradeID, trade.Market)
	}
	if err := validatePriceQty(binding, trade.Price, trade.Quantity); err != nil {
		return err
	}
	taker, ok := state.Orders[trade.TakerOrderID]
	if !ok {
		return fmt.Errorf("%w: trade %d taker order missing", ErrInvalidState, trade.TradeID)
	}
	maker, ok := state.Orders[trade.MakerOrderID]
	if !ok {
		return fmt.Errorf("%w: trade %d maker order missing", ErrInvalidState, trade.TradeID)
	}
	if taker.Market != trade.Market || maker.Market != trade.Market {
		return fmt.Errorf("%w: trade %d order market mismatch", ErrInvalidState, trade.TradeID)
	}
	if taker.Side != trade.TakerSide || maker.Side != trade.MakerSide {
		return fmt.Errorf("%w: trade %d order side mismatch", ErrInvalidState, trade.TradeID)
	}
	if taker.AccountID == maker.AccountID {
		return fmt.Errorf("%w: trade %d self trade", ErrInvalidState, trade.TradeID)
	}
	settlement := trade.Settlement
	if settlement == nil {
		return fmt.Errorf("%w: trade %d settlement missing", ErrInvalidState, trade.TradeID)
	}
	var buyer, seller Order
	if trade.TakerSide == wal.SideBid {
		buyer, seller = taker, maker
	} else {
		buyer, seller = maker, taker
	}
	if settlement.TradeID != trade.TradeID || settlement.SettlementGroupID != trade.TradeID ||
		settlement.BuyerAccountID != buyer.AccountID || settlement.SellerAccountID != seller.AccountID ||
		settlement.BuyerReservationID != buyer.ReservationID || settlement.SellerReservationID != seller.ReservationID ||
		settlement.BaseAssetID != binding.BaseAssetID || settlement.QuoteAssetID != binding.QuoteAssetID {
		return fmt.Errorf("%w: trade %d settlement link mismatch", ErrInvalidState, trade.TradeID)
	}
	quoteAsset, ok := state.Assets[binding.QuoteAssetID]
	if !ok {
		return fmt.Errorf("%w: trade %d quote asset missing", ErrInvalidState, trade.TradeID)
	}
	quote, err := quoteAmount(binding, quoteAsset, trade.Price, trade.Quantity)
	if err != nil || quote <= 0 {
		return fmt.Errorf("%w: trade %d quote amount", ErrInvalidState, trade.TradeID)
	}
	if settlement.BaseAmount != trade.Quantity || settlement.QuoteAmount != quote ||
		settlement.SellerConsumedBase != trade.Quantity || settlement.SellerBaseReleased != 0 {
		return fmt.Errorf("%w: trade %d settlement amounts mismatch", ErrInvalidState, trade.TradeID)
	}
	if settlement.BuyerConsumedQuote != quote {
		return fmt.Errorf("%w: trade %d buyer consumed quote mismatch", ErrInvalidState, trade.TradeID)
	}
	var released int64
	if buyer.OrderType == wal.OrderLimit {
		before, after := trade.TakerRemainingBefore, trade.TakerRemainingAfter
		if trade.TakerSide == wal.SideAsk {
			before, after = trade.MakerRemainingBefore, trade.MakerRemainingAfter
		}
		if before < 0 || after < 0 || before-after != trade.Quantity {
			return fmt.Errorf("%w: trade %d buyer remaining before/after invalid", ErrInvalidState, trade.TradeID)
		}
		fBefore, err := calcF(buyer.Price, before, quoteScaleFor(quoteAsset), binding.PriceScale, binding.QtyScale)
		if err != nil {
			return err
		}
		fAfter, err := calcF(buyer.Price, after, quoteScaleFor(quoteAsset), binding.PriceScale, binding.QtyScale)
		if err != nil {
			return err
		}
		if fBefore < fAfter {
			return fmt.Errorf("%w: trade %d negative budget delta", ErrInvalidState, trade.TradeID)
		}
		released = fBefore - fAfter - quote
		if released < 0 {
			return fmt.Errorf("%w: trade %d negative released", ErrInvalidState, trade.TradeID)
		}
	} else if buyer.OrderType == wal.OrderMarket {
		released = 0
	} else {
		return fmt.Errorf("%w: trade %d buyer order type", ErrInvalidState, trade.TradeID)
	}
	if settlement.BuyerReleasedQuote != released {
		return fmt.Errorf("%w: trade %d buyer released quote %d != %d", ErrInvalidState, trade.TradeID, settlement.BuyerReleasedQuote, released)
	}

	quoteJournal, ok := state.Journals[settlement.QuoteJournalID]
	if !ok {
		return fmt.Errorf("%w: trade %d quote journal missing", ErrInvalidState, trade.TradeID)
	}
	if quoteJournal.SourceType != wal.JournalTradeSettlement || quoteJournal.SourceID != trade.TradeID ||
		quoteJournal.SourceOrdinal != 1 || quoteJournal.ReservationID != buyer.ReservationID ||
		quoteJournal.AssetID != binding.QuoteAssetID {
		return fmt.Errorf("%w: trade %d quote journal link mismatch", ErrInvalidState, trade.TradeID)
	}
	if err := validateJournalFields(quoteJournal); err != nil {
		return fmt.Errorf("%w: trade %d quote journal: %v", ErrInvalidState, trade.TradeID, err)
	}
	buyerDebit, ok := checkedAddInt64(settlement.BuyerConsumedQuote, settlement.BuyerReleasedQuote)
	if !ok {
		return fmt.Errorf("%w: trade %d buyer debit overflow", ErrInvalidState, trade.TradeID)
	}
	expectedQuote := []Posting{
		{AccountID: buyer.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.QuoteAssetID, Direction: wal.DirectionDebit, Amount: buyerDebit},
		{AccountID: seller.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: quote},
	}
	if settlement.BuyerReleasedQuote > 0 {
		expectedQuote = append(expectedQuote, Posting{AccountID: buyer.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: settlement.BuyerReleasedQuote})
	}
	if !journalPostingsMatch(quoteJournal, expectedQuote) {
		return fmt.Errorf("%w: trade %d quote journal postings mismatch", ErrInvalidState, trade.TradeID)
	}

	baseJournal, ok := state.Journals[settlement.BaseJournalID]
	if !ok {
		return fmt.Errorf("%w: trade %d base journal missing", ErrInvalidState, trade.TradeID)
	}
	if baseJournal.SourceType != wal.JournalTradeSettlement || baseJournal.SourceID != trade.TradeID ||
		baseJournal.SourceOrdinal != 2 || baseJournal.ReservationID != seller.ReservationID ||
		baseJournal.AssetID != binding.BaseAssetID {
		return fmt.Errorf("%w: trade %d base journal link mismatch", ErrInvalidState, trade.TradeID)
	}
	if err := validateJournalFields(baseJournal); err != nil {
		return fmt.Errorf("%w: trade %d base journal: %v", ErrInvalidState, trade.TradeID, err)
	}
	expectedBase := []Posting{
		{AccountID: seller.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.BaseAssetID, Direction: wal.DirectionDebit, Amount: trade.Quantity},
		{AccountID: buyer.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.BaseAssetID, Direction: wal.DirectionCredit, Amount: trade.Quantity},
	}
	if !journalPostingsMatch(baseJournal, expectedBase) {
		return fmt.Errorf("%w: trade %d base journal postings mismatch", ErrInvalidState, trade.TradeID)
	}
	return nil
}
