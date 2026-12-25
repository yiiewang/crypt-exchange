package ledger

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func validTestAccount(id uint64, status wal.AccountStatus, sequence uint64) Account {
	return Account{
		AccountID:            id,
		Type:                 wal.AccountUser,
		Status:               status,
		Sequence:             sequence,
		CreatedEventSequence: 1,
	}
}

func validTestAsset(id string) Asset {
	return Asset{
		AssetID:              id,
		Scale:                8,
		Status:               wal.AssetActive,
		CreatedEventSequence: 1,
	}
}

func TestNewStateStoreAndClone(t *testing.T) {
	state := NewStateStore()
	if state.Accounts == nil || state.Assets == nil || state.Balances == nil ||
		state.SystemBalances == nil || state.Journals == nil ||
		state.JournalSources == nil || state.Credits == nil ||
		state.Reservations == nil || state.ReservationEntries == nil ||
		state.ReservationEntrySources == nil || state.Markets == nil ||
		state.Orders == nil || state.Trades == nil || state.Orderbooks == nil {
		t.Fatal("NewStateStore returned nil map")
	}
	if len(state.Accounts) != 0 || len(state.Assets) != 0 || len(state.Balances) != 0 ||
		len(state.SystemBalances) != 0 || len(state.Journals) != 0 ||
		len(state.JournalSources) != 0 || len(state.Credits) != 0 ||
		len(state.Reservations) != 0 || len(state.ReservationEntries) != 0 ||
		len(state.ReservationEntrySources) != 0 || len(state.Markets) != 0 ||
		len(state.Orders) != 0 || len(state.Trades) != 0 || len(state.Orderbooks) != 0 {
		t.Fatal("NewStateStore returned non-empty state")
	}
	if state.Control != (SystemControl{ConfigHash: MarketsConfigHash(nil)}) {
		t.Fatalf("initial control = %+v", state.Control)
	}

	state.Accounts[1] = validTestAccount(1, wal.AccountActive, 1)
	state.Assets["BTC"] = validTestAsset("BTC")
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("valid state invariants: %v", err)
	}

	clone := state.Clone()
	if !reflect.DeepEqual(state, clone) {
		t.Fatalf("clone != original\nstate=%+v\nclone=%+v", state, clone)
	}
	account := clone.Accounts[1]
	account.Status = wal.AccountFrozen
	clone.Accounts[1] = account
	clone.Assets["BTC"] = Asset{AssetID: "BTC", Scale: 2, Status: wal.AssetDisabled, CreatedEventSequence: 1}
	if state.Accounts[1].Status != wal.AccountActive {
		t.Fatal("clone mutation changed original account")
	}
	if state.Assets["BTC"].Scale != 8 {
		t.Fatal("clone mutation changed original asset")
	}
	if (*StateStore)(nil).Clone() != nil {
		t.Fatal("nil clone should return nil")
	}
}

