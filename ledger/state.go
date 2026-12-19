package ledger

import (
	"errors"
	"fmt"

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
)

type StateStore struct {
	Accounts map[uint64]Account
	Assets   map[string]Asset
	Balances map[BalanceKey]Balance
	Control  SystemControl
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
		Accounts: make(map[uint64]Account),
		Assets:   make(map[string]Asset),
		Balances: make(map[BalanceKey]Balance),
	}
}

func (s *StateStore) Clone() *StateStore {
	if s == nil {
		return nil
	}
	out := &StateStore{
		Accounts: make(map[uint64]Account, len(s.Accounts)),
		Assets:   make(map[string]Asset, len(s.Assets)),
		Balances: make(map[BalanceKey]Balance, len(s.Balances)),
		Control:  s.Control,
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
	return out
}

func (s *StateStore) validateInvariants() error {
	if s == nil {
		return ErrNilState
	}
	if s.Accounts == nil || s.Assets == nil || s.Balances == nil {
		return fmt.Errorf("%w: nil state map", ErrInvalidState)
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
	for key, balance := range s.Balances {
		if key.AccountID == 0 || !validAssetID(key.AssetID) {
			return fmt.Errorf("%w: invalid balance key %+v", ErrInvalidState, key)
		}
		if balance.Available < 0 || balance.Reserved < 0 {
			return fmt.Errorf("%w: negative balance for account %d asset %q", ErrInvalidState, key.AccountID, key.AssetID)
		}
	}
	if s.Control.FundsTradingEnabled && !s.Control.FundsModeEnabled {
		return fmt.Errorf("%w: trading enabled without funds mode", ErrInvalidState)
	}
	if s.Control.ControlVersion == 0 &&
		(s.Control.FundsModeEnabled || s.Control.FundsTradingEnabled) {
		return fmt.Errorf("%w: zero control version with non-zero flags", ErrInvalidState)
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
