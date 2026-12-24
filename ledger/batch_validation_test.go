package ledger

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestApplyBatchCursorContinuityAndAdvance(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	first := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
	next := mustApplyForTest(t, state, first, 1)
	if next.Cursors.LastAppliedWALSequence != 1 ||
		next.Cursors.LastAppliedCommandSequence != 1 ||
		next.Cursors.LastAppliedEventSequence != 1 {
		t.Fatalf("cursors = %+v", next.Cursors)
	}
	if next.Cursors.NextOrderID != 1 || next.Cursors.NextTradeID != 1 ||
		next.Cursors.NextReservationID != 1 || next.Cursors.NextJournalID != 1 ||
		next.Cursors.NextCreditID != 1 {
		t.Fatalf("management batch changed Next*ID: %+v", next.Cursors)
	}

	gapWAL := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(2), 3, nil)
	if _, err := ApplyBatch(next, gapWAL, 3); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("WAL gap error = %v", err)
	}
	eventGap := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(2), 2, nil)
	eventGap.Events[0].Data.EventSequence = 3
	eventGap.IdempotencyResult.EventSequenceStart = 3
	eventGap.IdempotencyResult.EventSequenceEnd = 3
	if _, err := ApplyBatch(next, eventGap, 2); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("event gap error = %v", err)
	}
	cmdGap := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(2), 2, nil)
	cmdGap.CommandSequence = 3
	cmdGap.IdempotencyResult.CommandSequence = 3
	if _, err := ApplyBatch(next, cmdGap, 2); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("command gap error = %v", err)
	}
	if next.Cursors.LastAppliedWALSequence != 1 || len(next.Accounts) != 1 {
		t.Fatal("rejected batch mutated state")
	}
}

func TestApplyBatchIdempotencyIndexPersistenceAndLimit(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 2)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	first := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
	state = mustApplyForTest(t, state, first, 1)
	if len(state.IdempotencyIndex) != 1 {
		t.Fatalf("idempotency index len = %d", len(state.IdempotencyIndex))
	}
	record := state.IdempotencyIndex[IdempotencyKey{ClientID: "client-1", Scope: wal.CommandCreateAccount, Key: "key-1"}]
	if record.RequestHash != ([32]byte{1}) || record.Result.ClientID != "client-1" || record.Result.WALSequence != 1 {
		t.Fatalf("record = %+v", record)
	}

	duplicateKey := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(2), 2, nil)
	dupKey := "key-1"
	duplicateKey.IdempotencyKey = &dupKey
	duplicateKey.IdempotencyResult.Key = dupKey
	if _, err := ApplyBatch(state, duplicateKey, 2); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("duplicate key error = %v", err)
	}

	second := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(2), 2, nil)
	state = mustApplyForTest(t, state, second, 2)
	if len(state.IdempotencyIndex) != 2 {
		t.Fatalf("idempotency index len = %d", len(state.IdempotencyIndex))
	}
	third := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(3), 3, nil)
	if _, err := ApplyBatch(state, third, 3); !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("limit error = %v", err)
	}
	if len(state.IdempotencyIndex) != 2 || state.Cursors.LastAppliedWALSequence != 2 {
		t.Fatal("rejected batch mutated state")
	}
}

func TestApplyBatchResultValidationAndFieldLimits(t *testing.T) {
	state := NewStateStore()
	valid := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)

	badSummary := cloneTestBatch(valid)
	badSummary.IdempotencyResult.OriginalResponseSummary.Outcome = "WRONG"
	if _, err := ApplyBatch(state, badSummary, 1); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("summary mismatch error = %v", err)
	}
	badManagement := cloneTestBatch(valid)
	wrongID := uint64(99)
	badManagement.IdempotencyResult.ManagementResult.AccountID = &wrongID
	if _, err := ApplyBatch(state, badManagement, 1); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("management mismatch error = %v", err)
	}
	badRequestID := cloneTestBatch(valid)
	badRequestID.RequestID = "bad key"
	if _, err := ApplyBatch(state, badRequestID, 1); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("requestId error = %v", err)
	}
	badKey := cloneTestBatch(valid)
	badKeyStr := "bad key"
	badKey.IdempotencyKey = &badKeyStr
	badKey.IdempotencyResult.Key = badKeyStr
	if _, err := ApplyBatch(state, badKey, 1); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("idempotencyKey error = %v", err)
	}
	badClient := cloneTestBatch(valid)
	badClient.IdempotencyResult.ClientID = ""
	if _, err := ApplyBatch(state, badClient, 1); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("clientId error = %v", err)
	}
	if len(state.Accounts) != 0 || len(state.IdempotencyIndex) != 0 {
		t.Fatal("rejected batch mutated state")
	}
}

