package ledger

import (
	"errors"
	"fmt"
	"sort"

	"github.com/cloakscn/crypto-exchange/wal"
)

var ErrInvalidReservation = errors.New("ledger: invalid reservation")

const reservationReasonOrderFunding wal.ReservationReason = "ORDER_FUNDING"

type MutationType string

const (
	MutationCreated  MutationType = "CREATED"
	MutationConsumed MutationType = "CONSUMED"
	MutationReleased MutationType = "RELEASED"
)

type Reservation struct {
	ReservationID   uint64
	AccountID       uint64
	OrderID         uint64
	AssetID         string
	InitialAmount   int64
	RemainingAmount int64
	ConsumedAmount  int64
	ReleasedAmount  int64
	Version         uint64
	Status          wal.ReservationStatus
}

type ReservationEntryKey struct {
	ReservationID uint64
	EventSequence uint64
}

type ReservationEntrySourceKey struct {
	ReservationID uint64
	SourceType    wal.ReservationSourceType
	SourceID      uint64
	SourceOrdinal uint32
}

type ReservationEntry struct {
	ReservationID   uint64
	EventSequence   uint64
	CommandSequence uint64
	SourceType      wal.ReservationSourceType
	SourceID        uint64
	SourceOrdinal   uint32
	MutationType    MutationType
	Reason          wal.ReservationReason
	Amount          int64
	RemainingBefore int64
	RemainingAfter  int64
	JournalID       uint64
}

func validReservationSourceType(value wal.ReservationSourceType) bool {
	switch value {
	case wal.ReservationOrderFunding, wal.ReservationTradeSettlement, wal.ReservationOrderCancellation:
		return true
	default:
		return false
	}
}

func validMutationType(value MutationType) bool {
	return value == MutationCreated || value == MutationConsumed || value == MutationReleased
}

func validReservationReason(value wal.ReservationReason) bool {
	switch value {
	case reservationReasonOrderFunding, wal.ReservationReasonOrderCancellation,
		wal.ReservationReasonTradeSettlement, wal.ReservationReasonPriceImprovement:
		return true
	default:
		return false
	}
}

func reservationEntryKey(entry ReservationEntry) ReservationEntryKey {
	return ReservationEntryKey{ReservationID: entry.ReservationID, EventSequence: entry.EventSequence}
}

func reservationEntrySourceKey(entry ReservationEntry) ReservationEntrySourceKey {
	return ReservationEntrySourceKey{
		ReservationID: entry.ReservationID,
		SourceType:    entry.SourceType,
		SourceID:      entry.SourceID,
		SourceOrdinal: entry.SourceOrdinal,
	}
}

func validateReservationRecord(res Reservation, accounts map[uint64]Account, assets map[string]Asset) error {
	if res.ReservationID == 0 || res.AccountID == 0 || res.OrderID == 0 {
		return fmt.Errorf("%w: ids must be >=1", ErrInvalidReservation)
	}
	if !validAssetID(res.AssetID) {
		return fmt.Errorf("%w: reservation %d assetId %q", ErrInvalidReservation, res.ReservationID, res.AssetID)
	}
	account, ok := accounts[res.AccountID]
	if !ok || account.Type != wal.AccountUser {
		return fmt.Errorf("%w: reservation %d account %d must be USER", ErrInvalidReservation, res.ReservationID, res.AccountID)
	}
	if _, ok := assets[res.AssetID]; !ok {
		return fmt.Errorf("%w: reservation %d asset %q missing", ErrInvalidReservation, res.ReservationID, res.AssetID)
	}
	if res.InitialAmount <= 0 || res.RemainingAmount < 0 || res.ConsumedAmount < 0 || res.ReleasedAmount < 0 {
		return fmt.Errorf("%w: reservation %d amounts invalid", ErrInvalidReservation, res.ReservationID)
	}
	sum, ok := checkedAddInt64(res.RemainingAmount, res.ConsumedAmount)
	if !ok {
		return fmt.Errorf("%w: reservation %d amount overflow", ErrInvalidReservation, res.ReservationID)
	}
	sum, ok = checkedAddInt64(sum, res.ReleasedAmount)
	if !ok || sum != res.InitialAmount {
		return fmt.Errorf("%w: reservation %d conservation violated", ErrInvalidReservation, res.ReservationID)
	}
	if res.Version == 0 {
		return fmt.Errorf("%w: reservation %d version is zero", ErrInvalidReservation, res.ReservationID)
	}
	if res.Status != wal.ReservationActive && res.Status != wal.ReservationClosed {
		return fmt.Errorf("%w: reservation %d status %q", ErrInvalidReservation, res.ReservationID, res.Status)
	}
	if res.RemainingAmount > 0 && res.Status != wal.ReservationActive {
		return fmt.Errorf("%w: reservation %d remaining >0 must be ACTIVE", ErrInvalidReservation, res.ReservationID)
	}
	if res.RemainingAmount == 0 && res.Status != wal.ReservationClosed {
		return fmt.Errorf("%w: reservation %d remaining ==0 must be CLOSED", ErrInvalidReservation, res.ReservationID)
	}
	return nil
}

