// Command harness is a minimal engine driver used by syscall/block-device
// fault-injection experiments. It bootstraps a fresh ledger and performs one
// target action, then prints a JSON summary to stdout.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/wal"
)

type summary struct {
	Scenario      string `json:"scenario"`
	BootstrapOK   bool   `json:"bootstrap_ok"`
	ActionErr     string `json:"action_err"`
	FollowupErr   string `json:"followup_err"`
	OrdersBefore  int    `json:"orders_before"`
	OrdersAfter   int    `json:"orders_after"`
	LastApplied   uint64 `json:"last_applied"`
	SnapshotSaved bool   `json:"snapshot_saved"`
	OpenErr       string `json:"open_err"`
	CloseErr      string `json:"close_err"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: harness <place|snapshot|recover> <walPath> [waitFile]")
		os.Exit(2)
	}
	scenario, path := os.Args[1], os.Args[2]
	waitFile := ""
	if len(os.Args) > 3 {
		waitFile = os.Args[3]
	}
	res := summary{Scenario: scenario}
	switch scenario {
	case "setup":
		runSetup(path, &res)
	case "place":
		runPlace(path, waitFile, &res)
	case "order":
		runOrder(path, waitFile, &res)
	case "snapshot":
		runSnapshot(path, waitFile, &res)
	case "snapshot-only":
		runSnapshotOnly(path, waitFile, &res)
	case "recover":
		runRecover(path, &res)
	default:
		fmt.Fprintln(os.Stderr, "unknown scenario:", scenario)
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(res); err != nil {
		fmt.Fprintln(os.Stderr, "encode summary:", err)
		os.Exit(1)
	}
}

func open(path string) (*engine.Engine, error) {
	return engine.OpenEngine(path)
}

func bootstrap(eng *engine.Engine) error {
	cmds := []engine.Command{
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 1, AccountType: wal.AccountSystem}},
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}},
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 3, AccountType: wal.AccountUser}},
		{Type: engine.CmdCreateAsset, CreateAsset: &engine.CreateAssetArgs{AssetID: "ETH", Scale: 2}},
		{Type: engine.CmdCreateAsset, CreateAsset: &engine.CreateAssetArgs{AssetID: "USDT", Scale: 2}},
		{Type: engine.CmdPrepareFundsMode, PrepareFundsMode: &engine.PrepareFundsModeArgs{Reason: "prepare", Actor: wal.ActorSystem}},
		{Type: engine.CmdActivateFundsTrading, ActivateFundsTrading: &engine.ActivateFundsTradingArgs{Reason: "activate", Actor: wal.ActorSystem}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 2, AssetID: "ETH", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 3, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 3, AssetID: "ETH", Amount: 1_000_000_000_000}},
	}
	for i, cmd := range cmds {
		cmd.ClientID = "setup-client"
		cmd.IdempotencyKey = fmt.Sprintf("setup-key-%d", i+1)
		cmd.RequestID = fmt.Sprintf("setup-req-%d", i+1)
		reply, err := eng.Submit(context.Background(), cmd)
		if err != nil {
			return fmt.Errorf("bootstrap %d: %w", i+1, err)
		}
		if reply.Err != nil {
			return fmt.Errorf("bootstrap %d: %w", i+1, reply.Err)
		}
	}
	return nil
}

func limitOrder(accountID uint64, clientOrderID, key string) engine.Command {
	return engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH, UseFixedPoint: true,
			PriceTicks: domain.PriceTicks(1_000_000), QtyUnits: domain.QtyUnits(100),
			ClientOrderID: clientOrderID, AccountID: accountID,
		},
		IdempotencyKey: key,
		ClientID:       "fault-client",
		RequestID:      "req-" + key,
	}
}

func waitForFile(path string) {
	if path == "" {
		return
	}
	fmt.Fprintln(os.Stderr, "READY")
	for i := 0; i < 600; i++ {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Fprintln(os.Stderr, "wait file timeout")
	os.Exit(3)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func runSetup(path string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	if err := bootstrap(eng); err != nil {
		res.ActionErr = "bootstrap: " + err.Error()
		eng.Close()
		return
	}
	res.BootstrapOK = true
	res.OrdersAfter = len(eng.StateSnapshot().Orders)
	res.LastApplied = eng.StateSnapshot().Cursors.LastAppliedWALSequence
	res.CloseErr = errString(eng.CloseWithError())
}

func runOrder(path, waitFile string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	res.OrdersBefore = len(eng.StateSnapshot().Orders)
	waitForFile(waitFile)
	reply, err := eng.Submit(context.Background(), limitOrder(3, "fault-cid", "fault-key"))
	if err != nil {
		res.ActionErr = err.Error()
	} else if reply.Err != nil {
		res.ActionErr = reply.Err.Error()
	}
	reply2, err2 := eng.Submit(context.Background(), limitOrder(3, "fault-cid-2", "fault-key-2"))
	if err2 != nil {
		res.FollowupErr = err2.Error()
	} else if reply2.Err != nil {
		res.FollowupErr = reply2.Err.Error()
	}
	st := eng.StateSnapshot()
	res.OrdersAfter = len(st.Orders)
	res.LastApplied = st.Cursors.LastAppliedWALSequence
	res.CloseErr = errString(eng.CloseWithError())
}

func runSnapshotOnly(path, waitFile string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	res.OrdersBefore = len(eng.StateSnapshot().Orders)
	waitForFile(waitFile)
	if err := eng.SaveSnapshot(); err != nil {
		res.ActionErr = err.Error()
	} else {
		res.SnapshotSaved = true
	}
	res.OrdersAfter = len(eng.StateSnapshot().Orders)
	res.LastApplied = eng.StateSnapshot().Cursors.LastAppliedWALSequence
	res.CloseErr = errString(eng.CloseWithError())
}

func runPlace(path, waitFile string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	res.OrdersBefore = len(eng.StateSnapshot().Orders)
	if err := bootstrap(eng); err != nil {
		res.ActionErr = "bootstrap: " + err.Error()
		eng.Close()
		return
	}
	res.BootstrapOK = true
	res.OrdersBefore = len(eng.StateSnapshot().Orders)
	waitForFile(waitFile)
	reply, err := eng.Submit(context.Background(), limitOrder(3, "fault-cid", "fault-key"))
	if err != nil {
		res.ActionErr = err.Error()
	} else if reply.Err != nil {
		res.ActionErr = reply.Err.Error()
	}
	// A second write after a fail-stop must be rejected deterministically.
	reply2, err2 := eng.Submit(context.Background(), limitOrder(3, "fault-cid-2", "fault-key-2"))
	if err2 != nil {
		res.FollowupErr = err2.Error()
	} else if reply2.Err != nil {
		res.FollowupErr = reply2.Err.Error()
	}
	st := eng.StateSnapshot()
	res.OrdersAfter = len(st.Orders)
	res.LastApplied = st.Cursors.LastAppliedWALSequence
	res.CloseErr = errString(eng.CloseWithError())
}

func runSnapshot(path, waitFile string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	if err := bootstrap(eng); err != nil {
		res.ActionErr = "bootstrap: " + err.Error()
		eng.Close()
		return
	}
	res.BootstrapOK = true
	waitForFile(waitFile)
	if err := eng.SaveSnapshot(); err != nil {
		res.ActionErr = err.Error()
	} else {
		res.SnapshotSaved = true
	}
	st := eng.StateSnapshot()
	res.OrdersAfter = len(st.Orders)
	res.LastApplied = st.Cursors.LastAppliedWALSequence
	res.CloseErr = errString(eng.CloseWithError())
}

func runRecover(path string, res *summary) {
	eng, err := open(path)
	if err != nil {
		res.OpenErr = err.Error()
		return
	}
	st := eng.StateSnapshot()
	res.OrdersBefore = len(st.Orders)
	res.OrdersAfter = len(st.Orders)
	res.LastApplied = st.Cursors.LastAppliedWALSequence
	if _, err := os.Stat(path + ".snapshot"); err == nil {
		res.SnapshotSaved = true
	}
	res.CloseErr = errString(eng.CloseWithError())
}
