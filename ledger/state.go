package ledger

import (
	"errors"
	"fmt"
	"maps"
	"sort"

	"github.com/cloakscn/crypto-exchange/wal"
)

var (
	ErrInvalidState           = errors.New("ledger: invalid state")
	ErrNilState               = errors.New("ledger: nil state")
	ErrInvalidBatch           = errors.New("ledger: invalid batch")
	ErrUnsupportedCommand     = errors.New("ledger: unsupported command")
	ErrUnsupportedEvent       = errors.New("ledger: unsupported event")
	ErrAccountExists          = errors.New("ledger: account already exists")
	ErrAccountNotFound        = errors.New("ledger: account not found")
	ErrAssetExists            = errors.New("ledger: asset already exists")
	ErrAssetNotFound          = errors.New("ledger: asset not found")
	ErrAccountVersionMismatch = errors.New("ledger: account version mismatch")
	ErrInvalidTransition      = errors.New("ledger: invalid state transition")
	ErrInvalidIdempotency     = errors.New("ledger: invalid idempotency")
)

type StateStore struct {
	Accounts                map[uint64]Account
	Assets                  map[string]Asset
	Balances                map[BalanceKey]Balance
	SystemBalances          map[SystemBalanceKey]SystemBalance
	Journals                map[uint64]Journal
	JournalSources          map[JournalSourceKey]uint64
	Credits                 map[uint64]Credit
	Reservations            map[uint64]Reservation
	ReservationEntries      map[ReservationEntryKey]ReservationEntry
	ReservationEntrySources map[ReservationEntrySourceKey]ReservationEntryKey
	Markets                 map[string]MarketBinding
	Orders                  map[uint64]Order
	Trades                  map[uint64]Trade
	Orderbooks              map[string]*Orderbook
	LastPlacementSeq        uint64
	Control                 SystemControl
	Cursors                 Cursors
	IdempotencyIndex        map[IdempotencyKey]IdempotencyRecord
	MaxIdempotencyEntries   uint64
}

type Account struct {
	AccountID            uint64
	Type                 wal.AccountType
	Status               wal.AccountStatus
	Sequence             uint64
	CreatedEventSequence uint64
}

type Asset struct {
	AssetID              string
	Scale                uint8
	Status               wal.AssetStatus
	CreatedEventSequence uint64
}

type BalanceKey struct {
	AccountID uint64
	AssetID   string
}

type Balance struct {
	Available int64
	Reserved  int64
}

type SystemControl struct {
	ControlVersion      uint64
	FundsModeEnabled    bool
	FundsTradingEnabled bool
	ConfigHash          [32]byte
}

func NewStateStore() *StateStore {
	return &StateStore{
		Accounts:                make(map[uint64]Account),
		Assets:                  make(map[string]Asset),
		Balances:                make(map[BalanceKey]Balance),
		SystemBalances:          make(map[SystemBalanceKey]SystemBalance),
		Journals:                make(map[uint64]Journal),
		JournalSources:          make(map[JournalSourceKey]uint64),
		Credits:                 make(map[uint64]Credit),
		Reservations:            make(map[uint64]Reservation),
		ReservationEntries:      make(map[ReservationEntryKey]ReservationEntry),
		ReservationEntrySources: make(map[ReservationEntrySourceKey]ReservationEntryKey),
		Markets:                 make(map[string]MarketBinding),
		Orders:                  make(map[uint64]Order),
		Trades:                  make(map[uint64]Trade),
		Orderbooks:              make(map[string]*Orderbook),
		Cursors:                 NewCursors(),
		IdempotencyIndex:        make(map[IdempotencyKey]IdempotencyRecord),
		MaxIdempotencyEntries:   DefaultMaxIdempotencyEntries,
		Control:                 SystemControl{ConfigHash: MarketsConfigHash(nil)},
	}
}

