package ledger

import (
	"fmt"
	"math"

	"github.com/cloakscn/crypto-exchange/wal"
)

type Cursors struct {
	LastAppliedWALSequence     uint64
	LastAppliedEventSequence   uint64
	LastAppliedCommandSequence uint64
	NextOrderID                uint64
	NextTradeID                uint64
	NextReservationID          uint64
	NextJournalID              uint64
	NextCreditID               uint64
}

func NewCursors() Cursors {
	return Cursors{
		NextOrderID:       1,
		NextTradeID:       1,
		NextReservationID: 1,
		NextJournalID:     1,
		NextCreditID:      1,
	}
}

func (c Cursors) Validate() error {
	if c.NextOrderID == 0 || c.NextTradeID == 0 || c.NextReservationID == 0 ||
		c.NextJournalID == 0 || c.NextCreditID == 0 {
		return fmt.Errorf("%w: zero cursor allocator", ErrInvalidState)
	}
	return nil
}

// ValidateState validates static cursor invariants against state contents.
func (c Cursors) ValidateState(s *StateStore) error {
	if s == nil {
		return ErrNilState
	}
	if err := c.Validate(); err != nil {
		return err
	}
	var maxOrder, maxTrade, maxReservation, maxJournal, maxCredit uint64
	for id := range s.Orders {
		if id > maxOrder {
			maxOrder = id
		}
	}
	for id := range s.Trades {
		if id > maxTrade {
			maxTrade = id
		}
	}
	for id := range s.Reservations {
		if id > maxReservation {
			maxReservation = id
		}
	}
	for id := range s.Journals {
		if id > maxJournal {
			maxJournal = id
		}
	}
	for id := range s.Credits {
		if id > maxCredit {
			maxCredit = id
		}
	}
	checks := []struct {
		name      string
		next, max uint64
	}{
		{"NextOrderID", c.NextOrderID, maxOrder},
		{"NextTradeID", c.NextTradeID, maxTrade},
		{"NextReservationID", c.NextReservationID, maxReservation},
		{"NextJournalID", c.NextJournalID, maxJournal},
		{"NextCreditID", c.NextCreditID, maxCredit},
	}
	for _, check := range checks {
		if check.max == 0 {
			if check.next != 1 {
				return fmt.Errorf("%w: %s=%d with empty set", ErrInvalidState, check.name, check.next)
			}
			continue
		}
		if check.max == math.MaxUint64 || check.next != check.max+1 {
			return fmt.Errorf("%w: %s=%d, max used=%d", ErrInvalidState, check.name, check.next, check.max)
		}
	}
	return nil
}

// ValidateConsumption verifies that a batch consumed exactly the IDs starting
// at each current cursor and returns the advanced cursors.
func AdvanceCursors(current Cursors, counts map[string]int) (Cursors, error) {
	next := current
	advance := func(name string, cursor *uint64, count int) error {
		if count < 0 {
			return fmt.Errorf("%w: negative consumption for %s", ErrInvalidState, name)
		}
		if count == 0 {
			return nil
		}
		if uint64(count) > math.MaxUint64-*cursor {
			return fmt.Errorf("%w: %s overflow", ErrInvalidState, name)
		}
		*cursor += uint64(count)
		return nil
	}
	if err := advance("NextOrderID", &next.NextOrderID, counts["order"]); err != nil {
		return Cursors{}, err
	}
	if err := advance("NextTradeID", &next.NextTradeID, counts["trade"]); err != nil {
		return Cursors{}, err
	}
	if err := advance("NextReservationID", &next.NextReservationID, counts["reservation"]); err != nil {
		return Cursors{}, err
	}
	if err := advance("NextJournalID", &next.NextJournalID, counts["journal"]); err != nil {
		return Cursors{}, err
	}
	if err := advance("NextCreditID", &next.NextCreditID, counts["credit"]); err != nil {
		return Cursors{}, err
	}
	return next, nil
}

func cloneIdempotencyRecord(record IdempotencyRecord) IdempotencyRecord {
	out := record
	out.Result = cloneIdempotencyResult(record.Result)
	return out
}

func cloneIdempotencyResult(result wal.IdempotencyResult) wal.IdempotencyResult {
	out := result
	if result.OrderID != nil {
		v := *result.OrderID
		out.OrderID = &v
	}
	if result.MatchesSummary != nil {
		v := make([]wal.MatchSummary, len(*result.MatchesSummary))
		copy(v, *result.MatchesSummary)
		out.MatchesSummary = &v
	}
	if result.ManagementResult != nil {
		out.ManagementResult = cloneManagementResult(result.ManagementResult)
	}
	if result.ExpiresAt != nil {
		v := *result.ExpiresAt
		out.ExpiresAt = &v
	}
	return out
}

func cloneManagementResult(in *wal.ManagementResult) *wal.ManagementResult {
	if in == nil {
		return nil
	}
	out := *in
	if in.AccountID != nil {
		v := *in.AccountID
		out.AccountID = &v
	}
	if in.AccountType != nil {
		v := *in.AccountType
		out.AccountType = &v
	}
	if in.PreviousStatus != nil {
		v := *in.PreviousStatus
		out.PreviousStatus = &v
	}
	if in.NewStatus != nil {
		v := *in.NewStatus
		out.NewStatus = &v
	}
	if in.AssetID != nil {
		v := *in.AssetID
		out.AssetID = &v
	}
	if in.Scale != nil {
		v := *in.Scale
		out.Scale = &v
	}
	if in.CreditID != nil {
		v := *in.CreditID
		out.CreditID = &v
	}
	if in.JournalID != nil {
		v := *in.JournalID
		out.JournalID = &v
	}
	if in.Amount != nil {
		v := *in.Amount
		out.Amount = &v
	}
	if in.ControlVersion != nil {
		v := *in.ControlVersion
		out.ControlVersion = &v
	}
	if in.ConfigHash != nil {
		v := *in.ConfigHash
		out.ConfigHash = &v
	}
	if in.FundsModeEnabled != nil {
		v := *in.FundsModeEnabled
		out.FundsModeEnabled = &v
	}
	if in.FundsTradingEnabled != nil {
		v := *in.FundsTradingEnabled
		out.FundsTradingEnabled = &v
	}
	return &out
}