func validateReservationEntryFields(entry ReservationEntry) error {
	if entry.ReservationID == 0 || entry.EventSequence == 0 || entry.CommandSequence == 0 ||
		entry.SourceID == 0 || entry.SourceOrdinal == 0 || entry.JournalID == 0 {
		return fmt.Errorf("%w: entry ids/sequences invalid", ErrInvalidReservation)
	}
	if !validReservationSourceType(entry.SourceType) {
		return fmt.Errorf("%w: entry sourceType %q", ErrInvalidReservation, entry.SourceType)
	}
	if !validMutationType(entry.MutationType) {
		return fmt.Errorf("%w: entry mutationType %q", ErrInvalidReservation, entry.MutationType)
	}
	if !validReservationReason(entry.Reason) {
		return fmt.Errorf("%w: entry reason %q", ErrInvalidReservation, entry.Reason)
	}
	if entry.Amount <= 0 || entry.RemainingBefore < 0 || entry.RemainingAfter < 0 {
		return fmt.Errorf("%w: entry amounts invalid", ErrInvalidReservation)
	}
	switch entry.MutationType {
	case MutationCreated:
		if entry.SourceType != wal.ReservationOrderFunding ||
			entry.Reason != reservationReasonOrderFunding ||
			entry.SourceOrdinal != 1 ||
			entry.RemainingBefore != 0 ||
			entry.RemainingAfter != entry.Amount {
			return fmt.Errorf("%w: CREATED entry invalid", ErrInvalidReservation)
		}
	case MutationConsumed:
		if entry.SourceType != wal.ReservationTradeSettlement ||
			entry.Reason != wal.ReservationReasonTradeSettlement ||
			entry.RemainingBefore < entry.Amount ||
			entry.RemainingAfter != entry.RemainingBefore-entry.Amount {
			return fmt.Errorf("%w: CONSUMED entry invalid", ErrInvalidReservation)
		}
	case MutationReleased:
		if entry.SourceType == wal.ReservationOrderCancellation {
			if entry.Reason != wal.ReservationReasonOrderCancellation {
				return fmt.Errorf("%w: ORDER_CANCELLATION release reason", ErrInvalidReservation)
			}
		} else if entry.SourceType == wal.ReservationTradeSettlement {
			if entry.Reason != wal.ReservationReasonPriceImprovement {
				return fmt.Errorf("%w: TRADE_SETTLEMENT release reason", ErrInvalidReservation)
			}
		} else {
			return fmt.Errorf("%w: RELEASED sourceType %q", ErrInvalidReservation, entry.SourceType)
		}
		if entry.RemainingBefore < entry.Amount || entry.RemainingAfter != entry.RemainingBefore-entry.Amount {
			return fmt.Errorf("%w: RELEASED entry amounts invalid", ErrInvalidReservation)
		}
	}
	return nil
}

func postingMatches(posting Posting, accountID uint64, code wal.LedgerAccountCode,
	direction wal.Direction, assetID string, amount int64) bool {
	return posting.AccountID == accountID &&
		posting.LedgerAccountCode == code &&
		posting.Direction == direction &&
		posting.AssetID == assetID &&
		posting.Amount == amount
}