func (s *StateStore) Clone() *StateStore {
	if s == nil {
		return nil
	}
	out := &StateStore{
		Accounts:                make(map[uint64]Account, len(s.Accounts)),
		Assets:                  make(map[string]Asset, len(s.Assets)),
		Balances:                make(map[BalanceKey]Balance, len(s.Balances)),
		SystemBalances:          make(map[SystemBalanceKey]SystemBalance, len(s.SystemBalances)),
		Journals:                make(map[uint64]Journal, len(s.Journals)),
		JournalSources:          make(map[JournalSourceKey]uint64, len(s.JournalSources)),
		Credits:                 make(map[uint64]Credit, len(s.Credits)),
		Reservations:            make(map[uint64]Reservation, len(s.Reservations)),
		ReservationEntries:      make(map[ReservationEntryKey]ReservationEntry, len(s.ReservationEntries)),
		ReservationEntrySources: make(map[ReservationEntrySourceKey]ReservationEntryKey, len(s.ReservationEntrySources)),
		Markets:                 make(map[string]MarketBinding, len(s.Markets)),
		Orders:                  make(map[uint64]Order, len(s.Orders)),
		Trades:                  make(map[uint64]Trade, len(s.Trades)),
		Orderbooks:              make(map[string]*Orderbook, len(s.Orderbooks)),
		LastPlacementSeq:        s.LastPlacementSeq,
		Control:                 s.Control,
		Cursors:                 s.Cursors,
		IdempotencyIndex:        make(map[IdempotencyKey]IdempotencyRecord, len(s.IdempotencyIndex)),
		MaxIdempotencyEntries:   s.MaxIdempotencyEntries,
	}
	for id, account := range s.Accounts {
		out.Accounts[id] = account
	}
	for id, asset := range s.Assets {
		out.Assets[id] = asset
	}
	for key, balance := range s.Balances {
		out.Balances[key] = balance
	}
	for key, balance := range s.SystemBalances {
		out.SystemBalances[key] = balance
	}
	for id, journal := range s.Journals {
		copied := journal
		copied.Postings = append([]Posting(nil), journal.Postings...)
		out.Journals[id] = copied
	}
	for key, id := range s.JournalSources {
		out.JournalSources[key] = id
	}
	for id, credit := range s.Credits {
		out.Credits[id] = credit
	}
	for id, reservation := range s.Reservations {
		out.Reservations[id] = reservation
	}
	for key, entry := range s.ReservationEntries {
		out.ReservationEntries[key] = entry
	}
	for key, entryKey := range s.ReservationEntrySources {
		out.ReservationEntrySources[key] = entryKey
	}
	for market, binding := range s.Markets {
		out.Markets[market] = binding
	}
	for id, order := range s.Orders {
		out.Orders[id] = order
	}
	for id, trade := range s.Trades {
		copied := trade
		if trade.Settlement != nil {
			settlement := *trade.Settlement
			copied.Settlement = &settlement
		}
		out.Trades[id] = copied
	}
	for market, book := range s.Orderbooks {
		if book == nil {
			out.Orderbooks[market] = nil
			continue
		}
		copied := &Orderbook{Market: book.Market, Bids: make([]PriceLevel, len(book.Bids)), Asks: make([]PriceLevel, len(book.Asks))}
		for i, level := range book.Bids {
			copied.Bids[i] = PriceLevel{Price: level.Price, TotalVolume: level.TotalVolume, OrderIDs: append([]uint64(nil), level.OrderIDs...)}
		}
		for i, level := range book.Asks {
			copied.Asks[i] = PriceLevel{Price: level.Price, TotalVolume: level.TotalVolume, OrderIDs: append([]uint64(nil), level.OrderIDs...)}
		}
		out.Orderbooks[market] = copied
	}
	for key, record := range s.IdempotencyIndex {
		out.IdempotencyIndex[key] = cloneIdempotencyRecord(record)
	}
	return out
}

