package engine

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/matching"
	"github.com/cloakscn/crypto-exchange/wal"
)

func defaultTestEngineConfig() EngineConfig {
	return EngineConfig{
		Markets: []ledger.MarketBinding{{
			Market: "ETH", BaseAssetID: "ETH", QuoteAssetID: "USDT",
			PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1,
		}},
		MaxIdempotencyEntries: 1024,
	}
}

func openEngineAt(t *testing.T, path string, cfg EngineConfig) *Engine {
	t.Helper()
	eng, err := OpenEngineWithConfig(path, cfg)
	if err != nil {
		t.Fatalf("OpenEngineWithConfig(%s): %v", path, err)
	}
	t.Cleanup(func() { _ = eng.CloseWithError() })
	return eng
}

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	eng, err := NewEngineWithConfig(defaultTestEngineConfig())
	if err != nil {
		t.Fatalf("NewEngineWithConfig: %v", err)
	}
	t.Cleanup(func() {
		if err := eng.CloseWithError(); err != nil {
			t.Errorf("CloseWithError: %v", err)
		}
	})
	return eng
}

func submitCommand(t *testing.T, eng *Engine, cmd Command) Reply {
	t.Helper()
	reply, err := eng.Submit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Submit(%d): %v", cmd.Type, err)
	}
	if reply.Err != nil {
		t.Fatalf("Submit(%d) reply error: %v", cmd.Type, reply.Err)
	}
	return reply
}

func submitCommandRaw(t *testing.T, eng *Engine, cmd Command) (Reply, error) {
	t.Helper()
	return eng.Submit(context.Background(), cmd)
}

func withMeta(cmd Command, index int) Command {
	cmd.ClientID = "boot-client"
	cmd.IdempotencyKey = fmt.Sprintf("boot-key-%d", index)
	cmd.RequestID = fmt.Sprintf("boot-req-%d", index)
	return cmd
}

func bootstrapCommands() []Command {
	return []Command{
		{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 1, AccountType: wal.AccountSystem}},
		{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}},
		{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 3, AccountType: wal.AccountUser}},
		{Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "ETH", Scale: 2}},
		{Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "USDT", Scale: 2}},
		{Type: CmdPrepareFundsMode, PrepareFundsMode: &PrepareFundsModeArgs{Reason: "prepare", Actor: wal.ActorSystem}},
		{Type: CmdActivateFundsTrading, ActivateFundsTrading: &ActivateFundsTradingArgs{Reason: "activate", Actor: wal.ActorSystem}},
		{Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 2, AssetID: "ETH", Amount: 1_000_000_000_000}},
		{Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 3, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 3, AssetID: "ETH", Amount: 1_000_000_000_000}},
	}
}

func bootstrapTrading(t *testing.T, eng *Engine) {
	t.Helper()
	for i, cmd := range bootstrapCommands() {
		reply := submitCommand(t, eng, withMeta(cmd, i+1))
		if reply.ManagementResult == nil {
			t.Fatalf("bootstrap command %d returned nil ManagementResult", cmd.Type)
		}
	}
}

func limitOrderCommand(accountID uint64, clientOrderID, key string, bid bool, priceTicks, qtyUnits int64) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type: LimitOrder, Bid: bid, Market: MarketETH, UseFixedPoint: true,
			PriceTicks: domain.PriceTicks(priceTicks), QtyUnits: domain.QtyUnits(qtyUnits),
			ClientOrderID: clientOrderID, AccountID: accountID,
		},
		IdempotencyKey: key,
		ClientID:       "client-test",
		RequestID:      "req-" + key,
	}
}

func marketOrderCommand(accountID uint64, clientOrderID, key string, bid bool, qtyUnits int64) Command {
	return Command{
		Type: CmdPlaceOrder,
		Place: &PlaceOrderArgs{
			Type: MarketOrder, Bid: bid, Market: MarketETH, UseFixedPoint: true,
			QtyUnits:      domain.QtyUnits(qtyUnits),
			ClientOrderID: clientOrderID, AccountID: accountID,
		},
		IdempotencyKey: key,
		ClientID:       "client-test",
		RequestID:      "req-" + key,
	}
}

