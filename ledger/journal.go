package ledger

import (
	"errors"
	"fmt"
	"math"

	"github.com/cloakscn/crypto-exchange/wal"
)

var (
	ErrInvalidJournal    = errors.New("ledger: invalid journal")
	ErrDuplicateJournal  = errors.New("ledger: journal id already exists")
	ErrDuplicateCredit   = errors.New("ledger: credit id already exists")
	ErrDuplicateSource   = errors.New("ledger: journal source already exists")
	ErrFundsModeDisabled = errors.New("ledger: funds mode disabled")
)

type JournalSourceKey struct {
	SourceType    wal.JournalSourceType
	SourceID      uint64
	SourceOrdinal uint32
}

type Journal struct {
	JournalID       uint64
	SourceType      wal.JournalSourceType
	SourceID        uint64
	SourceOrdinal   uint32
	AssetID         string
	ReservationID   uint64
	Postings        []Posting
	EventSequence   uint64
	CommandSequence uint64
}

type Posting struct {
	AccountID         uint64
	LedgerAccountCode wal.LedgerAccountCode
	AssetID           string
	Direction         wal.Direction
	Amount            int64
}

type Credit struct {
	CreditID      uint64
	AccountID     uint64
	AssetID       string
	Amount        int64
	JournalID     uint64
	SourceType    wal.JournalSourceType
	SourceID      uint64
	SourceOrdinal uint32
	RequestID     string
	EventSequence uint64
}

type SystemBalanceKey struct {
	AccountID         uint64
	AssetID           string
	LedgerAccountCode wal.LedgerAccountCode
}

type SystemBalance struct {
	DebitTotal  int64
	CreditTotal int64
}

func journalSourceKey(journal Journal) JournalSourceKey {
	return JournalSourceKey{
		SourceType:    journal.SourceType,
		SourceID:      journal.SourceID,
		SourceOrdinal: journal.SourceOrdinal,
	}
}

func validLedgerAccountCode(code wal.LedgerAccountCode) bool {
	switch code {
	case wal.LedgerUserAvailable, wal.LedgerUserReserved,
		wal.LedgerExchangeCustody, wal.LedgerExternalClearing:
		return true
	default:
		return false
	}
}

func validDirection(direction wal.Direction) bool {
	return direction == wal.DirectionDebit || direction == wal.DirectionCredit
}

func checkedAddInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

func checkedSubInt64(a, b int64) (int64, bool) {
	if b < 0 && a > math.MaxInt64+b {
		return 0, false
	}
	if b > 0 && a < math.MinInt64+b {
		return 0, false
	}
	return a - b, true
}