func TestApplyBatchSimulatedCreditSourceIDMustEqualCreditID(t *testing.T) {
	state := setupCreditState(t)
	credit := newCreditPayload(1, "BTC", 1000, 1, 1, 2, "req-credit")
	journal := newJournalPayload(2, 1, "BTC", 1000, 1, 2)
	batch := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
	syncCreditBatchResult(&batch)
	if _, err := ApplyBatch(state, batch, 5); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("sourceId mismatch error = %v", err)
	}
}

// TestStage36FZ03RejectUnknownCommandScope verifies FZ-03 rejects unknown or
// mismatched CommandType, Idempotency Scope and ResultKind values before any
// state transition. It guards against accepting a scope or result kind that is
// not part of the fixed 10-command mapping.
func TestStage36FZ03RejectUnknownCommandScope(t *testing.T) {
	state := NewStateStore()
	base := state.Clone()
	valid := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
	if _, err := ApplyBatch(state.Clone(), valid, 1); err != nil {
		t.Fatalf("baseline batch rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*wal.EventBatch)
		want   error
	}{
		{"unknown_command_type", func(b *wal.EventBatch) {
			b.CommandType = wal.CommandType("UNKNOWN")
		}, ErrUnsupportedCommand},
		{"unknown_scope", func(b *wal.EventBatch) {
			b.IdempotencyResult.Scope = wal.CommandType("UNKNOWN")
		}, ErrInvalidIdempotency},
		{"scope_mismatch", func(b *wal.EventBatch) {
			b.IdempotencyResult.Scope = wal.CommandPlaceLimit
		}, ErrInvalidIdempotency},
		{"unknown_result_kind", func(b *wal.EventBatch) {
			b.IdempotencyResult.ResultKind = wal.ResultKind("UNKNOWN")
		}, ErrInvalidIdempotency},
		{"result_kind_mismatch", func(b *wal.EventBatch) {
			b.IdempotencyResult.ResultKind = wal.ResultAssetCreated
		}, ErrInvalidIdempotency},
		{"zero_request_hash", func(b *wal.EventBatch) {
			b.IdempotencyResult.RequestHash = [32]byte{}
		}, ErrInvalidIdempotency},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			batch := cloneTestBatch(valid)
			tc.mutate(&batch)
			if _, err := ApplyBatch(state, batch, 1); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if !reflect.DeepEqual(state, base) {
				t.Fatal("rejected batch mutated state")
			}
		})
	}

	keyCases := []struct {
		name string
		key  IdempotencyKey
	}{
		{"unknown_scope_key", IdempotencyKey{ClientID: "client-1", Scope: wal.CommandType("UNKNOWN"), Key: "key-1"}},
		{"empty_client_id", IdempotencyKey{ClientID: "", Scope: wal.CommandCreateAccount, Key: "key-1"}},
		{"empty_key", IdempotencyKey{ClientID: "client-1", Scope: wal.CommandCreateAccount, Key: ""}},
		{"space_in_key", IdempotencyKey{ClientID: "client-1", Scope: wal.CommandCreateAccount, Key: "bad key"}},
	}
	for _, tc := range keyCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateIdempotencyKey(tc.key); !errors.Is(err, ErrInvalidIdempotency) {
				t.Fatalf("ValidateIdempotencyKey error = %v, want ErrInvalidIdempotency", err)
			}
		})
	}
}