func cancelOrderCommand(accountID, orderID uint64, market Market, key string) Command {
	return Command{
		Type:           CmdCancelOrder,
		Cancel:         &CancelOrderArgs{Market: market, OrderID: orderID, AccountID: accountID},
		IdempotencyKey: key,
		ClientID:       "client-test",
		RequestID:      "req-" + key,
	}
}

func TestStage36EngineManagementCommands(t *testing.T) {
	eng := newTestEngine(t)

	createSystem := withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 1, AccountType: wal.AccountSystem}}, 1)
	reply := submitCommand(t, eng, createSystem)
	if reply.ManagementResult == nil || reply.ManagementResult.AccountID == nil || *reply.ManagementResult.AccountID != 1 ||
		reply.ManagementResult.AccountType == nil || *reply.ManagementResult.AccountType != wal.AccountSystem {
		t.Fatalf("unexpected create account result: %+v", reply.ManagementResult)
	}
	if reply.OriginalResponseSummary == nil || reply.OriginalResponseSummary.HTTPStatus != 200 ||
		reply.OriginalResponseSummary.Outcome != "OK" || reply.OriginalResponseSummary.Message != "" {
		t.Fatalf("unexpected response summary: %+v", reply.OriginalResponseSummary)
	}
	if reply.OrderID != 0 || reply.MatchesSummary != nil || reply.IdempotentReplay {
		t.Fatalf("unexpected reply fields: %+v", reply)
	}

	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}}, 2))
	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 3, AccountType: wal.AccountUser}}, 3))

	freeze := withMeta(Command{Type: CmdChangeAccountStatus, ChangeAccountStatus: &ChangeAccountStatusArgs{
		AccountID: 3, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN", Reason: "risk", Actor: wal.ActorSystem,
	}}, 4)
	reply = submitCommand(t, eng, freeze)
	if reply.ManagementResult == nil || reply.ManagementResult.PreviousStatus == nil || *reply.ManagementResult.PreviousStatus != "ACTIVE" ||
		reply.ManagementResult.NewStatus == nil || *reply.ManagementResult.NewStatus != "FROZEN" {
		t.Fatalf("unexpected change account status result: %+v", reply.ManagementResult)
	}
	submitCommand(t, eng, withMeta(Command{Type: CmdChangeAccountStatus, ChangeAccountStatus: &ChangeAccountStatusArgs{
		AccountID: 3, ExpectedStatus: "FROZEN", NewStatus: "ACTIVE", Reason: "restore", Actor: wal.ActorSystem,
	}}, 5))

	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "ETH", Scale: 2}}, 6))
	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "USDT", Scale: 2}}, 7))
	submitCommand(t, eng, withMeta(Command{Type: CmdChangeAssetStatus, ChangeAssetStatus: &ChangeAssetStatusArgs{
		AssetID: "ETH", ExpectedStatus: "ACTIVE", NewStatus: "DISABLED", Reason: "maintenance",
	}}, 8))
	submitCommand(t, eng, withMeta(Command{Type: CmdChangeAssetStatus, ChangeAssetStatus: &ChangeAssetStatusArgs{
		AssetID: "ETH", ExpectedStatus: "DISABLED", NewStatus: "ACTIVE", Reason: "done",
	}}, 9))

	prepare := withMeta(Command{Type: CmdPrepareFundsMode, PrepareFundsMode: &PrepareFundsModeArgs{Reason: "prepare", Actor: wal.ActorSystem}}, 10)
	reply = submitCommand(t, eng, prepare)
	if reply.ManagementResult == nil || reply.ManagementResult.ControlVersion == nil || *reply.ManagementResult.ControlVersion != 1 ||
		reply.ManagementResult.FundsModeEnabled == nil || !*reply.ManagementResult.FundsModeEnabled ||
		reply.ManagementResult.FundsTradingEnabled == nil || *reply.ManagementResult.FundsTradingEnabled {
		t.Fatalf("unexpected prepare funds result: %+v", reply.ManagementResult)
	}
	activate := withMeta(Command{Type: CmdActivateFundsTrading, ActivateFundsTrading: &ActivateFundsTradingArgs{Reason: "activate", Actor: wal.ActorSystem}}, 11)
	reply = submitCommand(t, eng, activate)
	if reply.ManagementResult == nil || reply.ManagementResult.ControlVersion == nil || *reply.ManagementResult.ControlVersion != 2 ||
		reply.ManagementResult.FundsTradingEnabled == nil || !*reply.ManagementResult.FundsTradingEnabled {
		t.Fatalf("unexpected activate funds result: %+v", reply.ManagementResult)
	}

	credit := withMeta(Command{Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 5000}}, 12)
	reply = submitCommand(t, eng, credit)
	if reply.ManagementResult == nil || reply.ManagementResult.CreditID == nil || *reply.ManagementResult.CreditID != 1 ||
		reply.ManagementResult.JournalID == nil || *reply.ManagementResult.JournalID != 1 ||
		reply.ManagementResult.AccountID == nil || *reply.ManagementResult.AccountID != 2 ||
		reply.ManagementResult.AssetID == nil || *reply.ManagementResult.AssetID != "USDT" ||
		reply.ManagementResult.Amount == nil || *reply.ManagementResult.Amount != 5000 {
		t.Fatalf("unexpected simulated credit result: %+v", reply.ManagementResult)
	}

	state := eng.StateSnapshot()
	if state == nil {
		t.Fatal("nil state snapshot")
	}
	if _, ok := state.Accounts[1]; !ok {
		t.Fatal("system account missing")
	}
	if acct := state.Accounts[2]; acct.Type != wal.AccountUser || acct.Status != wal.AccountActive {
		t.Fatalf("unexpected account 2: %+v", acct)
	}
	if _, ok := state.Assets["ETH"]; !ok {
		t.Fatal("ETH asset missing")
	}
	if !state.Control.FundsModeEnabled || !state.Control.FundsTradingEnabled || state.Control.ControlVersion != 2 {
		t.Fatalf("unexpected control: %+v", state.Control)
	}
	if len(state.Credits) != 1 || len(state.Journals) != 1 || len(state.Reservations) != 0 || len(state.ReservationEntries) != 0 {
		t.Fatalf("unexpected credit/journal/reservation counts: credits=%d journals=%d reservations=%d entries=%d",
			len(state.Credits), len(state.Journals), len(state.Reservations), len(state.ReservationEntries))
	}
	journal := state.Journals[1]
	if journal.ReservationID != 0 || journal.SourceType != wal.JournalSimulatedCredit || len(journal.Postings) != 2 {
		t.Fatalf("unexpected credit journal: %+v", journal)
	}
	if journal.Postings[0].AccountID != 1 || journal.Postings[0].LedgerAccountCode != wal.LedgerExternalClearing ||
		journal.Postings[1].AccountID != 2 || journal.Postings[1].LedgerAccountCode != wal.LedgerUserAvailable {
		t.Fatalf("unexpected credit postings: %+v", journal.Postings)
	}
	if state.Cursors.NextCreditID != 2 || state.Cursors.NextJournalID != 2 {
		t.Fatalf("unexpected cursors: %+v", state.Cursors)
	}
	if state.Cursors.LastAppliedWALSequence != uint64(len(state.IdempotencyIndex)) {
		t.Fatalf("expected one WAL record per management command: wal=%d index=%d",
			state.Cursors.LastAppliedWALSequence, len(state.IdempotencyIndex))
	}
	if _, err := ledger.EncodeSnapshotPayload(state); err != nil {
		t.Fatalf("state invariants invalid: %v", err)
	}
	if got := reply.WALSequence; got != 12 {
		t.Fatalf("credit WALSequence = %d, want 12", got)
	}
}

