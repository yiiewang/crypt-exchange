package ledger

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"

	"github.com/cloakscn/crypto-exchange/wal"
)

const (
	MaxClientIDLength            = 64
	MaxKeyLength                 = 128
	MaxRequestIDLen              = 128
	DefaultMaxIdempotencyEntries = uint64(1 << 20)
)

var ErrResourceLimit = errors.New("ledger: resource limit exceeded")

type IdempotencyKey struct {
	ClientID string
	Scope    wal.CommandType
	Key      string
}

type IdempotencyRecord struct {
	RequestHash [32]byte
	Result      wal.IdempotencyResult
}

func ValidVisibleASCII(value string, maxLen int) bool {
	if len(value) == 0 || len(value) > maxLen {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x21 || value[i] > 0x7E {
			return false
		}
	}
	return true
}

func ValidateIdempotencyKey(key IdempotencyKey) error {
	if !ValidVisibleASCII(key.ClientID, MaxClientIDLength) {
		return fmt.Errorf("%w: invalid clientId", ErrInvalidIdempotency)
	}
	if !ValidVisibleASCII(key.Key, MaxKeyLength) {
		return fmt.Errorf("%w: invalid idempotency key", ErrInvalidIdempotency)
	}
	if !validCommandType(key.Scope) {
		return fmt.Errorf("%w: invalid scope %q", ErrInvalidIdempotency, key.Scope)
	}
	return nil
}

func validCommandType(value wal.CommandType) bool {
	switch value {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel,
		wal.CommandCreateAccount, wal.CommandChangeAccountStatus,
		wal.CommandCreateAsset, wal.CommandChangeAssetStatus,
		wal.CommandSimulatedCredit, wal.CommandPrepareFundsMode,
		wal.CommandActivateFundsTrading:
		return true
	default:
		return false
	}
}

type requestHashBuilder struct {
	h [32]byte
	b []byte
}

func newRequestHash(command wal.CommandType, clientID, idempotencyKey, requestID string) *requestHashBuilder {
	b := &requestHashBuilder{}
	b.b = append(b.b, "CX3REQHASH1"...)
	b.str(string(command))
	b.str(clientID)
	b.str(idempotencyKey)
	b.str(requestID)
	b.str(string(command))
	return b
}

func (b *requestHashBuilder) str(value string) *requestHashBuilder {
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	b.b = append(b.b, length[:]...)
	b.b = append(b.b, value...)
	return b
}

func (b *requestHashBuilder) u64(value uint64) *requestHashBuilder {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	b.b = append(b.b, buf[:]...)
	return b
}

func (b *requestHashBuilder) i64(value int64) *requestHashBuilder {
	return b.u64(uint64(value))
}

func (b *requestHashBuilder) boolean(value bool) *requestHashBuilder {
	if value {
		b.b = append(b.b, 1)
	} else {
		b.b = append(b.b, 0)
	}
	return b
}

func (b *requestHashBuilder) bytes32(value [32]byte) *requestHashBuilder {
	b.b = append(b.b, value[:]...)
	return b
}

func (b *requestHashBuilder) sum() [32]byte {
	return sha256.Sum256(b.b)
}

// RequestHashMeta is common idempotency identity for RequestHash computation.
type RequestHashMeta struct {
	ClientID       string
	IdempotencyKey string
	RequestID      string
}