func TestValidateInvariantsRejectsInvalidState(t *testing.T) {
	valid := func() *StateStore {
		s := NewStateStore()
		s.Accounts[1] = validTestAccount(1, wal.AccountActive, 1)
		s.Assets["BTC"] = validTestAsset("BTC")
		s.Control = SystemControl{ControlVersion: 1, FundsModeEnabled: true, ConfigHash: MarketsConfigHash(nil)}
		return s
	}
	cases := []struct {
		name   string
		mutate func(*StateStore)
	}{
		{"nil_accounts", func(s *StateStore) { s.Accounts = nil }},
		{"nil_assets", func(s *StateStore) { s.Assets = nil }},
		{"nil_balances", func(s *StateStore) { s.Balances = nil }},
		{"nil_system_balances", func(s *StateStore) { s.SystemBalances = nil }},
		{"nil_journals", func(s *StateStore) { s.Journals = nil }},
		{"nil_journal_sources", func(s *StateStore) { s.JournalSources = nil }},
		{"nil_credits", func(s *StateStore) { s.Credits = nil }},
		{"nil_reservations", func(s *StateStore) { s.Reservations = nil }},
		{"nil_reservation_entries", func(s *StateStore) { s.ReservationEntries = nil }},
		{"nil_reservation_entry_sources", func(s *StateStore) { s.ReservationEntrySources = nil }},
		{"nil_markets", func(s *StateStore) { s.Markets = nil }},
		{"nil_orders", func(s *StateStore) { s.Orders = nil }},
		{"nil_trades", func(s *StateStore) { s.Trades = nil }},
		{"nil_orderbooks", func(s *StateStore) { s.Orderbooks = nil }},
		{"balance_without_journal", func(s *StateStore) {
			s.Balances[BalanceKey{AccountID: 1, AssetID: "BTC"}] = Balance{Available: 1}
		}},
		{"system_balance_without_journal", func(s *StateStore) {
			s.SystemBalances[SystemBalanceKey{
				AccountID: 1, AssetID: "BTC", LedgerAccountCode: wal.LedgerExternalClearing,
			}] = SystemBalance{DebitTotal: 1}
		}},
		{"account_key_mismatch", func(s *StateStore) { s.Accounts[1] = validTestAccount(2, wal.AccountActive, 1) }},
		{"zero_account_id", func(s *StateStore) { s.Accounts[0] = validTestAccount(0, wal.AccountActive, 1) }},
		{"invalid_account_type", func(s *StateStore) {
			a := s.Accounts[1]
			a.Type = "OTHER"
			s.Accounts[1] = a
		}},
		{"invalid_account_status", func(s *StateStore) {
			a := s.Accounts[1]
			a.Status = "CLOSED"
			s.Accounts[1] = a
		}},
		{"zero_account_sequence", func(s *StateStore) {
			a := s.Accounts[1]
			a.Sequence = 0
			s.Accounts[1] = a
		}},
		{"zero_account_created_seq", func(s *StateStore) {
			a := s.Accounts[1]
			a.CreatedEventSequence = 0
			s.Accounts[1] = a
		}},
		{"asset_key_mismatch", func(s *StateStore) { s.Assets["ETH"] = validTestAsset("BTC") }},
		{"invalid_asset_id", func(s *StateStore) {
			a := s.Assets["BTC"]
			a.AssetID = "btc"
			delete(s.Assets, "BTC")
			s.Assets["btc"] = a
		}},
		{"asset_scale_too_large", func(s *StateStore) {
			a := s.Assets["BTC"]
			a.Scale = 19
			s.Assets["BTC"] = a
		}},
		{"invalid_asset_status", func(s *StateStore) {
			a := s.Assets["BTC"]
			a.Status = "CLOSED"
			s.Assets["BTC"] = a
		}},
		{"zero_asset_created_seq", func(s *StateStore) {
			a := s.Assets["BTC"]
			a.CreatedEventSequence = 0
			s.Assets["BTC"] = a
		}},
		{"invalid_balance_key", func(s *StateStore) {
			s.Balances[BalanceKey{AccountID: 1, AssetID: "btc"}] = Balance{}
		}},
		{"negative_balance", func(s *StateStore) {
			s.Balances[BalanceKey{AccountID: 1, AssetID: "BTC"}] = Balance{Available: -1}
		}},
		{"trading_without_mode", func(s *StateStore) {
			s.Control = SystemControl{FundsTradingEnabled: true, ConfigHash: MarketsConfigHash(nil)}
		}},
		{"zero_version_nonzero_flags", func(s *StateStore) {
			s.Control = SystemControl{FundsModeEnabled: true, ConfigHash: MarketsConfigHash(nil)}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := valid()
			tc.mutate(state)
			if err := state.validateInvariants(); err == nil {
				t.Fatal("expected invariant error")
			}
		})
	}
	if (*StateStore)(nil).validateInvariants() == nil {
		t.Fatal("nil state should fail invariants")
	}
}

func TestValidAssetID(t *testing.T) {
	valid := []string{"A", "BTC", "USDT", "A-Z_0.9", strings.Repeat("A", 32)}
	for _, value := range valid {
		if !validAssetID(value) {
			t.Errorf("validAssetID(%q) = false", value)
		}
	}
	invalid := []string{"", "btc", "BTC/USD", "BTC USD", "БTC", strings.Repeat("A", 33)}
	for _, value := range invalid {
		if validAssetID(value) {
			t.Errorf("validAssetID(%q) = true", value)
		}
	}
}