func (s *StateStore) validateInvariants() error {
	if s == nil {
		return ErrNilState
	}
	if s.Accounts == nil || s.Assets == nil || s.Balances == nil ||
		s.SystemBalances == nil || s.Journals == nil ||
		s.JournalSources == nil || s.Credits == nil ||
		s.Reservations == nil || s.ReservationEntries == nil ||
		s.ReservationEntrySources == nil || s.Markets == nil ||
		s.Orders == nil || s.Trades == nil || s.Orderbooks == nil ||
		s.IdempotencyIndex == nil {
		return fmt.Errorf("%w: nil state map", ErrInvalidState)
	}
	if s.MaxIdempotencyEntries == 0 {
		return fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrInvalidState)
	}
	if s.Control.ConfigHash != MarketsConfigHash(s.Markets) {
		return fmt.Errorf("%w: control config hash does not match markets", ErrInvalidState)
	}
	if err := s.Cursors.ValidateState(s); err != nil {
		return err
	}
	if err := validateIdempotencyIndex(s.IdempotencyIndex, s.MaxIdempotencyEntries); err != nil {
		return err
	}
	for id, account := range s.Accounts {
		if account.AccountID != id {
			return fmt.Errorf("%w: account map key %d != accountId %d", ErrInvalidState, id, account.AccountID)
		}
		if account.AccountID == 0 {
			return fmt.Errorf("%w: zero accountId", ErrInvalidState)
		}
		if !validAccountType(account.Type) {
			return fmt.Errorf("%w: account %d type %q", ErrInvalidState, account.AccountID, account.Type)
		}
		if !validAccountStatus(account.Status) {
			return fmt.Errorf("%w: account %d status %q", ErrInvalidState, account.AccountID, account.Status)
		}
		if account.Sequence == 0 {
			return fmt.Errorf("%w: account %d sequence is zero", ErrInvalidState, account.AccountID)
		}
		if account.CreatedEventSequence == 0 {
			return fmt.Errorf("%w: account %d created event sequence is zero", ErrInvalidState, account.AccountID)
		}
	}
	for id, asset := range s.Assets {
		if asset.AssetID != id {
			return fmt.Errorf("%w: asset map key %q != assetId %q", ErrInvalidState, id, asset.AssetID)
		}
		if !validAssetID(asset.AssetID) {
			return fmt.Errorf("%w: assetId %q", ErrInvalidState, asset.AssetID)
		}
		if asset.Scale > 18 {
			return fmt.Errorf("%w: asset %q scale %d", ErrInvalidState, asset.AssetID, asset.Scale)
		}
		if !validAssetStatus(asset.Status) {
			return fmt.Errorf("%w: asset %q status %q", ErrInvalidState, asset.AssetID, asset.Status)
		}
		if asset.CreatedEventSequence == 0 {
			return fmt.Errorf("%w: asset %q created event sequence is zero", ErrInvalidState, asset.AssetID)
		}
	}
	if s.Control.FundsTradingEnabled && !s.Control.FundsModeEnabled {
		return fmt.Errorf("%w: trading enabled without funds mode", ErrInvalidState)
	}
	if s.Control.ControlVersion == 0 &&
		(s.Control.FundsModeEnabled || s.Control.FundsTradingEnabled) {
		return fmt.Errorf("%w: zero control version with non-zero flags", ErrInvalidState)
	}
	if err := s.validateLedgerInvariants(); err != nil {
		return err
	}
	return nil
}

