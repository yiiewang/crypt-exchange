package ledger

import (
	"fmt"
	"math"

	"github.com/cloakscn/crypto-exchange/wal"
)

// ApplyBatch applies one supported management EventBatch as a pure candidate
// transformation. It never mutates current and never performs WAL I/O.
func ApplyBatch(current *StateStore, batch wal.EventBatch, expected uint64) (*StateStore, error) {
	if current == nil {
		return nil, ErrNilState
	}
	if err := current.validateInvariants(); err != nil {
		return nil, err
	}
	if expected == 0 {
		return nil, fmt.Errorf("%w: expected must be >=1", ErrInvalidBatch)
	}
	if batch.WALSequence != expected {
		return nil, fmt.Errorf("%w: batch walSequence %d != expected %d", ErrInvalidBatch, batch.WALSequence, expected)
	}
	if batch.AccountVersionChanges == nil {
		return nil, fmt.Errorf("%w: accountVersionChanges missing", ErrInvalidBatch)
	}
	if len(batch.Events) != 1 {
		return nil, fmt.Errorf("%w: expected exactly one event, got %d", ErrInvalidBatch, len(batch.Events))
	}
	if batch.IdempotencyResult == nil {
		return nil, fmt.Errorf("%w: idempotencyResult missing", ErrInvalidBatch)
	}

	event := batch.Events[0]
	if event.Type != event.Data.EventType {
		return nil, fmt.Errorf("%w: event type %q != envelope eventType %q", ErrInvalidBatch, event.Type, event.Data.EventType)
	}
	if event.Data.EventSequence == 0 {
		return nil, fmt.Errorf("%w: eventSequence must be >=1", ErrInvalidBatch)
	}
	if batch.IdempotencyResult.EventSequenceStart != event.Data.EventSequence ||
		batch.IdempotencyResult.EventSequenceEnd != event.Data.EventSequence {
		return nil, fmt.Errorf("%w: idempotency event sequence range does not match event", ErrInvalidBatch)
	}
	if event.Data.Scope != wal.ScopeGlobal || event.Data.Market != "" {
		return nil, fmt.Errorf("%w: %s must be GLOBAL with empty market", ErrInvalidBatch, event.Type)
	}
	if err := validateCommandEvent(batch.CommandType, event.Type); err != nil {
		return nil, err
	}

	working := current.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	affected, err := applyManagementEvent(working, event)
	if err != nil {
		return nil, err
	}
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func validateCommandEvent(command wal.CommandType, eventType wal.EventType) error {
	want, ok := commandEventType(command)
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnsupportedCommand, command)
	}
	if eventType != want {
		return fmt.Errorf("%w: command %q requires %q, got %q", ErrInvalidBatch, command, want, eventType)
	}
	return nil
}

func commandEventType(command wal.CommandType) (wal.EventType, bool) {
	switch command {
	case wal.CommandCreateAccount:
		return wal.EventAccountCreated, true
	case wal.CommandChangeAccountStatus:
		return wal.EventAccountStatusChanged, true
	case wal.CommandCreateAsset:
		return wal.EventAssetCreated, true
	case wal.CommandChangeAssetStatus:
		return wal.EventAssetStatusChanged, true
	case wal.CommandPrepareFundsMode:
		return wal.EventFundsModePrepared, true
	case wal.CommandActivateFundsTrading:
		return wal.EventFundsTradingActivated, true
	default:
		return "", false
	}
}

func applyManagementEvent(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	switch event.Type {
	case wal.EventAccountCreated:
		return applyAccountCreated(state, event)
	case wal.EventAccountStatusChanged:
		return applyAccountStatusChanged(state, event)
	case wal.EventAssetCreated:
		return applyAssetCreated(state, event)
	case wal.EventAssetStatusChanged:
		return applyAssetStatusChanged(state, event)
	case wal.EventFundsModePrepared:
		return applyFundsModePrepared(state, event)
	case wal.EventFundsTradingActivated:
		return applyFundsTradingActivated(state, event)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedEvent, event.Type)
	}
}