func TestStage36ManagementIdempotentReplay(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)

	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 4, AccountType: wal.AccountUser}}, 50))
	change := withMeta(Command{Type: CmdChangeAccountStatus, ChangeAccountStatus: &ChangeAccountStatusArgs{
		AccountID: 4, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN", Reason: "risk", Actor: wal.ActorSystem,
	}}, 51)
	original := submitCommand(t, eng, change)
	originalResult := cloneManagementResult(original.ManagementResult)
	before := eng.StateSnapshot()

	replay := submitCommand(t, eng, change)
	if !replay.IdempotentReplay {
		t.Fatal("expected IdempotentReplay=true")
	}
	if replay.WALSequence != original.WALSequence || replay.CommandSequence != original.CommandSequence {
		t.Fatalf("replay sequences differ: original=%+v replay=%+v", original, replay)
	}
	if !reflect.DeepEqual(replay.ManagementResult, originalResult) {
		t.Fatalf("replay ManagementResult = %+v, want %+v", replay.ManagementResult, originalResult)
	}
	if replay.OriginalResponseSummary == nil || *replay.OriginalResponseSummary != *original.OriginalResponseSummary {
		t.Fatalf("replay response summary mismatch: %+v", replay.OriginalResponseSummary)
	}
	after := eng.StateSnapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("idempotent replay changed published state")
	}

	// Mutating returned ManagementResult must not affect the engine or next replay.
	*replay.ManagementResult.NewStatus = "MUTATED"
	*replay.ManagementResult.PreviousStatus = "MUTATED"
	*replay.OriginalResponseSummary = wal.ResponseSummary{HTTPStatus: 500, Outcome: "MUTATED"}
	next := submitCommand(t, eng, change)
	if !next.IdempotentReplay || !reflect.DeepEqual(next.ManagementResult, originalResult) {
		t.Fatalf("replay result corrupted after reply mutation: %+v", next.ManagementResult)
	}

	conflict := change
	conflict.ChangeAccountStatus = &ChangeAccountStatusArgs{
		AccountID: 4, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN", Reason: "different", Actor: wal.ActorSystem,
	}
	_, err := submitCommandRaw(t, eng, conflict)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict error = %v, want ErrIdempotencyConflict", err)
	}
	if !reflect.DeepEqual(after, eng.StateSnapshot()) {
		t.Fatal("rejected conflict changed state")
	}

	// Replaying CREATE_ACCOUNT after the account already exists still returns
	// the original persisted result because lookup precedes planning.
	createUser := withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 4, AccountType: wal.AccountUser}}, 50)
	replayCreate := submitCommand(t, eng, createUser)
	if !replayCreate.IdempotentReplay || replayCreate.ManagementResult == nil || *replayCreate.ManagementResult.AccountID != 4 {
		t.Fatalf("unexpected create account replay: %+v", replayCreate)
	}
}