func (s *StateStore) validateLedgerInvariants() error {
	for id, journal := range s.Journals {
		if journal.JournalID != id {
			return fmt.Errorf("%w: journal map key %d != journalId %d", ErrInvalidState, id, journal.JournalID)
		}
		if err := validateJournalFields(journal); err != nil {
			return fmt.Errorf("%w: journal %d: %v", ErrInvalidState, id, err)
		}
		if s.JournalSources[journalSourceKey(journal)] != id {
			return fmt.Errorf("%w: journal %d source index missing", ErrInvalidState, id)
		}
	}
	if len(s.JournalSources) != len(s.Journals) {
		return fmt.Errorf("%w: journal sources count %d != journals count %d",
			ErrInvalidState, len(s.JournalSources), len(s.Journals))
	}
	for key, id := range s.JournalSources {
		journal, ok := s.Journals[id]
		if !ok {
			return fmt.Errorf("%w: journal source points to missing journal %d", ErrInvalidState, id)
		}
		if journalSourceKey(journal) != key {
			return fmt.Errorf("%w: journal source key mismatch for journal %d", ErrInvalidState, id)
		}
	}

	seenCreditJournals := make(map[uint64]bool, len(s.Credits))
	for id, credit := range s.Credits {
		if credit.CreditID != id {
			return fmt.Errorf("%w: credit map key %d != creditId %d", ErrInvalidState, id, credit.CreditID)
		}
		if credit.CreditID == 0 || credit.AccountID == 0 || credit.JournalID == 0 {
			return fmt.Errorf("%w: credit %d ids must be >=1", ErrInvalidState, id)
		}
		if !validAssetID(credit.AssetID) {
			return fmt.Errorf("%w: credit %d assetId %q", ErrInvalidState, id, credit.AssetID)
		}
		if credit.Amount <= 0 {
			return fmt.Errorf("%w: credit %d amount must be >0", ErrInvalidState, id)
		}
		if credit.SourceType != wal.JournalSimulatedCredit || credit.SourceID == 0 || credit.SourceOrdinal != 1 {
			return fmt.Errorf("%w: credit %d source invalid", ErrInvalidState, id)
		}
		if credit.RequestID == "" || credit.EventSequence == 0 {
			return fmt.Errorf("%w: credit %d request/event sequence invalid", ErrInvalidState, id)
		}
		if seenCreditJournals[credit.JournalID] {
			return fmt.Errorf("%w: duplicate credit for journal %d", ErrInvalidState, credit.JournalID)
		}
		seenCreditJournals[credit.JournalID] = true
		account, ok := s.Accounts[credit.AccountID]
		if !ok || account.Type != wal.AccountUser {
			return fmt.Errorf("%w: credit %d account %d", ErrInvalidState, id, credit.AccountID)
		}
		if _, ok := s.Assets[credit.AssetID]; !ok {
			return fmt.Errorf("%w: credit %d asset %q missing", ErrInvalidState, id, credit.AssetID)
		}
		journal, ok := s.Journals[credit.JournalID]
		if !ok {
			return fmt.Errorf("%w: credit %d journal %d missing", ErrInvalidState, id, credit.JournalID)
		}
		if err := validateSimulatedCreditJournal(journal, credit, s.Accounts); err != nil {
			return fmt.Errorf("%w: credit %d: %v", ErrInvalidState, id, err)
		}
	}
	for id, journal := range s.Journals {
		if journal.SourceType == wal.JournalSimulatedCredit {
			if !seenCreditJournals[id] {
				return fmt.Errorf("%w: simulated credit journal %d missing credit", ErrInvalidState, id)
			}
		} else if seenCreditJournals[id] {
			return fmt.Errorf("%w: non-simulated journal %d has credit", ErrInvalidState, id)
		}
	}
	if err := validateReservationLedger(s); err != nil {
		return err
	}

	journals := make([]Journal, 0, len(s.Journals))
	for _, journal := range s.Journals {
		journals = append(journals, journal)
	}
	sort.Slice(journals, func(i, j int) bool {
		if journals[i].EventSequence != journals[j].EventSequence {
			return journals[i].EventSequence < journals[j].EventSequence
		}
		return journals[i].JournalID < journals[j].JournalID
	})
	expectedUser := make(map[BalanceKey]Balance)
	expectedSystem := make(map[SystemBalanceKey]SystemBalance)
	for _, journal := range journals {
		if err := projectJournal(journal, s.Accounts, s.Assets, expectedUser, expectedSystem); err != nil {
			return fmt.Errorf("%w: journal %d projection: %v", ErrInvalidState, journal.JournalID, err)
		}
	}
	if !maps.Equal(s.Balances, expectedUser) {
		return fmt.Errorf("%w: user balances do not match journals", ErrInvalidState)
	}
	if !maps.Equal(s.SystemBalances, expectedSystem) {
		return fmt.Errorf("%w: system balances do not match journals", ErrInvalidState)
	}
	if err := validateReservedBalance(s.Reservations, s.Balances); err != nil {
		return err
	}
	if err := validateTradingInvariants(s); err != nil {
		return err
	}
	return nil
}

func validAccountType(value wal.AccountType) bool {
	return value == wal.AccountUser || value == wal.AccountSystem
}

func validAccountStatus(value wal.AccountStatus) bool {
	return value == wal.AccountActive || value == wal.AccountFrozen
}

func validAssetStatus(value wal.AssetStatus) bool {
	return value == wal.AssetActive || value == wal.AssetDisabled
}

func validActor(value wal.Actor) bool {
	return value == wal.ActorClient || value == wal.ActorSystem
}

func validAssetID(value string) bool {
	if len(value) == 0 || len(value) > 32 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.' {
			continue
		}
		return false
	}
	return true
}