func applyAccountCreated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AccountCreatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AccountCreated payload type", ErrInvalidBatch)
	}
	if payload.AccountID == 0 {
		return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidBatch)
	}
	if !validAccountType(payload.AccountType) {
		return nil, fmt.Errorf("%w: accountType %q", ErrInvalidBatch, payload.AccountType)
	}
	if payload.Status != wal.AccountActive {
		return nil, fmt.Errorf("%w: AccountCreated status must be ACTIVE", ErrInvalidBatch)
	}
	if payload.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: AccountCreated createdAt negative", ErrInvalidBatch)
	}
	if _, exists := state.Accounts[payload.AccountID]; exists {
		return nil, fmt.Errorf("%w: %d", ErrAccountExists, payload.AccountID)
	}
	state.Accounts[payload.AccountID] = Account{
		AccountID:            payload.AccountID,
		Type:                 payload.AccountType,
		Status:               payload.Status,
		Sequence:             1,
		CreatedEventSequence: event.Data.EventSequence,
	}
	return map[uint64]uint64{}, nil
}

func applyAccountStatusChanged(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AccountStatusChangedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AccountStatusChanged payload type", ErrInvalidBatch)
	}
	if payload.AccountID == 0 {
		return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidBatch)
	}
	account, exists := state.Accounts[payload.AccountID]
	if !exists {
		return nil, fmt.Errorf("%w: %d", ErrAccountNotFound, payload.AccountID)
	}
	if !validAccountStatus(payload.ExpectedStatus) || !validAccountStatus(payload.NewStatus) {
		return nil, fmt.Errorf("%w: account status enum", ErrInvalidBatch)
	}
	if account.Status != payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: account %d expected status %q got %q",
			ErrInvalidTransition, payload.AccountID, payload.ExpectedStatus, account.Status)
	}
	if payload.NewStatus == payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: account %d status unchanged", ErrInvalidTransition, payload.AccountID)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: AccountStatusChanged reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	account.Status = payload.NewStatus
	state.Accounts[payload.AccountID] = account
	return map[uint64]uint64{payload.AccountID: account.Sequence}, nil
}

func applyAssetCreated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AssetCreatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AssetCreated payload type", ErrInvalidBatch)
	}
	if !validAssetID(payload.AssetID) {
		return nil, fmt.Errorf("%w: assetId %q", ErrInvalidBatch, payload.AssetID)
	}
	if payload.Scale > 18 {
		return nil, fmt.Errorf("%w: asset scale %d", ErrInvalidBatch, payload.Scale)
	}
	if payload.Status != wal.AssetActive {
		return nil, fmt.Errorf("%w: AssetCreated status must be ACTIVE", ErrInvalidBatch)
	}
	if payload.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: AssetCreated createdAt negative", ErrInvalidBatch)
	}
	if _, exists := state.Assets[payload.AssetID]; exists {
		return nil, fmt.Errorf("%w: %q", ErrAssetExists, payload.AssetID)
	}
	state.Assets[payload.AssetID] = Asset{
		AssetID:              payload.AssetID,
		Scale:                payload.Scale,
		Status:               payload.Status,
		CreatedEventSequence: event.Data.EventSequence,
	}
	return map[uint64]uint64{}, nil
}

func applyAssetStatusChanged(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AssetStatusChangedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AssetStatusChanged payload type", ErrInvalidBatch)
	}
	if !validAssetID(payload.AssetID) {
		return nil, fmt.Errorf("%w: assetId %q", ErrInvalidBatch, payload.AssetID)
	}
	asset, exists := state.Assets[payload.AssetID]
	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrAssetNotFound, payload.AssetID)
	}
	if !validAssetStatus(payload.ExpectedStatus) || !validAssetStatus(payload.NewStatus) {
		return nil, fmt.Errorf("%w: asset status enum", ErrInvalidBatch)
	}
	if asset.Status != payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: asset %q expected status %q got %q",
			ErrInvalidTransition, payload.AssetID, payload.ExpectedStatus, asset.Status)
	}
	if payload.NewStatus == payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: asset %q status unchanged", ErrInvalidTransition, payload.AssetID)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: AssetStatusChanged reason empty", ErrInvalidBatch)
	}
	asset.Status = payload.NewStatus
	state.Assets[payload.AssetID] = asset
	return map[uint64]uint64{}, nil
}