type fz04BatchCase struct {
	command wal.CommandType
	state   *StateStore
	batch   wal.EventBatch
}

func buildFZ04ValidBatches(t *testing.T) []fz04BatchCase {
	t.Helper()
	cases := make([]fz04BatchCase, 0, 9)

	base := setupCreditState(t)
	createAccount := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(9), 5, nil)
	cases = append(cases, fz04BatchCase{wal.CommandCreateAccount, base, createAccount})

	changeAccount := testEventBatch(wal.CommandChangeAccountStatus, wal.EventAccountStatusChanged,
		&wal.AccountStatusChangedPayload{
			AccountID: 1, ExpectedStatus: wal.AccountActive, NewStatus: wal.AccountFrozen,
			Reason: "freeze", Actor: wal.ActorSystem,
		}, 5, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}})
	cases = append(cases, fz04BatchCase{wal.CommandChangeAccountStatus, base, changeAccount})

	createAsset := testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("ETH"), 5, nil)
	cases = append(cases, fz04BatchCase{wal.CommandCreateAsset, base, createAsset})

	changeAsset := testEventBatch(wal.CommandChangeAssetStatus, wal.EventAssetStatusChanged,
		&wal.AssetStatusChangedPayload{
			AssetID: "BTC", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetDisabled, Reason: "disable",
		}, 5, nil)
	cases = append(cases, fz04BatchCase{wal.CommandChangeAssetStatus, base, changeAsset})

	credit := newCreditPayload(1, "BTC", 500, 1, 1, 1, "req-5")
	journal := newJournalPayload(2, 1, "BTC", 500, 1, 1)
	creditBatch := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
	cases = append(cases, fz04BatchCase{wal.CommandSimulatedCredit, base, creditBatch})

	prepareState := NewStateStore()
	prepareBatch := testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(1, 1), 1, nil)
	cases = append(cases, fz04BatchCase{wal.CommandPrepareFundsMode, prepareState, prepareBatch})

	preparedState := mustApplyForTest(t, prepareState.Clone(), prepareBatch, 1)
	activateBatch := testEventBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(2, 1), 2, nil)
	cases = append(cases, fz04BatchCase{wal.CommandActivateFundsTrading, preparedState, activateBatch})

	funded := setupFundedOrderState(t)
	resting := makeRestingLimitBatch(t, funded, 1, wal.SideBid, 100, 10, "c1", "req-order")
	cases = append(cases, fz04BatchCase{wal.CommandPlaceLimit, funded, resting})

	rejected := makeMarketRejectedBatch(t, funded, "rej-cid", "req-rej")
	cases = append(cases, fz04BatchCase{wal.CommandPlaceMarket, funded, rejected})
	return cases
}

func fz04CloneManagementResult(m *wal.ManagementResult) *wal.ManagementResult {
	if m == nil {
		return nil
	}
	c := *m
	return &c
}

func fz04U64Ptr(v uint64) *uint64 { return &v }
func fz04StrPtr(v string) *string { return &v }
func fz04U8Ptr(v uint8) *uint8    { return &v }
func fz04I64Ptr(v int64) *int64   { return &v }
func fz04BoolPtr(v bool) *bool    { return &v }

func fz04SetExtraManagementField(m *wal.ManagementResult, kind wal.ResultKind) {
	switch kind {
	case wal.ResultAccountCreated:
		m.Scale = fz04U8Ptr(8)
	case wal.ResultAccountStatusChanged:
		m.AssetID = fz04StrPtr("ETH")
	case wal.ResultAssetCreated:
		m.AccountID = fz04U64Ptr(9)
	case wal.ResultAssetStatusChanged:
		m.Scale = fz04U8Ptr(8)
	case wal.ResultCreditApplied:
		accountType := wal.AccountUser
		m.AccountType = &accountType
	case wal.ResultFundsModePrepared, wal.ResultFundsTradingActivated:
		m.AccountID = fz04U64Ptr(9)
	}
}

type fz04ManagementMutation struct {
	name   string
	mutate func(*wal.ManagementResult)
}

