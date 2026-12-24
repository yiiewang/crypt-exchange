package engine

import (
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/matching"
	"github.com/cloakscn/crypto-exchange/wal"
)

// Management command argument types (V2 §4.3). Management commands are only
// exposed through the Engine internal API; no HTTP management routes exist.
type CreateAccountArgs struct {
	AccountID   uint64
	AccountType wal.AccountType
}

type ChangeAccountStatusArgs struct {
	AccountID      uint64
	ExpectedStatus string
	NewStatus      string
	Reason         string
	Actor          wal.Actor
}

type CreateAssetArgs struct {
	AssetID string
	Scale   uint8
}

type ChangeAssetStatusArgs struct {
	AssetID        string
	ExpectedStatus string
	NewStatus      string
	Reason         string
}

type SimulatedCreditArgs struct {
	AccountID uint64
	AssetID   string
	Amount    int64
}

type PrepareFundsModeArgs struct {
	Reason string
	Actor  wal.Actor
}

type ActivateFundsTradingArgs struct {
	Reason string
	Actor  wal.Actor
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

func (e *Engine) prepareManagementMeta(cmd Command, commandType wal.CommandType, accountID uint64) (matching.CommandMeta, error) {
	if err := validateCommandIdentity(cmd); err != nil {
		return matching.CommandMeta{}, err
	}
	return matching.CommandMeta{
		ClientID:       cmd.ClientID,
		IdempotencyKey: cmd.IdempotencyKey,
		Scope:          commandType,
		RequestID:      cmd.RequestID,
		AccountID:      accountID,
	}, nil
}

func (e *Engine) executeCreateAccount(cmd Command, args CreateAccountArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandCreateAccount, args.AccountID)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.CreateAccountRequestHash(requestHashMeta(cmd), args.AccountID, args.AccountType)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanCreateAccount(state, matching.CreateAccountInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			AccountID:          args.AccountID,
			AccountType:        args.AccountType,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandCreateAccount, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executeChangeAccountStatus(cmd Command, args ChangeAccountStatusArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandChangeAccountStatus, args.AccountID)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.ChangeAccountStatusRequestHash(requestHashMeta(cmd), args.AccountID, args.ExpectedStatus, args.NewStatus, args.Reason, args.Actor)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanChangeAccountStatus(state, matching.ChangeAccountStatusInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			AccountID:          args.AccountID,
			ExpectedStatus:     args.ExpectedStatus,
			NewStatus:          args.NewStatus,
			Reason:             args.Reason,
			Actor:              args.Actor,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandChangeAccountStatus, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executeCreateAsset(cmd Command, args CreateAssetArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandCreateAsset, 0)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.CreateAssetRequestHash(requestHashMeta(cmd), args.AssetID, args.Scale)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanCreateAsset(state, matching.CreateAssetInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			AssetID:            args.AssetID,
			Scale:              args.Scale,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandCreateAsset, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executeChangeAssetStatus(cmd Command, args ChangeAssetStatusArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandChangeAssetStatus, 0)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.ChangeAssetStatusRequestHash(requestHashMeta(cmd), args.AssetID, args.ExpectedStatus, args.NewStatus, args.Reason)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanChangeAssetStatus(state, matching.ChangeAssetStatusInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			AssetID:            args.AssetID,
			ExpectedStatus:     args.ExpectedStatus,
			NewStatus:          args.NewStatus,
			Reason:             args.Reason,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandChangeAssetStatus, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executeSimulatedCredit(cmd Command, args SimulatedCreditArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandSimulatedCredit, args.AccountID)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.SimulatedCreditRequestHash(requestHashMeta(cmd), args.AccountID, args.AssetID, args.Amount)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanSimulatedCredit(state, matching.SimulatedCreditInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			AccountID:          args.AccountID,
			AssetID:            args.AssetID,
			Amount:             args.Amount,
			FirstCreditID:      state.Cursors.NextCreditID,
			FirstJournalID:     state.Cursors.NextJournalID,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandSimulatedCredit, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executePrepareFundsMode(cmd Command, args PrepareFundsModeArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandPrepareFundsMode, 0)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.PrepareFundsModeRequestHash(requestHashMeta(cmd), args.Reason, args.Actor)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanPrepareFundsMode(state, matching.PrepareFundsModeInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			Reason:             args.Reason,
			Actor:              args.Actor,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandPrepareFundsMode, meta: meta, createdAt: createdAt, plan: plan})
}

func (e *Engine) executeActivateFundsTrading(cmd Command, args ActivateFundsTradingArgs) Reply {
	meta, err := e.prepareManagementMeta(cmd, wal.CommandActivateFundsTrading, 0)
	if err != nil {
		return Reply{Err: err}
	}
	meta.RequestHash = ledger.ActivateFundsTradingRequestHash(requestHashMeta(cmd), args.Reason, args.Actor)
	createdAt := e.now()
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		return matching.PlanActivateFundsTrading(state, matching.ActivateFundsTradingInput{
			Meta:               meta,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			CreatedAt:          createdAt,
			Reason:             args.Reason,
			Actor:              args.Actor,
		})
	}
	return e.commitPrepared(preparedCommand{commandType: wal.CommandActivateFundsTrading, meta: meta, createdAt: createdAt, plan: plan})
}
