package ledger

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/cloakscn/crypto-exchange/wal"
)

var ErrMarket = errors.New("ledger: invalid market")

// ValidAssetID reports whether value is a canonical asset identifier:
// length 1..32 bytes using only A-Z, 0-9, '_', '-', '.'.
// It delegates to the single internal validAssetID implementation used by
// state, apply, and journal validation.
func ValidAssetID(value string) bool { return validAssetID(value) }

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

// buildMarketBindings validates immutable Genesis market bindings
// structurally: at least one market, valid binding structure and unique
// market names. It intentionally does not require Base/Quote assets to exist;
// asset existence and ACTIVE status are runtime checks enforced by
// validateMarketActive on order/reservation/credit apply paths, while
// historical state remains valid against its Genesis binding.
func buildMarketBindings(markets []MarketBinding) (map[string]MarketBinding, error) {
	if len(markets) == 0 {
		return nil, fmt.Errorf("%w: at least one market is required", ErrMarket)
	}
	out := make(map[string]MarketBinding, len(markets))
	for _, binding := range markets {
		if err := validateMarketBindingStructure(binding); err != nil {
			return nil, err
		}
		if _, exists := out[binding.Market]; exists {
			return nil, fmt.Errorf("%w: duplicate market %q", ErrMarket, binding.Market)
		}
		out[binding.Market] = binding
	}
	return out, nil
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