func applyFundsModePrepared(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.FundsModePreparedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: FundsModePrepared payload type", ErrInvalidBatch)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: FundsModePrepared reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	currentFlags := wal.Flags{
		FundsModeEnabled:    state.Control.FundsModeEnabled,
		FundsTradingEnabled: state.Control.FundsTradingEnabled,
	}
	wantPrevious := wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false}
	wantNext := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false}
	if currentFlags != wantPrevious || payload.ExpectedPreviousFlags != wantPrevious || payload.NewFlags != wantNext {
		return nil, fmt.Errorf("%w: FundsModePrepared flags", ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 || payload.ControlVersion != state.Control.ControlVersion+1 {
		return nil, fmt.Errorf("%w: FundsModePrepared controlVersion %d current %d",
			ErrInvalidTransition, payload.ControlVersion, state.Control.ControlVersion)
	}
	state.Control.ControlVersion = payload.ControlVersion
	state.Control.FundsModeEnabled = payload.NewFlags.FundsModeEnabled
	state.Control.FundsTradingEnabled = payload.NewFlags.FundsTradingEnabled
	state.Control.ConfigHash = payload.ConfigHash
	return map[uint64]uint64{}, nil
}

func applyFundsTradingActivated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.FundsTradingActivatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: FundsTradingActivated payload type", ErrInvalidBatch)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: FundsTradingActivated reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	currentFlags := wal.Flags{
		FundsModeEnabled:    state.Control.FundsModeEnabled,
		FundsTradingEnabled: state.Control.FundsTradingEnabled,
	}
	wantPrevious := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false}
	wantNext := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true}
	if currentFlags != wantPrevious || payload.ExpectedPreviousFlags != wantPrevious || payload.NewFlags != wantNext {
		return nil, fmt.Errorf("%w: FundsTradingActivated flags", ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 || payload.ControlVersion != state.Control.ControlVersion+1 {
		return nil, fmt.Errorf("%w: FundsTradingActivated controlVersion %d current %d",
			ErrInvalidTransition, payload.ControlVersion, state.Control.ControlVersion)
	}
	state.Control.ControlVersion = payload.ControlVersion
	state.Control.FundsModeEnabled = payload.NewFlags.FundsModeEnabled
	state.Control.FundsTradingEnabled = payload.NewFlags.FundsTradingEnabled
	state.Control.ConfigHash = payload.ConfigHash
	return map[uint64]uint64{}, nil
}

// applyAccountVersionChanges validates the exact affected account set and then
// applies sequence increments to the candidate store.
func applyAccountVersionChanges(state *StateStore, changes []wal.AccountVersionChange, affected map[uint64]uint64) error {
	if changes == nil {
		return fmt.Errorf("%w: accountVersionChanges missing", ErrInvalidBatch)
	}
	if len(changes) != len(affected) {
		return fmt.Errorf("%w: accountVersionChanges count %d want %d",
			ErrAccountVersionMismatch, len(changes), len(affected))
	}
	var previousID uint64
	for i, change := range changes {
		if i > 0 && change.AccountID <= previousID {
			return fmt.Errorf("%w: accountVersionChanges not strictly ascending at %d",
				ErrAccountVersionMismatch, i)
		}
		expected, ok := affected[change.AccountID]
		if !ok {
			return fmt.Errorf("%w: account %d not affected", ErrAccountVersionMismatch, change.AccountID)
		}
		account, ok := state.Accounts[change.AccountID]
		if !ok {
			return fmt.Errorf("%w: account %d not found", ErrAccountVersionMismatch, change.AccountID)
		}
		if account.Sequence != expected || change.ExpectedSequence != expected {
			return fmt.Errorf("%w: account %d expectedSequence %d current %d affected %d",
				ErrAccountVersionMismatch, change.AccountID, change.ExpectedSequence, account.Sequence, expected)
		}
		if expected == math.MaxUint64 || change.NewSequence != expected+1 {
			return fmt.Errorf("%w: account %d newSequence %d expected %d+1",
				ErrAccountVersionMismatch, change.AccountID, change.NewSequence, expected)
		}
		previousID = change.AccountID
	}
	for _, change := range changes {
		account := state.Accounts[change.AccountID]
		account.Sequence = change.NewSequence
		state.Accounts[change.AccountID] = account
	}
	return nil
}
