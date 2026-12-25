package matching

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

// ErrNoActiveSystemAccount is returned by PlanSimulatedCredit when the state
// contains no account matching Type=SYSTEM and Status=ACTIVE.
var ErrNoActiveSystemAccount = errors.New("matching: no active SYSTEM account")

type CreateAccountInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	AccountID          uint64
	AccountType        wal.AccountType
}

type ChangeAccountStatusInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	AccountID          uint64
	ExpectedStatus     string
	NewStatus          string
	Reason             string
	Actor              wal.Actor
}

type CreateAssetInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	AssetID            string
	Scale              uint8
}

type ChangeAssetStatusInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	AssetID            string
	ExpectedStatus     string
	NewStatus          string
	Reason             string
}

type PrepareFundsModeInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	Reason             string
	Actor              wal.Actor
}

type ActivateFundsTradingInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	Reason             string
	Actor              wal.Actor
}

type SimulatedCreditInput struct {
	Meta               CommandMeta
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	CreatedAt          int64
	AccountID          uint64
	AssetID            string
	Amount             int64
	FirstCreditID      uint64
	FirstJournalID     uint64
}

func validateManagementCreatedAt(createdAt int64) error {
	if createdAt < 0 {
		return fmt.Errorf("%w: createdAt must be >=0", ErrInvalidCommandMeta)
	}
	return nil
}

// validateManagementCommandMeta validates the shared management metadata
// contract. Commands with requireAccount=true require Meta.AccountID >= 1 and
// equal to the command target account; all other management commands require
// Meta.AccountID == 0.
func validateManagementCommandMeta(meta CommandMeta, scope wal.CommandType, requireAccount bool, targetAccountID uint64) error {
	if meta.Scope != scope {
		return fmt.Errorf("%w: scope %q != %q", ErrInvalidCommandMeta, meta.Scope, scope)
	}
	if requireAccount {
		if meta.AccountID == 0 {
			return fmt.Errorf("%w: accountId must be >=1 for %s", ErrInvalidCommandMeta, scope)
		}
		if meta.AccountID != targetAccountID {
			return fmt.Errorf("%w: accountId %d != target accountId %d", ErrInvalidCommandMeta, meta.AccountID, targetAccountID)
		}
	} else if meta.AccountID != 0 {
		return fmt.Errorf("%w: accountId must be 0 for %s", ErrInvalidCommandMeta, scope)
	}
	if err := validateCommandMetaIdentity(meta.ClientID, meta.IdempotencyKey, meta.RequestID); err != nil {
		return err
	}
	if meta.RequestHash == ([32]byte{}) {
		return fmt.Errorf("%w: requestHash must be non-zero", ErrInvalidCommandMeta)
	}
	return nil
}

func verifyManagementRequestHash(meta CommandMeta, computed [32]byte, command wal.CommandType) error {
	if meta.RequestHash != computed {
		return fmt.Errorf("%w: %s requestHash does not match command fields", ErrRequestHashMismatch, command)
	}
	return nil
}

func validManagementAccountType(value wal.AccountType) bool {
	return value == wal.AccountUser || value == wal.AccountSystem
}

func validManagementAccountStatus(value string) bool {
	return value == string(wal.AccountActive) || value == string(wal.AccountFrozen)
}

func validManagementAssetStatus(value string) bool {
	return value == string(wal.AssetActive) || value == string(wal.AssetDisabled)
}

func validManagementActor(value wal.Actor) bool {
	return value == wal.ActorClient || value == wal.ActorSystem
}

func managementAccountVersionChange(accountID, sequence uint64) (wal.AccountVersionChange, error) {
	if sequence == math.MaxUint64 {
		return wal.AccountVersionChange{}, fmt.Errorf("%w: account %d sequence exhausted", ledger.ErrAccountVersionMismatch, accountID)
	}
	return wal.AccountVersionChange{
		AccountID: accountID, ExpectedSequence: sequence, NewSequence: sequence + 1,
	}, nil
}