func TestStage36ManagementRejectionsNoWAL(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	before := eng.StateSnapshot()

	// Duplicate CREATE_ACCOUNT (different key) is rejected by the planner.
	_, err := submitCommandRaw(t, eng, Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser},
		IdempotencyKey: "dup-account", ClientID: "client-test", RequestID: "req-dup-account",
	})
	if !errors.Is(err, ledger.ErrAccountExists) {
		t.Fatalf("duplicate account error = %v, want ErrAccountExists", err)
	}
	// Invalid asset ID.
	_, err = submitCommandRaw(t, eng, Command{
		Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "btc", Scale: 2},
		IdempotencyKey: "bad-asset", ClientID: "client-test", RequestID: "req-bad-asset",
	})
	if !errors.Is(err, matching.ErrInvalidCommandMeta) {
		t.Fatalf("invalid asset error = %v, want ErrInvalidCommandMeta", err)
	}
	// Funds mode already enabled.
	_, err = submitCommandRaw(t, eng, Command{
		Type: CmdPrepareFundsMode, PrepareFundsMode: &PrepareFundsModeArgs{Reason: "again", Actor: wal.ActorSystem},
		IdempotencyKey: "dup-prepare", ClientID: "client-test", RequestID: "req-dup-prepare",
	})
	if !errors.Is(err, ledger.ErrInvalidTransition) {
		t.Fatalf("duplicate prepare error = %v, want ErrInvalidTransition", err)
	}
	// Missing metadata.
	_, err = submitCommandRaw(t, eng, Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 9, AccountType: wal.AccountUser},
		ClientID: "client-test", RequestID: "req-missing-key",
	})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("missing metadata error = %v, want ErrInvalidCommand", err)
	}
	// Nil args.
	_, err = submitCommandRaw(t, eng, Command{
		Type: CmdCreateAccount, IdempotencyKey: "nil-args", ClientID: "client-test", RequestID: "req-nil-args",
	})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("nil args error = %v, want ErrInvalidCommand", err)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("rejected management commands changed state")
	}

	// Negative CreatedAt (injected clock) is a command-level rejection.
	eng.now = func() int64 { return -1 }
	_, err = submitCommandRaw(t, eng, Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 10, AccountType: wal.AccountUser},
		IdempotencyKey: "neg-time", ClientID: "client-test", RequestID: "req-neg-time",
	})
	if !errors.Is(err, matching.ErrInvalidCommandMeta) {
		t.Fatalf("negative createdAt error = %v, want ErrInvalidCommandMeta", err)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("negative createdAt command changed state")
	}
}