func validateFundingJournal(journal Journal, reservation Reservation, accounts map[uint64]Account) error {
	if err := validateJournalFields(journal); err != nil {
		return err
	}
	if journal.SourceType != wal.JournalOrderFunding ||
		journal.SourceID != reservation.OrderID ||
		journal.SourceOrdinal != 1 ||
		journal.ReservationID != reservation.ReservationID ||
		journal.AssetID != reservation.AssetID {
		return fmt.Errorf("%w: funding journal source/link mismatch", ErrInvalidReservation)
	}
	if len(journal.Postings) != 2 {
		return fmt.Errorf("%w: funding journal requires exactly 2 postings", ErrInvalidReservation)
	}
	if account, ok := accounts[reservation.AccountID]; !ok || account.Type != wal.AccountUser {
		return fmt.Errorf("%w: funding account %d must be USER", ErrInvalidReservation, reservation.AccountID)
	}
	var availabilityDebit, reservedCredit bool
	for _, posting := range journal.Postings {
		if posting.AccountID != reservation.AccountID || posting.AssetID != reservation.AssetID ||
			posting.Amount != reservation.InitialAmount {
			return fmt.Errorf("%w: funding posting mismatch", ErrInvalidReservation)
		}
		switch {
		case postingMatches(posting, reservation.AccountID, wal.LedgerUserAvailable,
			wal.DirectionDebit, reservation.AssetID, reservation.InitialAmount):
			if availabilityDebit {
				return fmt.Errorf("%w: duplicate funding available debit", ErrInvalidReservation)
			}
			availabilityDebit = true
		case postingMatches(posting, reservation.AccountID, wal.LedgerUserReserved,
			wal.DirectionCredit, reservation.AssetID, reservation.InitialAmount):
			if reservedCredit {
				return fmt.Errorf("%w: duplicate funding reserved credit", ErrInvalidReservation)
			}
			reservedCredit = true
		default:
			return fmt.Errorf("%w: unexpected funding posting", ErrInvalidReservation)
		}
	}
	if !availabilityDebit || !reservedCredit {
		return fmt.Errorf("%w: funding journal posting template", ErrInvalidReservation)
	}
	return nil
}

func validateCancelJournal(journal Journal, reservation Reservation, amount int64, accounts map[uint64]Account) error {
	if err := validateJournalFields(journal); err != nil {
		return err
	}
	if journal.SourceType != wal.JournalOrderCancellation ||
		journal.ReservationID != reservation.ReservationID ||
		journal.AssetID != reservation.AssetID {
		return fmt.Errorf("%w: cancel journal source/link mismatch", ErrInvalidReservation)
	}
	if len(journal.Postings) != 2 {
		return fmt.Errorf("%w: cancel journal requires exactly 2 postings", ErrInvalidReservation)
	}
	if account, ok := accounts[reservation.AccountID]; !ok || account.Type != wal.AccountUser {
		return fmt.Errorf("%w: cancel account %d must be USER", ErrInvalidReservation, reservation.AccountID)
	}
	var reservedDebit, availableCredit bool
	for _, posting := range journal.Postings {
		if posting.AccountID != reservation.AccountID || posting.AssetID != reservation.AssetID ||
			posting.Amount != amount {
			return fmt.Errorf("%w: cancel posting mismatch", ErrInvalidReservation)
		}
		switch {
		case postingMatches(posting, reservation.AccountID, wal.LedgerUserReserved,
			wal.DirectionDebit, reservation.AssetID, amount):
			if reservedDebit {
				return fmt.Errorf("%w: duplicate cancel reserved debit", ErrInvalidReservation)
			}
			reservedDebit = true
		case postingMatches(posting, reservation.AccountID, wal.LedgerUserAvailable,
			wal.DirectionCredit, reservation.AssetID, amount):
			if availableCredit {
				return fmt.Errorf("%w: duplicate cancel available credit", ErrInvalidReservation)
			}
			availableCredit = true
		default:
			return fmt.Errorf("%w: unexpected cancel posting", ErrInvalidReservation)
		}
	}
	if !reservedDebit || !availableCredit {
		return fmt.Errorf("%w: cancel journal posting template", ErrInvalidReservation)
	}
	return nil
}

func validateTradeSettlementPostings(journal Journal, reservation Reservation, amount int64, accounts map[uint64]Account) error {
	return validateTradeSettlementJournalTotal(journal, reservation, amount, accounts)
}