func simulatedCreditVersionChanges(accounts map[uint64]ledger.Account, ids ...uint64) ([]wal.AccountVersionChange, error) {
	seen := make(map[uint64]bool, len(ids))
	unique := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	sort.Slice(unique, func(i, j int) bool { return unique[i] < unique[j] })
	changes := make([]wal.AccountVersionChange, 0, len(unique))
	for _, id := range unique {
		account, ok := accounts[id]
		if !ok {
			return nil, fmt.Errorf("%w: %d", ledger.ErrAccountNotFound, id)
		}
		change, err := managementAccountVersionChange(id, account.Sequence)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

type globalEventBuilder struct {
	events       []wal.Event
	nextEventSeq uint64
	timestamp    int64
}

func (b *globalEventBuilder) add(eventType wal.EventType, payload wal.EventPayload) error {
	if b.nextEventSeq == 0 {
		return fmt.Errorf("%w: event sequence exhausted", ErrCursorMismatch)
	}
	event := wal.Event{
		Type: eventType,
		Data: wal.EventEnvelope{
			EventSequence: b.nextEventSeq,
			EventType:     eventType,
			Scope:         wal.ScopeGlobal,
			Market:        "",
			Timestamp:     b.timestamp,
			Payload:       payload,
		},
	}
	b.events = append(b.events, event)
	b.nextEventSeq++
	return nil
}

func buildManagementBatch(meta CommandMeta, command wal.CommandType, walSequence, commandSequence uint64,
	createdAt int64, events []wal.Event, changes []wal.AccountVersionChange, resultKind wal.ResultKind,
	managementResult *wal.ManagementResult) (wal.EventBatch, error) {
	if len(events) == 0 {
		return wal.EventBatch{}, fmt.Errorf("%w: management batch requires events", ErrInvalidCommandMeta)
	}
	if err := validateCommandMetaIdentity(meta.ClientID, meta.IdempotencyKey, meta.RequestID); err != nil {
		return wal.EventBatch{}, err
	}
	if meta.RequestHash == ([32]byte{}) {
		return wal.EventBatch{}, fmt.Errorf("%w: requestHash must be non-zero", ErrInvalidCommandMeta)
	}
	if managementResult == nil {
		return wal.EventBatch{}, fmt.Errorf("%w: managementResult missing", ErrInvalidCommandMeta)
	}
	copiedEvents := make([]wal.Event, len(events))
	copy(copiedEvents, events)
	copiedChanges := make([]wal.AccountVersionChange, len(changes))
	copy(copiedChanges, changes)
	key := meta.IdempotencyKey
	start := copiedEvents[0].Data.EventSequence
	end := copiedEvents[len(copiedEvents)-1].Data.EventSequence
	return wal.EventBatch{
		WALSequence:     walSequence,
		CommandSequence: commandSequence,
		CommandType:     command,
		RequestID:       meta.RequestID,
		IdempotencyKey:  &key,
		Events:          copiedEvents,
		CreatedAt:       createdAt,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID:                meta.ClientID,
			Key:                     key,
			Scope:                   command,
			RequestHash:             meta.RequestHash,
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			OrderID:                 nil,
			MatchesSummary:          nil,
			ManagementResult:        managementResult,
			WALSequence:             walSequence,
			EventSequenceStart:      start,
			EventSequenceEnd:        end,
			CommandSequence:         commandSequence,
			CreatedAt:               createdAt,
			ExpiresAt:               nil,
			RetentionPolicy:         wal.RetentionPolicyPermanent,
			ResultKind:              resultKind,
		},
		AccountVersionChanges: copiedChanges,
	}, nil
}

func PlanCreateAccount(state *ledger.StateStore, in CreateAccountInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandCreateAccount, true, in.AccountID); err != nil {
		return wal.EventBatch{}, err
	}
	if in.AccountID == 0 {
		return wal.EventBatch{}, fmt.Errorf("%w: accountId must be >=1", ledger.ErrInvalidBatch)
	}
	if !validManagementAccountType(in.AccountType) {
		return wal.EventBatch{}, fmt.Errorf("%w: accountType %q", ledger.ErrInvalidBatch, in.AccountType)
	}
	computed := ledger.CreateAccountRequestHash(requestHashMeta(in.Meta), in.AccountID, in.AccountType)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandCreateAccount); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if _, exists := state.Accounts[in.AccountID]; exists {
		return wal.EventBatch{}, fmt.Errorf("%w: %d", ledger.ErrAccountExists, in.AccountID)
	}
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventAccountCreated, &wal.AccountCreatedPayload{
		AccountID: in.AccountID, AccountType: in.AccountType, Status: wal.AccountActive, CreatedAt: in.CreatedAt,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	accountID := in.AccountID
	accountType := in.AccountType
	result := &wal.ManagementResult{AccountID: &accountID, AccountType: &accountType}
	return buildManagementBatch(in.Meta, wal.CommandCreateAccount, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{}, wal.ResultAccountCreated, result)
}

