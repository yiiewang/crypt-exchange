// Command vminit is a minimal PID 1 for the Tier 3 VM power-cut experiment.
// It mounts a virtio disk with ext4 and drives the crypt-exchange engine
// directly, printing markers to the serial console so the host script can
// abruptly terminate QEMU at a chosen point.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/wal"
)

func cmdlineValue(key string) string {
	b, err := os.ReadFile("/proc/cmdline")
	if err != nil {
		return ""
	}
	for _, f := range strings.Fields(string(b)) {
		if strings.HasPrefix(f, key+"=") {
			return strings.TrimPrefix(f, key+"=")
		}
	}
	return ""
}

func main() {
	for _, d := range []string{"/dev", "/proc", "/sys", "/mnt"} {
		_ = os.MkdirAll(d, 0o755)
	}
	_ = syscall.Mount("devtmpfs", "/dev", "devtmpfs", 0, "")
	_ = syscall.Mount("proc", "/proc", "proc", 0, "")
	_ = syscall.Mount("sysfs", "/sys", "sysfs", 0, "")

	out, err := os.OpenFile("/dev/console", os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		out = os.Stdout
	}
	printf := func(format string, args ...any) {
		fmt.Fprintf(out, format, args...)
	}
	sleepForever := func() {
		for {
			time.Sleep(time.Hour)
		}
	}

	// Wait for the virtio block device provided by QEMU.
	for i := 0; i < 200; i++ {
		if _, err := os.Stat("/dev/vda"); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := syscall.Mount("/dev/vda", "/mnt", "ext4", 0, ""); err != nil {
		printf("MOUNT_ERR err=%q\n", err.Error())
		sleepForever()
	}
	walPath := cmdlineValue("fi.wal")
	if walPath == "" {
		walPath = "/mnt/data/wal.log"
	}
	if err := os.MkdirAll(filepath.Dir(walPath), 0o755); err != nil {
		printf("MKDIR_ERR err=%q\n", err.Error())
		sleepForever()
	}
	mode := cmdlineValue("fi.mode")

	submitBootstrap := func(eng *engine.Engine) error {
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
			cmd.ClientID = "vm-setup"
			cmd.IdempotencyKey = fmt.Sprintf("vm-setup-%d", i+1)
			cmd.RequestID = fmt.Sprintf("vm-setup-req-%d", i+1)
			reply, err := eng.Submit(context.Background(), cmd)
			if err != nil {
				return err
			}
			if reply.Err != nil {
				return reply.Err
			}
		}
		return nil
	}
	orderCmd := func(i int) engine.Command {
		return engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH, UseFixedPoint: true,
				PriceTicks: domain.PriceTicks(1_000_000), QtyUnits: domain.QtyUnits(100),
				ClientOrderID: fmt.Sprintf("vm-cid-%d", i), AccountID: 3,
			},
			IdempotencyKey: fmt.Sprintf("vm-order-%d", i),
			ClientID:       "vm-client",
			RequestID:      fmt.Sprintf("vm-order-req-%d", i),
		}
	}

	switch mode {
	case "work":
		eng, err := engine.OpenEngine(walPath)
		if err != nil {
			printf("OPEN_ERR err=%q\n", err.Error())
			sleepForever()
		}
		st := eng.StateSnapshot()
		printf("READY orders=%d lastSeq=%d\n", len(st.Orders), st.Cursors.LastAppliedWALSequence)
		if len(st.Accounts) == 0 {
			if err := submitBootstrap(eng); err != nil {
				printf("SETUP_ERR err=%q\n", err.Error())
				sleepForever()
			}
			st = eng.StateSnapshot()
			printf("SETUP_OK lastSeq=%d\n", st.Cursors.LastAppliedWALSequence)
		}
		for i := 1; i <= 50; i++ {
			printf("BEGIN %d\n", i)
			reply, err := eng.Submit(context.Background(), orderCmd(i))
			ok := err == nil && reply.Err == nil
			st = eng.StateSnapshot()
			if !ok {
				errText := ""
				if err != nil {
					errText = err.Error()
				} else {
					errText = reply.Err.Error()
				}
				printf("FAIL %d err=%q orders=%d lastSeq=%d\n", i, errText, len(st.Orders), st.Cursors.LastAppliedWALSequence)
				sleepForever()
			}
			printf("COMMIT %d orders=%d lastSeq=%d\n", i, len(st.Orders), st.Cursors.LastAppliedWALSequence)
			time.Sleep(5 * time.Millisecond)
		}
		sleepForever()
	case "recover":
		eng, err := engine.OpenEngine(walPath)
		if err != nil {
			printf("RECOVER open_err=%q orders=0 lastSeq=0\n", err.Error())
			sleepForever()
		}
		st := eng.StateSnapshot()
		printf("RECOVER open_err=\"\" orders=%d lastSeq=%d\n", len(st.Orders), st.Cursors.LastAppliedWALSequence)
		// Verify the recovered engine can accept a new write.
		reply, werr := eng.Submit(context.Background(), orderCmd(900))
		ok := werr == nil && reply.Err == nil
		st = eng.StateSnapshot()
		if !ok {
			errText := ""
			if werr != nil {
				errText = werr.Error()
			} else {
				errText = reply.Err.Error()
			}
			printf("CONTINUE_OK=0 err=%q orders=%d lastSeq=%d\n", errText, len(st.Orders), st.Cursors.LastAppliedWALSequence)
		} else {
			printf("CONTINUE_OK=1 orders=%d lastSeq=%d\n", len(st.Orders), st.Cursors.LastAppliedWALSequence)
		}
		sleepForever()
	default:
		printf("UNKNOWN_MODE mode=%q\n", mode)
		sleepForever()
	}
}
