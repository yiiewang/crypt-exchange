package ledger

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/cloakscn/crypto-exchange/wal"
)

var ErrMarket = errors.New("ledger: invalid market")

type MarketBinding struct {
	Market       string
	BaseAssetID  string
	QuoteAssetID string
	PriceScale   int64
	QtyScale     int64
	TickSize     int64
	LotSize      int64
}

func (b MarketBinding) ConfigHash() [32]byte {
	h := sha256.New()
	write := func(value string) {
		var length [8]byte
		binary.BigEndian.PutUint64(length[:], uint64(len(value)))
		h.Write(length[:])
		h.Write([]byte(value))
	}
	write(b.Market)
	write(b.BaseAssetID)
	write(b.QuoteAssetID)
	for _, value := range []int64{b.PriceScale, b.QtyScale, b.TickSize, b.LotSize} {
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], uint64(value))
		h.Write(buf[:])
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func validateMarketBinding(binding MarketBinding, assets map[string]Asset) error {
	if binding.Market == "" {
		return fmt.Errorf("%w: empty market", ErrMarket)
	}
	if !validAssetID(binding.BaseAssetID) || !validAssetID(binding.QuoteAssetID) {
		return fmt.Errorf("%w: market %q asset ids", ErrMarket, binding.Market)
	}
	if binding.BaseAssetID == binding.QuoteAssetID {
		return fmt.Errorf("%w: market %q base and quote assets identical", ErrMarket, binding.Market)
	}
	if _, ok := assets[binding.BaseAssetID]; !ok {
		return fmt.Errorf("%w: market %q base asset %q missing", ErrMarket, binding.Market, binding.BaseAssetID)
	}
	if _, ok := assets[binding.QuoteAssetID]; !ok {
		return fmt.Errorf("%w: market %q quote asset %q missing", ErrMarket, binding.Market, binding.QuoteAssetID)
	}
	if binding.PriceScale <= 0 || binding.QtyScale <= 0 || binding.TickSize <= 0 || binding.LotSize <= 0 {
		return fmt.Errorf("%w: market %q precision must be positive", ErrMarket, binding.Market)
	}
	return nil
}

func validateMarketActive(binding MarketBinding, accounts map[uint64]Account, assets map[string]Asset, accountID uint64) error {
	account, ok := accounts[accountID]
	if !ok {
		return fmt.Errorf("%w: %d", ErrAccountNotFound, accountID)
	}
	if account.Type != wal.AccountUser || account.Status != wal.AccountActive {
		return fmt.Errorf("%w: account %d must be ACTIVE USER", ErrInvalidTransition, accountID)
	}
	for _, assetID := range []string{binding.BaseAssetID, binding.QuoteAssetID} {
		asset, ok := assets[assetID]
		if !ok {
			return fmt.Errorf("%w: %q", ErrAssetNotFound, assetID)
		}
		if asset.Status != wal.AssetActive {
			return fmt.Errorf("%w: asset %q is not ACTIVE", ErrInvalidTransition, assetID)
		}
	}
	return nil
}

func quoteScaleFor(quoteAsset Asset) int64 {
	scale := int64(1)
	for i := uint8(0); i < quoteAsset.Scale; i++ {
		scale *= 10
	}
	return scale
}

func validatePriceQty(binding MarketBinding, price, qty int64) error {
	if price <= 0 || price%binding.TickSize != 0 {
		return fmt.Errorf("%w: price %d tick %d", ErrInvalidJournal, price, binding.TickSize)
	}
	if qty <= 0 || qty%binding.LotSize != 0 {
		return fmt.Errorf("%w: quantity %d lot %d", ErrInvalidJournal, qty, binding.LotSize)
	}
	return nil
}

func (s *StateStore) AddMarket(binding MarketBinding) error {
	if s == nil {
		return ErrNilState
	}
	if err := validateMarketBinding(binding, s.Assets); err != nil {
		return err
	}
	if s.Orderbooks == nil {
		s.Orderbooks = make(map[string]*Orderbook)
	}
	if _, exists := s.Markets[binding.Market]; exists {
		return fmt.Errorf("%w: market %q already exists", ErrMarket, binding.Market)
	}
	s.Markets[binding.Market] = binding
	s.Orderbooks[binding.Market] = &Orderbook{Market: binding.Market, Bids: []PriceLevel{}, Asks: []PriceLevel{}}
	return nil
}