func PlanChangeAccountStatus(state *ledger.StateStore, in ChangeAccountStatusInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandChangeAccountStatus, true, in.AccountID); err != nil {
		return wal.EventBatch{}, err
	}
	if !validManagementAccountStatus(in.ExpectedStatus) {
		return wal.EventBatch{}, fmt.Errorf("%w: expectedStatus %q", ledger.ErrInvalidBatch, in.ExpectedStatus)
	}
	if !validManagementAccountStatus(in.NewStatus) {
		return wal.EventBatch{}, fmt.Errorf("%w: newStatus %q", ledger.ErrInvalidBatch, in.NewStatus)
	}
	if in.Reason == "" {
		return wal.EventBatch{}, fmt.Errorf("%w: account status reason empty", ledger.ErrInvalidBatch)
	}
	if !validManagementActor(in.Actor) {
		return wal.EventBatch{}, fmt.Errorf("%w: actor %q", ledger.ErrInvalidBatch, in.Actor)
	}
	computed := ledger.ChangeAccountStatusRequestHash(requestHashMeta(in.Meta), in.AccountID, in.ExpectedStatus, in.NewStatus, in.Reason, in.Actor)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandChangeAccountStatus); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if in.ExpectedStatus == in.NewStatus {
		return wal.EventBatch{}, fmt.Errorf("%w: account %d status unchanged", ledger.ErrInvalidTransition, in.AccountID)
	}
	account, exists := state.Accounts[in.AccountID]
	if !exists {
		return wal.EventBatch{}, fmt.Errorf("%w: %d", ledger.ErrAccountNotFound, in.AccountID)
	}
	if string(account.Status) != in.ExpectedStatus {
		return wal.EventBatch{}, fmt.Errorf("%w: account %d expected status %q got %q",
			ledger.ErrInvalidTransition, in.AccountID, in.ExpectedStatus, account.Status)
	}
	change, err := managementAccountVersionChange(in.AccountID, account.Sequence)
	if err != nil {
		return wal.EventBatch{}, err
	}
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventAccountStatusChanged, &wal.AccountStatusChangedPayload{
		AccountID:      in.AccountID,
		ExpectedStatus: wal.AccountStatus(in.ExpectedStatus),
		NewStatus:      wal.AccountStatus(in.NewStatus),
		Reason:         in.Reason,
		Actor:          in.Actor,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	accountID := in.AccountID
	previous := in.ExpectedStatus
	next := in.NewStatus
	result := &wal.ManagementResult{AccountID: &accountID, PreviousStatus: &previous, NewStatus: &next}
	return buildManagementBatch(in.Meta, wal.CommandChangeAccountStatus, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{change}, wal.ResultAccountStatusChanged, result)
}

func PlanCreateAsset(state *ledger.StateStore, in CreateAssetInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandCreateAsset, false, 0); err != nil {
		return wal.EventBatch{}, err
	}
	if !ledger.ValidAssetID(in.AssetID) {
		return wal.EventBatch{}, fmt.Errorf("%w: invalid assetId %q", ErrInvalidCommandMeta, in.AssetID)
	}
	if in.Scale > 18 {
		return wal.EventBatch{}, fmt.Errorf("%w: asset scale %d", ledger.ErrInvalidBatch, in.Scale)
	}
	computed := ledger.CreateAssetRequestHash(requestHashMeta(in.Meta), in.AssetID, in.Scale)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandCreateAsset); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if _, exists := state.Assets[in.AssetID]; exists {
		return wal.EventBatch{}, fmt.Errorf("%w: %q", ledger.ErrAssetExists, in.AssetID)
	}
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventAssetCreated, &wal.AssetCreatedPayload{
		AssetID: in.AssetID, Scale: in.Scale, Status: wal.AssetActive, CreatedAt: in.CreatedAt,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	assetID := in.AssetID
	scale := in.Scale
	result := &wal.ManagementResult{AssetID: &assetID, Scale: &scale}
	return buildManagementBatch(in.Meta, wal.CommandCreateAsset, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{}, wal.ResultAssetCreated, result)
}