func TestStage36SimulatedCreditSystemAccountSelection(t *testing.T) {
	setup := func(t *testing.T, systemAccounts ...uint64) *Engine {
		t.Helper()
		eng := newTestEngine(t)
		i := 1
		submit := func(cmd Command) {
			cmd.ClientID = "setup"
			cmd.IdempotencyKey = fmt.Sprintf("select-key-%d", i)
			cmd.RequestID = fmt.Sprintf("select-req-%d", i)
			i++
			submitCommand(t, eng, cmd)
		}
		for _, id := range systemAccounts {
			submit(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: id, AccountType: wal.AccountSystem}})
		}
		submit(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}})
		submit(Command{Type: CmdCreateAsset, CreateAsset: &CreateAssetArgs{AssetID: "USDT", Scale: 2}})
		submit(Command{Type: CmdPrepareFundsMode, PrepareFundsMode: &PrepareFundsModeArgs{Reason: "prepare", Actor: wal.ActorSystem}})
		submit(Command{Type: CmdActivateFundsTrading, ActivateFundsTrading: &ActivateFundsTradingArgs{Reason: "activate", Actor: wal.ActorSystem}})
		return eng
	}
	credit := func(eng *Engine, key string) (Reply, error) {
		return submitCommandRaw(t, eng, Command{
			Type: CmdSimulatedCredit, SimulatedCredit: &SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 100},
			IdempotencyKey: key, ClientID: "client-test", RequestID: "req-" + key,
		})
	}

	eng := setup(t)
	before := eng.StateSnapshot()
	_, err := credit(eng, "no-system")
	if !errors.Is(err, matching.ErrNoActiveSystemAccount) {
		t.Fatalf("no SYSTEM error = %v, want ErrNoActiveSystemAccount", err)
	}
	if !reflect.DeepEqual(before, eng.StateSnapshot()) {
		t.Fatal("rejected credit changed state")
	}
	// Adding an active SYSTEM account allows the same not-yet-persisted key.
	submitCommand(t, eng, Command{
		Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 7, AccountType: wal.AccountSystem},
		IdempotencyKey: "add-system", ClientID: "client-test", RequestID: "req-add-system",
	})
	if _, err := credit(eng, "no-system"); err != nil {
		t.Fatalf("credit after SYSTEM created: %v", err)
	}

	eng = setup(t, 10, 5, 8)
	if _, err := credit(eng, "multi-system"); err != nil {
		t.Fatalf("multi SYSTEM credit: %v", err)
	}
	state := eng.StateSnapshot()
	if len(state.Journals) != 1 {
		t.Fatalf("journal count = %d, want 1", len(state.Journals))
	}
	journal := state.Journals[state.Cursors.NextJournalID-1]
	if journal.Postings[0].AccountID != 5 {
		t.Fatalf("selected SYSTEM account = %d, want minimum 5", journal.Postings[0].AccountID)
	}

	// Freeze the smallest SYSTEM account; next credit selects the next smallest (8).
	submitCommand(t, eng, Command{
		Type: CmdChangeAccountStatus, ChangeAccountStatus: &ChangeAccountStatusArgs{
			AccountID: 5, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN", Reason: "freeze", Actor: wal.ActorSystem,
		},
		IdempotencyKey: "freeze-5", ClientID: "client-test", RequestID: "req-freeze-5",
	})
	if _, err := credit(eng, "after-freeze"); err != nil {
		t.Fatalf("credit after freeze: %v", err)
	}
	state = eng.StateSnapshot()
	journalID := state.Cursors.NextJournalID - 1
	if got := state.Journals[journalID].Postings[0].AccountID; got != 8 {
		t.Fatalf("selected SYSTEM account after freeze = %d, want 8", got)
	}
}