// fz04ManagementMutations returns one missing-field and one value-mismatch
// mutation for every present field of base, so each applicable ManagementResult
// field is exercised individually against the batch events.
func fz04ManagementMutations(base *wal.ManagementResult) []fz04ManagementMutation {
	if base == nil {
		return nil
	}
	var out []fz04ManagementMutation
	add := func(name string, present bool, miss, change func(*wal.ManagementResult)) {
		if !present {
			return
		}
		out = append(out,
			fz04ManagementMutation{"missing_" + name, miss},
			fz04ManagementMutation{"value_mismatch_" + name, change},
		)
	}
	add("account_id", base.AccountID != nil,
		func(m *wal.ManagementResult) { m.AccountID = nil },
		func(m *wal.ManagementResult) { m.AccountID = fz04U64Ptr(*m.AccountID + 1) })
	add("account_type", base.AccountType != nil,
		func(m *wal.ManagementResult) { m.AccountType = nil },
		func(m *wal.ManagementResult) {
			changed := *m.AccountType
			if changed == wal.AccountUser {
				changed = wal.AccountSystem
			} else {
				changed = wal.AccountUser
			}
			m.AccountType = &changed
		})
	add("previous_status", base.PreviousStatus != nil,
		func(m *wal.ManagementResult) { m.PreviousStatus = nil },
		func(m *wal.ManagementResult) { m.PreviousStatus = fz04StrPtr(*m.PreviousStatus + "_mutated") })
	add("new_status", base.NewStatus != nil,
		func(m *wal.ManagementResult) { m.NewStatus = nil },
		func(m *wal.ManagementResult) { m.NewStatus = fz04StrPtr(*m.NewStatus + "_mutated") })
	add("asset_id", base.AssetID != nil,
		func(m *wal.ManagementResult) { m.AssetID = nil },
		func(m *wal.ManagementResult) { m.AssetID = fz04StrPtr(*m.AssetID + "X") })
	add("scale", base.Scale != nil,
		func(m *wal.ManagementResult) { m.Scale = nil },
		func(m *wal.ManagementResult) { m.Scale = fz04U8Ptr(*m.Scale + 1) })
	add("credit_id", base.CreditID != nil,
		func(m *wal.ManagementResult) { m.CreditID = nil },
		func(m *wal.ManagementResult) { m.CreditID = fz04U64Ptr(*m.CreditID + 1) })
	add("journal_id", base.JournalID != nil,
		func(m *wal.ManagementResult) { m.JournalID = nil },
		func(m *wal.ManagementResult) { m.JournalID = fz04U64Ptr(*m.JournalID + 1) })
	add("amount", base.Amount != nil,
		func(m *wal.ManagementResult) { m.Amount = nil },
		func(m *wal.ManagementResult) { m.Amount = fz04I64Ptr(*m.Amount + 1) })
	add("control_version", base.ControlVersion != nil,
		func(m *wal.ManagementResult) { m.ControlVersion = nil },
		func(m *wal.ManagementResult) { m.ControlVersion = fz04U64Ptr(*m.ControlVersion + 1) })
	add("config_hash", base.ConfigHash != nil,
		func(m *wal.ManagementResult) { m.ConfigHash = nil },
		func(m *wal.ManagementResult) {
			changed := *m.ConfigHash
			changed[0] ^= 0xff
			m.ConfigHash = &changed
		})
	add("funds_mode_enabled", base.FundsModeEnabled != nil,
		func(m *wal.ManagementResult) { m.FundsModeEnabled = nil },
		func(m *wal.ManagementResult) { m.FundsModeEnabled = fz04BoolPtr(!*m.FundsModeEnabled) })
	add("funds_trading_enabled", base.FundsTradingEnabled != nil,
		func(m *wal.ManagementResult) { m.FundsTradingEnabled = nil },
		func(m *wal.ManagementResult) { m.FundsTradingEnabled = fz04BoolPtr(!*m.FundsTradingEnabled) })
	return out
}