func PlanChangeAssetStatus(state *ledger.StateStore, in ChangeAssetStatusInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandChangeAssetStatus, false, 0); err != nil {
		return wal.EventBatch{}, err
	}
	if !ledger.ValidAssetID(in.AssetID) {
		return wal.EventBatch{}, fmt.Errorf("%w: invalid assetId %q", ErrInvalidCommandMeta, in.AssetID)
	}
	if !validManagementAssetStatus(in.ExpectedStatus) {
		return wal.EventBatch{}, fmt.Errorf("%w: expectedStatus %q", ledger.ErrInvalidBatch, in.ExpectedStatus)
	}
	if !validManagementAssetStatus(in.NewStatus) {
		return wal.EventBatch{}, fmt.Errorf("%w: newStatus %q", ledger.ErrInvalidBatch, in.NewStatus)
	}
	if in.Reason == "" {
		return wal.EventBatch{}, fmt.Errorf("%w: asset status reason empty", ledger.ErrInvalidBatch)
	}
	computed := ledger.ChangeAssetStatusRequestHash(requestHashMeta(in.Meta), in.AssetID, in.ExpectedStatus, in.NewStatus, in.Reason)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandChangeAssetStatus); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if in.ExpectedStatus == in.NewStatus {
		return wal.EventBatch{}, fmt.Errorf("%w: asset %q status unchanged", ledger.ErrInvalidTransition, in.AssetID)
	}
	asset, exists := state.Assets[in.AssetID]
	if !exists {
		return wal.EventBatch{}, fmt.Errorf("%w: %q", ledger.ErrAssetNotFound, in.AssetID)
	}
	if string(asset.Status) != in.ExpectedStatus {
		return wal.EventBatch{}, fmt.Errorf("%w: asset %q expected status %q got %q",
			ledger.ErrInvalidTransition, in.AssetID, in.ExpectedStatus, asset.Status)
	}
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventAssetStatusChanged, &wal.AssetStatusChangedPayload{
		AssetID:        in.AssetID,
		ExpectedStatus: wal.AssetStatus(in.ExpectedStatus),
		NewStatus:      wal.AssetStatus(in.NewStatus),
		Reason:         in.Reason,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	assetID := in.AssetID
	previous := in.ExpectedStatus
	next := in.NewStatus
	result := &wal.ManagementResult{AssetID: &assetID, PreviousStatus: &previous, NewStatus: &next}
	return buildManagementBatch(in.Meta, wal.CommandChangeAssetStatus, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{}, wal.ResultAssetStatusChanged, result)
}

func validateFundsControlState(state *ledger.StateStore) error {
	if state.Control.ConfigHash != ledger.MarketsConfigHash(state.Markets) {
		return fmt.Errorf("%w: control configHash does not match markets", ledger.ErrInvalidState)
	}
	return nil
}