func validateJournalFields(journal Journal) error {
	if journal.JournalID == 0 {
		return fmt.Errorf("%w: journalId must be >=1", ErrInvalidJournal)
	}
	if journal.SourceID == 0 {
		return fmt.Errorf("%w: sourceId must be >=1", ErrInvalidJournal)
	}
	if !validAssetID(journal.AssetID) {
		return fmt.Errorf("%w: assetId %q", ErrInvalidJournal, journal.AssetID)
	}
	switch journal.SourceType {
	case wal.JournalSimulatedCredit:
		if journal.SourceOrdinal != 1 {
			return fmt.Errorf("%w: simulated credit sourceOrdinal must be 1", ErrInvalidJournal)
		}
		if journal.ReservationID != 0 {
			return fmt.Errorf("%w: simulated credit reservationId must be 0", ErrInvalidJournal)
		}
	case wal.JournalOrderFunding:
		if journal.SourceOrdinal != 1 {
			return fmt.Errorf("%w: order funding sourceOrdinal must be 1", ErrInvalidJournal)
		}
		if journal.ReservationID == 0 {
			return fmt.Errorf("%w: order funding reservationId must be >=1", ErrInvalidJournal)
		}
	case wal.JournalTradeSettlement, wal.JournalOrderCancellation:
		if journal.SourceOrdinal == 0 {
			return fmt.Errorf("%w: sourceOrdinal must be >=1", ErrInvalidJournal)
		}
		if journal.ReservationID == 0 {
			return fmt.Errorf("%w: reservationId must be >=1", ErrInvalidJournal)
		}
	default:
		return fmt.Errorf("%w: unsupported journal source type %q", ErrInvalidJournal, journal.SourceType)
	}
	if journal.EventSequence == 0 || journal.CommandSequence == 0 {
		return fmt.Errorf("%w: event/command sequence must be >=1", ErrInvalidJournal)
	}
	if len(journal.Postings) == 0 {
		return fmt.Errorf("%w: postings empty", ErrInvalidJournal)
	}
	var debitTotal, creditTotal int64
	for i, posting := range journal.Postings {
		if posting.AccountID == 0 {
			return fmt.Errorf("%w: postings[%d] accountId must be >=1", ErrInvalidJournal, i)
		}
		if !validLedgerAccountCode(posting.LedgerAccountCode) {
			return fmt.Errorf("%w: postings[%d] ledgerAccountCode %q", ErrInvalidJournal, i, posting.LedgerAccountCode)
		}
		if !validAssetID(posting.AssetID) {
			return fmt.Errorf("%w: postings[%d] assetId %q", ErrInvalidJournal, i, posting.AssetID)
		}
		if posting.AssetID != journal.AssetID {
			return fmt.Errorf("%w: postings[%d] assetId %q != journal asset %q", ErrInvalidJournal, i, posting.AssetID, journal.AssetID)
		}
		if !validDirection(posting.Direction) {
			return fmt.Errorf("%w: postings[%d] direction %q", ErrInvalidJournal, i, posting.Direction)
		}
		if posting.Amount <= 0 {
			return fmt.Errorf("%w: postings[%d] amount must be >0", ErrInvalidJournal, i)
		}
		if posting.Direction == wal.DirectionDebit {
			next, ok := checkedAddInt64(debitTotal, posting.Amount)
			if !ok {
				return fmt.Errorf("%w: debit total overflow", ErrInvalidJournal)
			}
			debitTotal = next
		} else {
			next, ok := checkedAddInt64(creditTotal, posting.Amount)
			if !ok {
				return fmt.Errorf("%w: credit total overflow", ErrInvalidJournal)
			}
			creditTotal = next
		}
	}
	if debitTotal != creditTotal {
		return fmt.Errorf("%w: debit total %d != credit total %d", ErrInvalidJournal, debitTotal, creditTotal)
	}
	return nil
}

func projectJournal(journal Journal, accounts map[uint64]Account, assets map[string]Asset,
	userBalances map[BalanceKey]Balance, systemBalances map[SystemBalanceKey]SystemBalance) error {
	for i, posting := range journal.Postings {
		account, ok := accounts[posting.AccountID]
		if !ok {
			return fmt.Errorf("%w: postings[%d] account %d not found", ErrInvalidJournal, i, posting.AccountID)
		}
		if _, ok := assets[posting.AssetID]; !ok {
			return fmt.Errorf("%w: postings[%d] asset %q not found", ErrInvalidJournal, i, posting.AssetID)
		}
		switch posting.LedgerAccountCode {
		case wal.LedgerUserAvailable, wal.LedgerUserReserved:
			if account.Type != wal.AccountUser {
				return fmt.Errorf("%w: postings[%d] %s requires USER account", ErrInvalidJournal, i, posting.LedgerAccountCode)
			}
			key := BalanceKey{AccountID: posting.AccountID, AssetID: posting.AssetID}
			balance := userBalances[key]
			if posting.LedgerAccountCode == wal.LedgerUserAvailable {
				next, ok := projectUserAmount(balance.Available, posting.Direction, posting.Amount)
				if !ok || next < 0 {
					return fmt.Errorf("%w: postings[%d] user available balance invalid", ErrInvalidJournal, i)
				}
				balance.Available = next
			} else {
				next, ok := projectUserAmount(balance.Reserved, posting.Direction, posting.Amount)
				if !ok || next < 0 {
					return fmt.Errorf("%w: postings[%d] user reserved balance invalid", ErrInvalidJournal, i)
				}
				balance.Reserved = next
			}
			userBalances[key] = balance
		case wal.LedgerExchangeCustody, wal.LedgerExternalClearing:
			if account.Type != wal.AccountSystem {
				return fmt.Errorf("%w: postings[%d] %s requires SYSTEM account", ErrInvalidJournal, i, posting.LedgerAccountCode)
			}
			key := SystemBalanceKey{
				AccountID:         posting.AccountID,
				AssetID:           posting.AssetID,
				LedgerAccountCode: posting.LedgerAccountCode,
			}
			balance := systemBalances[key]
			if posting.Direction == wal.DirectionDebit {
				next, ok := checkedAddInt64(balance.DebitTotal, posting.Amount)
				if !ok {
					return fmt.Errorf("%w: postings[%d] system debit total overflow", ErrInvalidJournal, i)
				}
				balance.DebitTotal = next
			} else {
				next, ok := checkedAddInt64(balance.CreditTotal, posting.Amount)
				if !ok {
					return fmt.Errorf("%w: postings[%d] system credit total overflow", ErrInvalidJournal, i)
				}
				balance.CreditTotal = next
			}
			if balance.DebitTotal < balance.CreditTotal {
				return fmt.Errorf("%w: postings[%d] system normal balance negative", ErrInvalidJournal, i)
			}
			systemBalances[key] = balance
		default:
			return fmt.Errorf("%w: postings[%d] ledgerAccountCode %q", ErrInvalidJournal, i, posting.LedgerAccountCode)
		}
	}
	return nil
}