func validateTradeSettlementJournalTotal(journal Journal, reservation Reservation, total int64, accounts map[uint64]Account) error {
	if total <= 0 {
		return fmt.Errorf("%w: trade settlement reserved total must be >0", ErrInvalidReservation)
	}
	if err := validateJournalFields(journal); err != nil {
		return err
	}
	if journal.SourceType != wal.JournalTradeSettlement ||
		journal.ReservationID != reservation.ReservationID ||
		journal.AssetID != reservation.AssetID {
		return fmt.Errorf("%w: trade settlement journal source/link mismatch", ErrInvalidReservation)
	}
	if account, ok := accounts[reservation.AccountID]; !ok || account.Type != wal.AccountUser {
		return fmt.Errorf("%w: trade settlement account %d must be USER", ErrInvalidReservation, reservation.AccountID)
	}
	var matched int
	for _, posting := range journal.Postings {
		if postingMatches(posting, reservation.AccountID, wal.LedgerUserReserved,
			wal.DirectionDebit, reservation.AssetID, total) {
			matched++
		}
	}
	if matched != 1 {
		return fmt.Errorf("%w: trade settlement missing unique reserved debit", ErrInvalidReservation)
	}
	return nil
}

func validateReservationLedger(state *StateStore) error {
	entriesByReservation := make(map[uint64][]ReservationEntry)
	referencedJournals := make(map[uint64]bool)

	for id, reservation := range state.Reservations {
		if reservation.ReservationID != id {
			return fmt.Errorf("%w: reservation map key %d != reservationId %d", ErrInvalidState, id, reservation.ReservationID)
		}
		if err := validateReservationRecord(reservation, state.Accounts, state.Assets); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
	}

	for key, entry := range state.ReservationEntries {
		if reservationEntryKey(entry) != key {
			return fmt.Errorf("%w: reservation entry map key mismatch", ErrInvalidState)
		}
		if err := validateReservationEntryFields(entry); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
		if _, ok := state.Reservations[entry.ReservationID]; !ok {
			return fmt.Errorf("%w: entry reservation %d missing", ErrInvalidState, entry.ReservationID)
		}
		sourceKey := reservationEntrySourceKey(entry)
		if state.ReservationEntrySources[sourceKey] != key {
			return fmt.Errorf("%w: reservation entry source index missing", ErrInvalidState)
		}
		journal, ok := state.Journals[entry.JournalID]
		if !ok {
			return fmt.Errorf("%w: entry journal %d missing", ErrInvalidState, entry.JournalID)
		}
		if journal.SourceType != wal.JournalSourceType(entry.SourceType) ||
			journal.SourceID != entry.SourceID ||
			journal.ReservationID != entry.ReservationID {
			return fmt.Errorf("%w: entry journal link mismatch", ErrInvalidState)
		}
		referencedJournals[entry.JournalID] = true
		entriesByReservation[entry.ReservationID] = append(entriesByReservation[entry.ReservationID], entry)
	}
	if len(state.ReservationEntrySources) != len(state.ReservationEntries) {
		return fmt.Errorf("%w: reservation entry source count mismatch", ErrInvalidState)
	}
	for sourceKey, entryKey := range state.ReservationEntrySources {
		entry, ok := state.ReservationEntries[entryKey]
		if !ok {
			return fmt.Errorf("%w: reservation entry source points to missing entry", ErrInvalidState)
		}
		if reservationEntrySourceKey(entry) != sourceKey {
			return fmt.Errorf("%w: reservation entry source key mismatch", ErrInvalidState)
		}
	}

	for id, reservation := range state.Reservations {
		entries := entriesByReservation[id]
		if len(entries) == 0 {
			return fmt.Errorf("%w: reservation %d has no entries", ErrInvalidState, id)
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].EventSequence < entries[j].EventSequence
		})
		if uint64(len(entries)) != reservation.Version {
			return fmt.Errorf("%w: reservation %d version %d != entries %d",
				ErrInvalidState, id, reservation.Version, len(entries))
		}
		var previousAfter, consumedTotal, releasedTotal int64
		tradeJournalTotals := make(map[uint64]int64)
		for i, entry := range entries {
			if i == 0 {
				if entry.MutationType != MutationCreated {
					return fmt.Errorf("%w: reservation %d first entry is not CREATED", ErrInvalidState, id)
				}
				if entry.SourceID != reservation.OrderID || entry.RemainingBefore != 0 ||
					entry.Amount != reservation.InitialAmount || entry.RemainingAfter != reservation.InitialAmount {
					return fmt.Errorf("%w: reservation %d CREATED entry invalid", ErrInvalidState, id)
				}
			} else if entry.MutationType == MutationCreated {
				return fmt.Errorf("%w: reservation %d duplicate CREATED entry", ErrInvalidState, id)
			}
			if entry.RemainingBefore != previousAfter {
				return fmt.Errorf("%w: reservation %d entry chain broken", ErrInvalidState, id)
			}
			journal, ok := state.Journals[entry.JournalID]
			if !ok {
				return fmt.Errorf("%w: reservation %d entry journal %d missing", ErrInvalidState, id, entry.JournalID)
			}
			switch entry.MutationType {
			case MutationCreated:
				if err := validateFundingJournal(journal, reservation, state.Accounts); err != nil {
					return fmt.Errorf("%w: reservation %d: %v", ErrInvalidState, id, err)
				}
			case MutationConsumed:
				var okAdd bool
				consumedTotal, okAdd = checkedAddInt64(consumedTotal, entry.Amount)
				if !okAdd {
					return fmt.Errorf("%w: reservation %d consumed total overflow", ErrInvalidState, id)
				}
				tradeJournalTotals[entry.JournalID], okAdd = checkedAddInt64(tradeJournalTotals[entry.JournalID], entry.Amount)
				if !okAdd {
					return fmt.Errorf("%w: reservation %d journal total overflow", ErrInvalidState, id)
				}
			case MutationReleased:
				var okAdd bool
				releasedTotal, okAdd = checkedAddInt64(releasedTotal, entry.Amount)
				if !okAdd {
					return fmt.Errorf("%w: reservation %d released total overflow", ErrInvalidState, id)
				}
				if entry.SourceType == wal.ReservationOrderCancellation {
					if err := validateCancelJournal(journal, reservation, entry.Amount, state.Accounts); err != nil {
						return fmt.Errorf("%w: reservation %d: %v", ErrInvalidState, id, err)
					}
				} else {
					tradeJournalTotals[entry.JournalID], okAdd = checkedAddInt64(tradeJournalTotals[entry.JournalID], entry.Amount)
					if !okAdd {
						return fmt.Errorf("%w: reservation %d journal total overflow", ErrInvalidState, id)
					}
				}
			}
			previousAfter = entry.RemainingAfter
		}
		for journalID, total := range tradeJournalTotals {
			if err := validateTradeSettlementJournalTotal(state.Journals[journalID], reservation, total, state.Accounts); err != nil {
				return fmt.Errorf("%w: reservation %d journal %d: %v", ErrInvalidState, id, journalID, err)
			}
		}
		if previousAfter != reservation.RemainingAmount ||
			consumedTotal != reservation.ConsumedAmount ||
			releasedTotal != reservation.ReleasedAmount {
			return fmt.Errorf("%w: reservation %d entry sums do not match reservation", ErrInvalidState, id)
		}
	}

	for id, journal := range state.Journals {
		if journal.SourceType == wal.JournalSimulatedCredit {
			if referencedJournals[id] {
				return fmt.Errorf("%w: simulated credit journal %d referenced by reservation entry", ErrInvalidState, id)
			}
			continue
		}
		if !referencedJournals[id] {
			return fmt.Errorf("%w: non-simulated journal %d has no reservation entry", ErrInvalidState, id)
		}
	}
	return nil
}

func validateReservedBalance(reservations map[uint64]Reservation, balances map[BalanceKey]Balance) error {
	expected := make(map[BalanceKey]int64)
	for _, reservation := range reservations {
		key := BalanceKey{AccountID: reservation.AccountID, AssetID: reservation.AssetID}
		sum, ok := checkedAddInt64(expected[key], reservation.RemainingAmount)
		if !ok {
			return fmt.Errorf("%w: reserved balance overflow", ErrInvalidState)
		}
		expected[key] = sum
	}
	for key, balance := range balances {
		if balance.Reserved != expected[key] {
			return fmt.Errorf("%w: reserved balance mismatch for account %d asset %q", ErrInvalidState, key.AccountID, key.AssetID)
		}
	}
	for key, want := range expected {
		if balances[key].Reserved != want {
			return fmt.Errorf("%w: reserved balance missing for account %d asset %q", ErrInvalidState, key.AccountID, key.AssetID)
		}
	}
	return nil
}