func PlanPrepareFundsMode(state *ledger.StateStore, in PrepareFundsModeInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandPrepareFundsMode, false, 0); err != nil {
		return wal.EventBatch{}, err
	}
	if in.Reason == "" {
		return wal.EventBatch{}, fmt.Errorf("%w: prepare funds mode reason empty", ledger.ErrInvalidBatch)
	}
	if !validManagementActor(in.Actor) {
		return wal.EventBatch{}, fmt.Errorf("%w: actor %q", ledger.ErrInvalidBatch, in.Actor)
	}
	computed := ledger.PrepareFundsModeRequestHash(requestHashMeta(in.Meta), in.Reason, in.Actor)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandPrepareFundsMode); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateFundsControlState(state); err != nil {
		return wal.EventBatch{}, err
	}
	if state.Control.FundsModeEnabled || state.Control.FundsTradingEnabled {
		return wal.EventBatch{}, fmt.Errorf("%w: funds mode already enabled", ledger.ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 {
		return wal.EventBatch{}, fmt.Errorf("%w: controlVersion exhausted", ledger.ErrInvalidTransition)
	}
	nextVersion := state.Control.ControlVersion + 1
	configHash := state.Control.ConfigHash
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        nextVersion,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            configHash,
		Reason:                in.Reason,
		Actor:                 in.Actor,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	fundsMode := true
	fundsTrading := false
	result := &wal.ManagementResult{
		ControlVersion:      &nextVersion,
		ConfigHash:          &configHash,
		FundsModeEnabled:    &fundsMode,
		FundsTradingEnabled: &fundsTrading,
	}
	return buildManagementBatch(in.Meta, wal.CommandPrepareFundsMode, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{}, wal.ResultFundsModePrepared, result)
}

func PlanActivateFundsTrading(state *ledger.StateStore, in ActivateFundsTradingInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandActivateFundsTrading, false, 0); err != nil {
		return wal.EventBatch{}, err
	}
	if in.Reason == "" {
		return wal.EventBatch{}, fmt.Errorf("%w: activate funds trading reason empty", ledger.ErrInvalidBatch)
	}
	if !validManagementActor(in.Actor) {
		return wal.EventBatch{}, fmt.Errorf("%w: actor %q", ledger.ErrInvalidBatch, in.Actor)
	}
	computed := ledger.ActivateFundsTradingRequestHash(requestHashMeta(in.Meta), in.Reason, in.Actor)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandActivateFundsTrading); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateFundsControlState(state); err != nil {
		return wal.EventBatch{}, err
	}
	if !state.Control.FundsModeEnabled || state.Control.FundsTradingEnabled {
		return wal.EventBatch{}, fmt.Errorf("%w: funds trading activation requires funds mode only", ledger.ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 {
		return wal.EventBatch{}, fmt.Errorf("%w: controlVersion exhausted", ledger.ErrInvalidTransition)
	}
	nextVersion := state.Control.ControlVersion + 1
	configHash := state.Control.ConfigHash
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        nextVersion,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            configHash,
		Reason:                in.Reason,
		Actor:                 in.Actor,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	fundsMode := true
	fundsTrading := true
	result := &wal.ManagementResult{
		ControlVersion:      &nextVersion,
		ConfigHash:          &configHash,
		FundsModeEnabled:    &fundsMode,
		FundsTradingEnabled: &fundsTrading,
	}
	return buildManagementBatch(in.Meta, wal.CommandActivateFundsTrading, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, []wal.AccountVersionChange{}, wal.ResultFundsTradingActivated, result)
}

// selectActiveSystemAccount scans every account and returns the smallest
// AccountID matching Type=SYSTEM and Status=ACTIVE. It never depends on map
// iteration order and does not return early on the first match.
func selectActiveSystemAccount(state *ledger.StateStore) (uint64, error) {
	var selected uint64
	found := false
	for accountID, account := range state.Accounts {
		if account.Type != wal.AccountSystem || account.Status != wal.AccountActive {
			continue
		}
		if !found || accountID < selected {
			selected = accountID
			found = true
		}
	}
	if !found {
		return 0, fmt.Errorf("%w: no account matches type=SYSTEM status=ACTIVE", ErrNoActiveSystemAccount)
	}
	return selected, nil
}

func PlanSimulatedCredit(state *ledger.StateStore, in SimulatedCreditInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if err := validateManagementCreatedAt(in.CreatedAt); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateManagementCommandMeta(in.Meta, wal.CommandSimulatedCredit, true, in.AccountID); err != nil {
		return wal.EventBatch{}, err
	}
	if !ledger.ValidAssetID(in.AssetID) {
		return wal.EventBatch{}, fmt.Errorf("%w: invalid assetId %q", ErrInvalidCommandMeta, in.AssetID)
	}
	if in.Amount <= 0 {
		return wal.EventBatch{}, fmt.Errorf("%w: simulated credit amount must be >0", ledger.ErrInvalidBatch)
	}
	computed := ledger.SimulatedCreditRequestHash(requestHashMeta(in.Meta), in.AccountID, in.AssetID, in.Amount)
	if err := verifyManagementRequestHash(in.Meta, computed, wal.CommandSimulatedCredit); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return wal.EventBatch{}, err
	}
	if in.FirstCreditID != state.Cursors.NextCreditID {
		return wal.EventBatch{}, fmt.Errorf("%w: firstCreditId %d != nextCreditId %d",
			ErrCursorMismatch, in.FirstCreditID, state.Cursors.NextCreditID)
	}
	if in.FirstJournalID != state.Cursors.NextJournalID {
		return wal.EventBatch{}, fmt.Errorf("%w: firstJournalId %d != nextJournalId %d",
			ErrCursorMismatch, in.FirstJournalID, state.Cursors.NextJournalID)
	}
	if in.FirstCreditID == 0 || in.FirstCreditID == math.MaxUint64 {
		return wal.EventBatch{}, fmt.Errorf("%w: creditId cursor %d out of range", ErrCursorMismatch, in.FirstCreditID)
	}
	if in.FirstJournalID == 0 || in.FirstJournalID == math.MaxUint64 {
		return wal.EventBatch{}, fmt.Errorf("%w: journalId cursor %d out of range", ErrCursorMismatch, in.FirstJournalID)
	}
	if in.FirstEventSequence == math.MaxUint64 {
		return wal.EventBatch{}, fmt.Errorf("%w: event sequence exhausted for two-event credit", ErrCursorMismatch)
	}
	if !state.Control.FundsModeEnabled {
		return wal.EventBatch{}, ledger.ErrFundsModeDisabled
	}
	creditAccount, ok := state.Accounts[in.AccountID]
	if !ok {
		return wal.EventBatch{}, fmt.Errorf("%w: %d", ledger.ErrAccountNotFound, in.AccountID)
	}
	if creditAccount.Type != wal.AccountUser || creditAccount.Status != wal.AccountActive {
		return wal.EventBatch{}, fmt.Errorf("%w: credit account %d must be ACTIVE USER", ledger.ErrInvalidTransition, in.AccountID)
	}
	asset, ok := state.Assets[in.AssetID]
	if !ok {
		return wal.EventBatch{}, fmt.Errorf("%w: %q", ledger.ErrAssetNotFound, in.AssetID)
	}
	if asset.Status != wal.AssetActive {
		return wal.EventBatch{}, fmt.Errorf("%w: asset %q is not ACTIVE", ledger.ErrInvalidTransition, in.AssetID)
	}
	systemAccountID, err := selectActiveSystemAccount(state)
	if err != nil {
		return wal.EventBatch{}, err
	}
	changes, err := simulatedCreditVersionChanges(state.Accounts, in.AccountID, systemAccountID)
	if err != nil {
		return wal.EventBatch{}, err
	}
	events := &globalEventBuilder{nextEventSeq: in.FirstEventSequence, timestamp: in.CreatedAt}
	if err := events.add(wal.EventSimulatedCreditApplied, &wal.SimulatedCreditAppliedPayload{
		CreditID:      in.FirstCreditID,
		AccountID:     in.AccountID,
		AssetID:       in.AssetID,
		Amount:        in.Amount,
		JournalID:     in.FirstJournalID,
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      in.FirstCreditID,
		SourceOrdinal: 1,
		RequestID:     in.Meta.RequestID,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	if err := events.add(wal.EventJournalPosted, &wal.JournalPostedPayload{
		JournalID:     in.FirstJournalID,
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      in.FirstCreditID,
		SourceOrdinal: 1,
		AssetID:       in.AssetID,
		ReservationID: 0,
		Postings: []wal.Posting{
			{
				AccountID:         systemAccountID,
				LedgerAccountCode: wal.LedgerExternalClearing,
				AssetID:           in.AssetID,
				Direction:         wal.DirectionDebit,
				Amount:            in.Amount,
			},
			{
				AccountID:         in.AccountID,
				LedgerAccountCode: wal.LedgerUserAvailable,
				AssetID:           in.AssetID,
				Direction:         wal.DirectionCredit,
				Amount:            in.Amount,
			},
		},
	}); err != nil {
		return wal.EventBatch{}, err
	}
	creditID := in.FirstCreditID
	journalID := in.FirstJournalID
	accountID := in.AccountID
	assetID := in.AssetID
	amount := in.Amount
	result := &wal.ManagementResult{
		CreditID: &creditID, JournalID: &journalID, AccountID: &accountID,
		AssetID: &assetID, Amount: &amount,
	}
	return buildManagementBatch(in.Meta, wal.CommandSimulatedCredit, in.WALSequence, in.CommandSequence,
		in.CreatedAt, events.events, changes, wal.ResultCreditApplied, result)
}