// TestStage36FZ04ResultUnionValidation verifies FZ-04 Apply-level Result Union
// validation: every ResultKind uses exactly its own branch, non-applicable
// fields must be absent, ORDER OrderID/MatchesSummary must match, and every
// applicable ManagementResult field is table-driven checked for missing,
// extra-branch and value-mismatch rejection without state mutation.
func TestStage36FZ04ResultUnionValidation(t *testing.T) {
	for _, tc := range buildFZ04ValidBatches(t) {
		tc := tc
		t.Run(string(tc.command), func(t *testing.T) {
			base := tc.state.Clone()
			if _, err := ApplyBatch(tc.state, tc.batch, tc.batch.WALSequence); err != nil {
				t.Fatalf("baseline batch rejected: %v", err)
			}
			if !reflect.DeepEqual(tc.state, base) {
				t.Fatal("baseline ApplyBatch mutated current state")
			}

			orderID := uint64(99)
			emptyMatches := []wal.MatchSummary{}
			nonEmptyMatches := []wal.MatchSummary{{MakerOrderID: 1, Price: 100, Size: 1}}
			accountID := uint64(9)
			accountType := wal.AccountUser

			cases := []struct {
				name   string
				mutate func(*wal.EventBatch)
				want   error
			}{
				{"result_kind_mismatch", func(b *wal.EventBatch) {
					if b.IdempotencyResult.ResultKind == wal.ResultOrder {
						b.IdempotencyResult.ResultKind = wal.ResultAccountCreated
					} else {
						b.IdempotencyResult.ResultKind = wal.ResultOrder
					}
				}, ErrInvalidIdempotency},
				{"result_hash_zero", func(b *wal.EventBatch) {
					b.IdempotencyResult.RequestHash = [32]byte{}
				}, ErrInvalidIdempotency},
			}
			if tc.batch.IdempotencyResult.ResultKind == wal.ResultOrder {
				cases = append(cases,
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"order_management_result_present", func(b *wal.EventBatch) {
						b.IdempotencyResult.ManagementResult = &wal.ManagementResult{AccountID: &accountID, AccountType: &accountType}
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"order_id_missing", func(b *wal.EventBatch) {
						b.IdempotencyResult.OrderID = nil
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"order_id_mismatch", func(b *wal.EventBatch) {
						b.IdempotencyResult.OrderID = &orderID
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"matches_summary_missing", func(b *wal.EventBatch) {
						b.IdempotencyResult.MatchesSummary = nil
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"matches_summary_mismatch", func(b *wal.EventBatch) {
						b.IdempotencyResult.MatchesSummary = &nonEmptyMatches
					}, ErrInvalidIdempotency},
				)
			} else {
				cases = append(cases,
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"management_result_missing", func(b *wal.EventBatch) {
						b.IdempotencyResult.ManagementResult = nil
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"order_id_present_for_management", func(b *wal.EventBatch) {
						b.IdempotencyResult.OrderID = &orderID
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"matches_summary_present_for_management", func(b *wal.EventBatch) {
						b.IdempotencyResult.MatchesSummary = &emptyMatches
					}, ErrInvalidIdempotency},
					struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{"management_result_extra_branch", func(b *wal.EventBatch) {
						b.IdempotencyResult.ManagementResult = fz04CloneManagementResult(b.IdempotencyResult.ManagementResult)
						fz04SetExtraManagementField(b.IdempotencyResult.ManagementResult, b.IdempotencyResult.ResultKind)
					}, ErrInvalidIdempotency},
				)
				for _, mut := range fz04ManagementMutations(tc.batch.IdempotencyResult.ManagementResult) {
					mut := mut
					cases = append(cases, struct {
						name   string
						mutate func(*wal.EventBatch)
						want   error
					}{mut.name, func(b *wal.EventBatch) {
						b.IdempotencyResult.ManagementResult = fz04CloneManagementResult(b.IdempotencyResult.ManagementResult)
						mut.mutate(b.IdempotencyResult.ManagementResult)
					}, ErrInvalidIdempotency})
				}
			}
			for _, mc := range cases {
				t.Run(mc.name, func(t *testing.T) {
					batch := cloneTestBatch(tc.batch)
					// Ensure mutation receives isolated nested pointer fields.
					if batch.IdempotencyResult.ManagementResult != nil {
						mg := *batch.IdempotencyResult.ManagementResult
						batch.IdempotencyResult.ManagementResult = &mg
					}
					mc.mutate(&batch)
					got, err := ApplyBatch(tc.state, batch, batch.WALSequence)
					if got != nil {
						t.Fatalf("rejected ApplyBatch returned state")
					}
					if !errors.Is(err, mc.want) {
						t.Fatalf("error = %v, want %v", err, mc.want)
					}
					if !reflect.DeepEqual(tc.state, base) {
						t.Fatal("rejected batch mutated current state")
					}
				})
			}
		})
	}
}

// TestStage36FZ04ResultSequenceHashMatch verifies FZ-04 Result sequence, hash
// and timestamp matching against the EventBatch and its events: WAL/Command
// sequences, event sequence range, non-zero RequestHash, CreatedAt equality,
// execution status, response summary and retention fields must all match; any
// mismatch is rejected with state unchanged.
func TestStage36FZ04ResultSequenceHashMatch(t *testing.T) {
	for _, tc := range buildFZ04ValidBatches(t) {
		tc := tc
		t.Run(string(tc.command), func(t *testing.T) {
			base := tc.state.Clone()
			expiresAt := int64(1)
			cases := []struct {
				name   string
				mutate func(*wal.EventBatch)
				want   error
			}{
				{"wal_sequence_mismatch", func(b *wal.EventBatch) {
					b.IdempotencyResult.WALSequence++
				}, ErrInvalidIdempotency},
				{"command_sequence_mismatch", func(b *wal.EventBatch) {
					b.IdempotencyResult.CommandSequence++
				}, ErrInvalidIdempotency},
				{"created_at_mismatch", func(b *wal.EventBatch) {
					b.IdempotencyResult.CreatedAt++
				}, ErrInvalidIdempotency},
				{"event_sequence_start_mismatch", func(b *wal.EventBatch) {
					b.IdempotencyResult.EventSequenceStart++
				}, ErrInvalidBatch},
				{"event_sequence_end_mismatch", func(b *wal.EventBatch) {
					b.IdempotencyResult.EventSequenceEnd++
				}, ErrInvalidBatch},
				{"request_hash_zero", func(b *wal.EventBatch) {
					b.IdempotencyResult.RequestHash = [32]byte{}
				}, ErrInvalidIdempotency},
				{"expires_at_not_null", func(b *wal.EventBatch) {
					b.IdempotencyResult.ExpiresAt = &expiresAt
				}, ErrInvalidIdempotency},
				{"retention_not_permanent", func(b *wal.EventBatch) {
					b.IdempotencyResult.RetentionPolicy = "ttl"
				}, ErrInvalidIdempotency},
				{"execution_status_wrong", func(b *wal.EventBatch) {
					if b.IdempotencyResult.ExecutionStatus == wal.ExecutionRejected {
						b.IdempotencyResult.ExecutionStatus = wal.ExecutionSucceeded
					} else {
						b.IdempotencyResult.ExecutionStatus = wal.ExecutionRejected
					}
				}, ErrInvalidIdempotency},
				{"response_summary_wrong", func(b *wal.EventBatch) {
					b.IdempotencyResult.OriginalResponseSummary.HTTPStatus = 201
				}, ErrInvalidIdempotency},
				{"key_mismatch", func(b *wal.EventBatch) {
					other := "other-key"
					b.IdempotencyKey = &other
				}, ErrInvalidIdempotency},
			}
			for _, mc := range cases {
				t.Run(mc.name, func(t *testing.T) {
					batch := cloneTestBatch(tc.batch)
					result := *batch.IdempotencyResult
					if result.ManagementResult != nil {
						mg := *result.ManagementResult
						result.ManagementResult = &mg
					}
					if result.OrderID != nil {
						id := *result.OrderID
						result.OrderID = &id
					}
					if result.MatchesSummary != nil {
						matches := append([]wal.MatchSummary(nil), (*result.MatchesSummary)...)
						result.MatchesSummary = &matches
					}
					result.OriginalResponseSummary = tc.batch.IdempotencyResult.OriginalResponseSummary
					batch.IdempotencyResult = &result
					mc.mutate(&batch)
					if _, err := ApplyBatch(tc.state, batch, batch.WALSequence); !errors.Is(err, mc.want) {
						t.Fatalf("error = %v, want %v", err, mc.want)
					}
					if !reflect.DeepEqual(tc.state, base) {
						t.Fatal("rejected batch mutated current state")
					}
				})
			}
		})
	}
}

// TestStage36FZ05EnvelopeScopeIsolation verifies FZ-05 Envelope Scope rules
// across management, simulated credit and funded order batches: GLOBAL events
// require an empty market, MARKET events require a configured non-empty market,
// management/credit events may not use MARKET, and order events may not use
// GLOBAL; rejected batches leave state unchanged.
func TestStage36FZ05EnvelopeScopeIsolation(t *testing.T) {
	t.Run("management_global_batch_scope_mutations", func(t *testing.T) {
		state := NewStateStore()
		base := state.Clone()
		valid := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
		if _, err := ApplyBatch(state.Clone(), valid, 1); err != nil {
			t.Fatalf("valid GLOBAL management batch rejected: %v", err)
		}
		cases := []struct {
			name    string
			scope   wal.EnvelopeScope
			market  string
			wantErr error
		}{
			{"management_market_scope_with_market", wal.ScopeMarket, "BTCUSDT", ErrInvalidBatch},
			{"management_market_scope_empty_market", wal.ScopeMarket, "", ErrInvalidBatch},
			{"management_global_scope_nonempty_market", wal.ScopeGlobal, "BTCUSDT", ErrInvalidBatch},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				batch := cloneTestBatch(valid)
				batch.Events[0].Data.Scope = tc.scope
				batch.Events[0].Data.Market = tc.market
				if _, err := ApplyBatch(state, batch, 1); !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
				if !reflect.DeepEqual(state, base) {
					t.Fatal("rejected management scope batch mutated state")
				}
			})
		}
	})

	t.Run("simulated_credit_global_batch_scope_mutations", func(t *testing.T) {
		state := setupCreditState(t)
		base := state.Clone()
		credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
		journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
		valid := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
		if _, err := ApplyBatch(state.Clone(), valid, 5); err != nil {
			t.Fatalf("valid GLOBAL simulated credit rejected: %v", err)
		}
		mutations := []struct {
			name string
			mut  func(*wal.EventBatch)
		}{
			{"credit_scope_market", func(b *wal.EventBatch) {
				b.Events[0].Data.Scope = wal.ScopeMarket
				b.Events[0].Data.Market = "BTCUSDT"
			}},
			{"journal_global_nonempty_market", func(b *wal.EventBatch) {
				b.Events[1].Data.Market = "BTCUSDT"
			}},
			{"journal_scope_market", func(b *wal.EventBatch) {
				b.Events[1].Data.Scope = wal.ScopeMarket
				b.Events[1].Data.Market = "BTCUSDT"
			}},
		}
		for _, tc := range mutations {
			t.Run(tc.name, func(t *testing.T) {
				batch := cloneTestBatch(valid)
				tc.mut(&batch)
				if _, err := ApplyBatch(state, batch, 5); !errors.Is(err, ErrInvalidBatch) {
					t.Fatalf("error = %v, want ErrInvalidBatch", err)
				}
				if !reflect.DeepEqual(state, base) {
					t.Fatal("rejected simulated credit scope batch mutated state")
				}
			})
		}
	})

	t.Run("funded_order_market_batch_scope_mutations", func(t *testing.T) {
		state := setupFundedOrderState(t)
		base := state.Clone()
		valid := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
		if _, err := ApplyBatch(state.Clone(), valid, valid.WALSequence); err != nil {
			t.Fatalf("valid MARKET order batch rejected: %v", err)
		}
		mutations := []struct {
			name    string
			mut     func(*wal.EventBatch)
			wantErr error
		}{
			{"all_events_global", func(b *wal.EventBatch) {
				for i := range b.Events {
					b.Events[i].Data.Scope = wal.ScopeGlobal
					b.Events[i].Data.Market = ""
				}
			}, ErrInvalidBatch},
			{"single_event_market_scope_empty_market", func(b *wal.EventBatch) {
				b.Events[0].Data.Scope = wal.ScopeMarket
				b.Events[0].Data.Market = ""
			}, ErrInvalidBatch},
			{"single_event_global_scope", func(b *wal.EventBatch) {
				b.Events[0].Data.Scope = wal.ScopeGlobal
				b.Events[0].Data.Market = ""
			}, ErrInvalidBatch},
			{"unknown_market", func(b *wal.EventBatch) {
				for i := range b.Events {
					b.Events[i].Data.Market = "UNKNOWN"
				}
			}, ErrMarket},
			{"mixed_markets", func(b *wal.EventBatch) {
				b.Events[1].Data.Market = "OTHER"
			}, ErrInvalidBatch},
		}
		for _, tc := range mutations {
			t.Run(tc.name, func(t *testing.T) {
				batch := cloneTestBatch(valid)
				tc.mut(&batch)
				if _, err := ApplyBatch(state, batch, batch.WALSequence); !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
				if !reflect.DeepEqual(state, base) {
					t.Fatal("rejected order scope batch mutated state")
				}
			})

		}
	})

	t.Run("funds_mode_global_batch_scope_mutations", func(t *testing.T) {
		prepareState := NewStateStore()
		prepareBase := prepareState.Clone()
		prepare := testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(1, 1), 1, nil)
		if _, err := ApplyBatch(prepareState.Clone(), prepare, 1); err != nil {
			t.Fatalf("valid GLOBAL prepare funds batch rejected: %v", err)
		}
		prepareCases := []struct {
			name   string
			scope  wal.EnvelopeScope
			market string
		}{
			{"prepare_market_scope_with_market", wal.ScopeMarket, "BTCUSDT"},
			{"prepare_global_nonempty_market", wal.ScopeGlobal, "BTCUSDT"},
		}
		for _, tc := range prepareCases {
			t.Run(tc.name, func(t *testing.T) {
				batch := cloneTestBatch(prepare)
				batch.Events[0].Data.Scope = tc.scope
				batch.Events[0].Data.Market = tc.market
				if _, err := ApplyBatch(prepareState, batch, 1); !errors.Is(err, ErrInvalidBatch) {
					t.Fatalf("error = %v, want ErrInvalidBatch", err)
				}
				if !reflect.DeepEqual(prepareState, prepareBase) {
					t.Fatal("rejected prepare funds scope batch mutated state")
				}
			})
		}

		preparedState := mustApplyForTest(t, prepareState.Clone(), prepare, 1)
		preparedBase := preparedState.Clone()
		activate := testEventBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(2, 1), 2, nil)
		if _, err := ApplyBatch(preparedState.Clone(), activate, 2); err != nil {
			t.Fatalf("valid GLOBAL activate funds batch rejected: %v", err)
		}
		activateCases := []struct {
			name   string
			scope  wal.EnvelopeScope
			market string
		}{
			{"activate_market_scope_with_market", wal.ScopeMarket, "BTCUSDT"},
			{"activate_global_nonempty_market", wal.ScopeGlobal, "BTCUSDT"},
		}
		for _, tc := range activateCases {
			t.Run(tc.name, func(t *testing.T) {
				batch := cloneTestBatch(activate)
				batch.Events[0].Data.Scope = tc.scope
				batch.Events[0].Data.Market = tc.market
				if _, err := ApplyBatch(preparedState, batch, 2); !errors.Is(err, ErrInvalidBatch) {
					t.Fatalf("error = %v, want ErrInvalidBatch", err)
				}
				if !reflect.DeepEqual(preparedState, preparedBase) {
					t.Fatal("rejected activate funds scope batch mutated state")
				}
			})
		}
	})
}