func TestStage36CancelOrderIDBoundaries(t *testing.T) {
	eng := newTestEngine(t)
	bootstrapTrading(t, eng)
	place := submitCommand(t, eng, limitOrderCommand(2, "rest-cancel", "place-cancel", false, 1_000_000, 100))
	if place.OrderID != 1 {
		t.Fatalf("placed order id = %d, want 1", place.OrderID)
	}
	beforeCancel := eng.StateSnapshot()

	// OrderID=0 is a command-level rejection with no WAL/index change.
	_, err := submitCommandRaw(t, eng, cancelOrderCommand(2, 0, MarketETH, "cancel-zero"))
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("cancel 0 error = %v, want ErrOrderNotFound", err)
	}
	if !reflect.DeepEqual(beforeCancel, eng.StateSnapshot()) {
		t.Fatal("cancel OrderID=0 changed state")
	}
	// Wrong account cannot cancel.
	_, err = submitCommandRaw(t, eng, cancelOrderCommand(3, 1, MarketETH, "cancel-wrong-account"))
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("wrong account cancel error = %v, want ErrOrderNotFound", err)
	}
	if !reflect.DeepEqual(beforeCancel, eng.StateSnapshot()) {
		t.Fatal("wrong account cancel changed state")
	}

	cancel := cancelOrderCommand(2, 1, MarketETH, "cancel-1")
	first := submitCommand(t, eng, cancel)
	if first.OrderID != 1 {
		t.Fatalf("cancel reply OrderID = %d, want 1", first.OrderID)
	}
	afterCancel := eng.StateSnapshot()
	replay := submitCommand(t, eng, cancel)
	if !replay.IdempotentReplay || replay.OrderID != 1 {
		t.Fatalf("unexpected cancel replay: %+v", replay)
	}
	if !reflect.DeepEqual(afterCancel, eng.StateSnapshot()) {
		t.Fatal("cancel replay changed state")
	}
	_, err = submitCommandRaw(t, eng, cancelOrderCommand(2, 1, MarketETH, "cancel-2"))
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("repeated cancel error = %v, want ErrOrderNotFound", err)
	}
	if !reflect.DeepEqual(afterCancel, eng.StateSnapshot()) {
		t.Fatal("repeated cancel changed state")
	}
}