func projectUserAmount(current int64, direction wal.Direction, amount int64) (int64, bool) {
	if direction == wal.DirectionCredit {
		return checkedAddInt64(current, amount)
	}
	return checkedSubInt64(current, amount)
}

func validateSimulatedCreditJournal(journal Journal, credit Credit, accounts map[uint64]Account) error {
	if err := validateJournalFields(journal); err != nil {
		return err
	}
	if journal.SourceType != wal.JournalSimulatedCredit || credit.SourceType != wal.JournalSimulatedCredit {
		return fmt.Errorf("%w: simulated credit journal source", ErrInvalidJournal)
	}
	if journal.JournalID != credit.JournalID ||
		journal.SourceType != credit.SourceType ||
		journal.SourceID != credit.SourceID ||
		journal.SourceOrdinal != credit.SourceOrdinal ||
		journal.AssetID != credit.AssetID {
		return fmt.Errorf("%w: credit %d does not match journal %d", ErrInvalidJournal, credit.CreditID, journal.JournalID)
	}
	if len(journal.Postings) != 2 {
		return fmt.Errorf("%w: simulated credit requires exactly 2 postings", ErrInvalidJournal)
	}
	var debitSeen, creditSeen bool
	for i, posting := range journal.Postings {
		if posting.Amount != credit.Amount {
			return fmt.Errorf("%w: postings[%d] amount %d != credit amount %d", ErrInvalidJournal, i, posting.Amount, credit.Amount)
		}
		account, ok := accounts[posting.AccountID]
		if !ok {
			return fmt.Errorf("%w: postings[%d] account %d not found", ErrInvalidJournal, i, posting.AccountID)
		}
		switch posting.Direction {
		case wal.DirectionDebit:
			if debitSeen {
				return fmt.Errorf("%w: duplicate debit posting", ErrInvalidJournal)
			}
			if posting.LedgerAccountCode != wal.LedgerExternalClearing || account.Type != wal.AccountSystem {
				return fmt.Errorf("%w: simulated credit debit must be SYSTEM EXTERNAL_CLEARING", ErrInvalidJournal)
			}
			debitSeen = true
		case wal.DirectionCredit:
			if creditSeen {
				return fmt.Errorf("%w: duplicate credit posting", ErrInvalidJournal)
			}
			if posting.LedgerAccountCode != wal.LedgerUserAvailable ||
				account.Type != wal.AccountUser || posting.AccountID != credit.AccountID {
				return fmt.Errorf("%w: simulated credit credit must be USER USER_AVAILABLE", ErrInvalidJournal)
			}
			creditSeen = true
		default:
			return fmt.Errorf("%w: invalid posting direction %q", ErrInvalidJournal, posting.Direction)
		}
	}
	if !debitSeen || !creditSeen {
		return fmt.Errorf("%w: simulated credit requires debit and credit postings", ErrInvalidJournal)
	}
	return nil
}