func PlaceLimitRequestHash(meta RequestHashMeta, market string, accountID uint64, side wal.Side, price, quantity int64, clientOrderID string) [32]byte {
	b := newRequestHash(wal.CommandPlaceLimit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(market).u64(accountID).str(string(side)).i64(price).i64(quantity).str(clientOrderID)
	return b.sum()
}

func PlaceMarketRequestHash(meta RequestHashMeta, market string, accountID uint64, side wal.Side, quantity int64, clientOrderID string) [32]byte {
	b := newRequestHash(wal.CommandPlaceMarket, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(market).u64(accountID).str(string(side)).i64(quantity).str(clientOrderID)
	return b.sum()
}

func CancelRequestHash(meta RequestHashMeta, market string, accountID, orderID uint64) [32]byte {
	b := newRequestHash(wal.CommandCancel, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(market).u64(accountID).u64(orderID)
	return b.sum()
}

func CreateAccountRequestHash(meta RequestHashMeta, accountID uint64, accountType wal.AccountType) [32]byte {
	b := newRequestHash(wal.CommandCreateAccount, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.u64(accountID).str(string(accountType))
	return b.sum()
}

func ChangeAccountStatusRequestHash(meta RequestHashMeta, accountID uint64, expectedStatus, newStatus string, reason string, actor wal.Actor) [32]byte {
	b := newRequestHash(wal.CommandChangeAccountStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.u64(accountID).str(expectedStatus).str(newStatus).str(reason).str(string(actor))
	return b.sum()
}

func CreateAssetRequestHash(meta RequestHashMeta, assetID string, scale uint8) [32]byte {
	b := newRequestHash(wal.CommandCreateAsset, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(assetID).u64(uint64(scale))
	return b.sum()
}

func ChangeAssetStatusRequestHash(meta RequestHashMeta, assetID string, expectedStatus, newStatus, reason string) [32]byte {
	b := newRequestHash(wal.CommandChangeAssetStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(assetID).str(expectedStatus).str(newStatus).str(reason)
	return b.sum()
}

func SimulatedCreditRequestHash(meta RequestHashMeta, accountID uint64, assetID string, amount int64) [32]byte {
	b := newRequestHash(wal.CommandSimulatedCredit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.u64(accountID).str(assetID).i64(amount)
	return b.sum()
}

func PrepareFundsModeRequestHash(meta RequestHashMeta, reason string, actor wal.Actor) [32]byte {
	b := newRequestHash(wal.CommandPrepareFundsMode, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(reason).str(string(actor))
	return b.sum()
}

func ActivateFundsTradingRequestHash(meta RequestHashMeta, reason string, actor wal.Actor) [32]byte {
	b := newRequestHash(wal.CommandActivateFundsTrading, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	b.str(reason).str(string(actor))
	return b.sum()
}

func MarketsConfigHash(markets map[string]MarketBinding) [32]byte {
	names := make([]string, 0, len(markets))
	for name := range markets {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	h.Write([]byte("CX3MARKETS1"))
	var count [4]byte
	binary.BigEndian.PutUint32(count[:], uint32(len(names)))
	h.Write(count[:])
	for _, name := range names {
		hash := markets[name].ConfigHash()
		h.Write(hash[:])
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// NewGenesisState constructs an empty Genesis state with immutable market
// bindings, empty orderbooks, zero cursors and the markets config hash.
// markets must be non-empty and structurally valid, and maxIdempotencyEntries
// must be >=1. This is the only public constructor for markets: Genesis
// configuration is immutable and cannot be added to or modified after publish.
func NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64) (*StateStore, error) {
	if maxIdempotencyEntries == 0 {
		return nil, fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrInvalidIdempotency)
	}
	marketMap, err := buildMarketBindings(markets)
	if err != nil {
		return nil, err
	}
	state := NewStateStore()
	state.MaxIdempotencyEntries = maxIdempotencyEntries
	state.Markets = marketMap
	state.Orderbooks = make(map[string]*Orderbook, len(marketMap))
	for name := range marketMap {
		state.Orderbooks[name] = &Orderbook{Market: name, Bids: []PriceLevel{}, Asks: []PriceLevel{}}
	}
	state.Control.ConfigHash = MarketsConfigHash(state.Markets)
	if err := state.Cursors.ValidateState(state); err != nil {
		return nil, err
	}
	if err := state.validateInvariants(); err != nil {
		return nil, err
	}
	return state, nil
}

func validateMarketBindingStructure(binding MarketBinding) error {
	if binding.Market == "" {
		return fmt.Errorf("%w: empty market", ErrMarket)
	}
	if !validAssetID(binding.BaseAssetID) || !validAssetID(binding.QuoteAssetID) {
		return fmt.Errorf("%w: market %q asset ids", ErrMarket, binding.Market)
	}
	if binding.BaseAssetID == binding.QuoteAssetID {
		return fmt.Errorf("%w: market %q base and quote assets identical", ErrMarket, binding.Market)
	}
	if binding.PriceScale <= 0 || binding.QtyScale <= 0 || binding.TickSize <= 0 || binding.LotSize <= 0 {
		return fmt.Errorf("%w: market %q precision must be positive", ErrMarket, binding.Market)
	}
	return nil
}

// ValidateMarketsConfig checks that every market binding matches the expected
// Genesis configuration and that control hash matches.
func ValidateMarketsConfig(markets map[string]MarketBinding, expected map[string]MarketBinding) error {
	expectedHash := MarketsConfigHash(expected)
	if len(markets) != len(expected) {
		return fmt.Errorf("%w: market count mismatch", ErrMarket)
	}
	for name, binding := range expected {
		got, ok := markets[name]
		if !ok || got != binding {
			return fmt.Errorf("%w: market %q configuration mismatch", ErrMarket, name)
		}
		if got.ConfigHash() != binding.ConfigHash() {
			return fmt.Errorf("%w: market %q config hash mismatch", ErrMarket, name)
		}
	}
	if MarketsConfigHash(markets) != expectedHash {
		return fmt.Errorf("%w: markets config hash mismatch", ErrMarket)
	}
	return nil
}

func validateIdempotencyIndex(index map[IdempotencyKey]IdempotencyRecord, limit uint64) error {
	if index == nil {
		return fmt.Errorf("%w: idempotency index is nil", ErrInvalidState)
	}
	if limit == 0 {
		return fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrInvalidState)
	}
	if uint64(len(index)) > limit {
		return fmt.Errorf("%w: idempotency index has %d entries, limit %d", ErrInvalidState, len(index), limit)
	}
	for key, record := range index {
		if err := ValidateIdempotencyKey(key); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
		if err := validateIdempotencyRecordRecord(key, record); err != nil {
			return err
		}
	}
	return nil
}

func validateIdempotencyRecordRecord(key IdempotencyKey, record IdempotencyRecord) error {
	result := record.Result
	if record.RequestHash != result.RequestHash {
		return fmt.Errorf("%w: record requestHash mismatch", ErrInvalidState)
	}
	if result.ClientID != key.ClientID || result.Scope != key.Scope || result.Key != key.Key {
		return fmt.Errorf("%w: record key mismatch", ErrInvalidState)
	}
	if err := validateIdempotencyResultFields(result, key.Scope, result.WALSequence, result.CommandSequence); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidState, err)
	}
	return nil
}

func validateIdempotencyResultFields(result wal.IdempotencyResult, command wal.CommandType, walSequence, commandSequence uint64) error {
	if !ValidVisibleASCII(result.ClientID, MaxClientIDLength) {
		return fmt.Errorf("%w: clientId invalid", ErrInvalidIdempotency)
	}
	if !ValidVisibleASCII(result.Key, MaxKeyLength) {
		return fmt.Errorf("%w: key invalid", ErrInvalidIdempotency)
	}
	if result.Scope != command || !validCommandType(result.Scope) {
		return fmt.Errorf("%w: scope %q does not match command %q", ErrInvalidIdempotency, result.Scope, command)
	}
	if result.RequestHash == ([32]byte{}) {
		return fmt.Errorf("%w: requestHash must be non-zero", ErrInvalidIdempotency)
	}
	if result.ExecutionStatus != wal.ExecutionSucceeded && result.ExecutionStatus != wal.ExecutionRejected {
		return fmt.Errorf("%w: executionStatus %q", ErrInvalidIdempotency, result.ExecutionStatus)
	}
	if result.OriginalResponseSummary.Outcome == "" {
		return fmt.Errorf("%w: originalResponseSummary outcome empty", ErrInvalidIdempotency)
	}
	if result.WALSequence == 0 || result.WALSequence != walSequence {
		return fmt.Errorf("%w: walSequence mismatch", ErrInvalidIdempotency)
	}
	if result.CommandSequence == 0 || result.CommandSequence != commandSequence {
		return fmt.Errorf("%w: commandSequence mismatch", ErrInvalidIdempotency)
	}
	if result.EventSequenceStart == 0 || result.EventSequenceEnd < result.EventSequenceStart {
		return fmt.Errorf("%w: event sequence range invalid", ErrInvalidIdempotency)
	}
	if result.CreatedAt < 0 {
		return fmt.Errorf("%w: createdAt negative", ErrInvalidIdempotency)
	}
	if result.ExpiresAt != nil {
		return fmt.Errorf("%w: expiresAt must be null", ErrInvalidIdempotency)
	}
	if result.RetentionPolicy != wal.RetentionPolicyPermanent {
		return fmt.Errorf("%w: retentionPolicy %q", ErrInvalidIdempotency, result.RetentionPolicy)
	}
	wantKind, ok := resultKindForCommand(command)
	if !ok || result.ResultKind != wantKind {
		return fmt.Errorf("%w: resultKind %q for command %q", ErrInvalidIdempotency, result.ResultKind, command)
	}
	switch wantKind {
	case wal.ResultOrder:
		if result.OrderID == nil || *result.OrderID == 0 {
			return fmt.Errorf("%w: orderId missing", ErrInvalidIdempotency)
		}
		if result.MatchesSummary == nil || *result.MatchesSummary == nil {
			return fmt.Errorf("%w: matchesSummary missing", ErrInvalidIdempotency)
		}
		if result.ManagementResult != nil {
			return fmt.Errorf("%w: managementResult must be absent for ORDER", ErrInvalidIdempotency)
		}
		for _, match := range *result.MatchesSummary {
			if match.MakerOrderID == 0 || match.Price <= 0 || match.Size <= 0 {
				return fmt.Errorf("%w: matchesSummary entry invalid", ErrInvalidIdempotency)
			}
		}
	default:
		if result.OrderID != nil || result.MatchesSummary != nil {
			return fmt.Errorf("%w: order fields must be absent for %q", ErrInvalidIdempotency, wantKind)
		}
		if result.ManagementResult == nil {
			return fmt.Errorf("%w: managementResult missing for %q", ErrInvalidIdempotency, wantKind)
		}
		if err := validateManagementResultFields(wantKind, result.ManagementResult); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidIdempotency, err)
		}
	}
	return nil
}

func resultKindForCommand(command wal.CommandType) (wal.ResultKind, bool) {
	switch command {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel:
		return wal.ResultOrder, true
	case wal.CommandCreateAccount:
		return wal.ResultAccountCreated, true
	case wal.CommandChangeAccountStatus:
		return wal.ResultAccountStatusChanged, true
	case wal.CommandCreateAsset:
		return wal.ResultAssetCreated, true
	case wal.CommandChangeAssetStatus:
		return wal.ResultAssetStatusChanged, true
	case wal.CommandSimulatedCredit:
		return wal.ResultCreditApplied, true
	case wal.CommandPrepareFundsMode:
		return wal.ResultFundsModePrepared, true
	case wal.CommandActivateFundsTrading:
		return wal.ResultFundsTradingActivated, true
	default:
		return "", false
	}
}

func validateManagementResultFields(kind wal.ResultKind, m *wal.ManagementResult) error {
	if m == nil {
		return fmt.Errorf("managementResult missing")
	}
	expect := func(want bool, name string) error {
		if want {
			return nil
		}
		return fmt.Errorf("managementResult.%s must be absent for %q", name, kind)
	}
	switch kind {
	case wal.ResultAccountCreated:
		if m.AccountID == nil || m.AccountType == nil {
			return fmt.Errorf("accountId/accountType missing")
		}
		if m.PreviousStatus != nil {
			return expect(false, "previousStatus")
		}
		if m.NewStatus != nil {
			return expect(false, "newStatus")
		}
		if m.AssetID != nil || m.Scale != nil || m.CreditID != nil || m.JournalID != nil || m.Amount != nil ||
			m.ControlVersion != nil || m.ConfigHash != nil || m.FundsModeEnabled != nil || m.FundsTradingEnabled != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
	case wal.ResultAccountStatusChanged:
		if m.AccountID == nil || m.PreviousStatus == nil || m.NewStatus == nil {
			return fmt.Errorf("accountId/previousStatus/newStatus missing")
		}
		if m.AccountType != nil || m.AssetID != nil || m.Scale != nil || m.CreditID != nil || m.JournalID != nil ||
			m.Amount != nil || m.ControlVersion != nil || m.ConfigHash != nil || m.FundsModeEnabled != nil || m.FundsTradingEnabled != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
	case wal.ResultAssetCreated:
		if m.AssetID == nil || m.Scale == nil {
			return fmt.Errorf("assetId/scale missing")
		}
		if m.AccountID != nil || m.AccountType != nil || m.PreviousStatus != nil || m.NewStatus != nil ||
			m.CreditID != nil || m.JournalID != nil || m.Amount != nil || m.ControlVersion != nil ||
			m.ConfigHash != nil || m.FundsModeEnabled != nil || m.FundsTradingEnabled != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
	case wal.ResultAssetStatusChanged:
		if m.AssetID == nil || m.PreviousStatus == nil || m.NewStatus == nil {
			return fmt.Errorf("assetId/previousStatus/newStatus missing")
		}
		if m.AccountID != nil || m.AccountType != nil || m.Scale != nil || m.CreditID != nil || m.JournalID != nil ||
			m.Amount != nil || m.ControlVersion != nil || m.ConfigHash != nil || m.FundsModeEnabled != nil || m.FundsTradingEnabled != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
	case wal.ResultCreditApplied:
		if m.CreditID == nil || m.JournalID == nil || m.AccountID == nil || m.AssetID == nil || m.Amount == nil {
			return fmt.Errorf("credit result fields missing")
		}
		if m.AccountType != nil || m.PreviousStatus != nil || m.NewStatus != nil || m.Scale != nil ||
			m.ControlVersion != nil || m.ConfigHash != nil || m.FundsModeEnabled != nil || m.FundsTradingEnabled != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
	case wal.ResultFundsModePrepared, wal.ResultFundsTradingActivated:
		if m.ControlVersion == nil || m.ConfigHash == nil || m.FundsModeEnabled == nil || m.FundsTradingEnabled == nil {
			return fmt.Errorf("funds mode result fields missing")
		}
		if m.AccountID != nil || m.AccountType != nil || m.PreviousStatus != nil || m.NewStatus != nil ||
			m.AssetID != nil || m.Scale != nil || m.CreditID != nil || m.JournalID != nil || m.Amount != nil {
			return fmt.Errorf("unexpected managementResult fields for %q", kind)
		}
		if !*m.FundsModeEnabled {
			return fmt.Errorf("fundsModeEnabled must be true")
		}
		if kind == wal.ResultFundsModePrepared && *m.FundsTradingEnabled {
			return fmt.Errorf("fundsTradingEnabled must be false for FUNDS_MODE_PREPARED")
		}
		if kind == wal.ResultFundsTradingActivated && !*m.FundsTradingEnabled {
			return fmt.Errorf("fundsTradingEnabled must be true for FUNDS_TRADING_ACTIVATED")
		}
	default:
		return fmt.Errorf("unknown resultKind %q", kind)
	}
	return nil
}
