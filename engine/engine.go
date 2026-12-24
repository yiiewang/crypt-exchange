package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

type OrderType string

const (
	MarketOrder OrderType = "MARKET"
	LimitOrder  OrderType = "LIMIT"
)

type Market string

const (
	MarketETH Market = "ETH"
)

// Default ETH integration configuration (DEC-01). Production market precision
// remains configuration-driven; these values preserve the existing Go/HTTP
// API numeric representation (two decimal places) while all state is stored as
// fixed point.
const (
	DefaultPriceScale int64             = 100
	DefaultQtyScale   int64             = 100
	DefaultTickSize   domain.PriceTicks = 1
	DefaultLotSize    domain.QtyUnits   = 1
)

var (
	ErrEngineClosed          = errors.New("engine closed")
	ErrMarketNotFound        = errors.New("market not found")
	ErrOrderNotFound         = errors.New("order not found")
	ErrInvalidOrderType      = errors.New("invalid order type")
	ErrInsufficientLiquidity = errors.New("insufficient liquidity")
	ErrInvalidCommand        = errors.New("invalid command")
	ErrReplyChannelRequired  = errors.New("reply channel must be buffered with capacity >= 1")
	ErrIdempotencyConflict   = errors.New("idempotency conflict")
	ErrInternalState         = errors.New("internal state error")
	ErrEngineFailed          = errors.New("engine fail-stop")
	ErrFailStop              = ErrEngineFailed
	ErrSnapshotEmptyState    = errors.New("engine: snapshot empty state")
)

type CommandType uint8

const (
	CmdPlaceOrder CommandType = iota + 1
	CmdCancelOrder
	CmdGetBook
	CmdCreateAccount
	CmdChangeAccountStatus
	CmdCreateAsset
	CmdChangeAssetStatus
	CmdSimulatedCredit
	CmdPrepareFundsMode
	CmdActivateFundsTrading
)

// EngineConfig is the immutable Genesis configuration for an Engine. Markets
// are the sole authority for market bindings and MaxIdempotencyEntries caps
// the permanent IdempotencyIndex.
type EngineConfig struct {
	Markets               []ledger.MarketBinding
	MaxIdempotencyEntries uint64
}

// DefaultMarketBinding returns the DEC-01 default ETH/USDT market binding.
func DefaultMarketBinding() ledger.MarketBinding {
	return ledger.MarketBinding{
		Market:       string(MarketETH),
		BaseAssetID:  "ETH",
		QuoteAssetID: "USDT",
		PriceScale:   DefaultPriceScale,
		QtyScale:     DefaultQtyScale,
		TickSize:     int64(DefaultTickSize),
		LotSize:      int64(DefaultLotSize),
	}
}

// DefaultEngineConfig returns the DEC-01/DEC-05 default Engine configuration.
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		Markets:               []ledger.MarketBinding{DefaultMarketBinding()},
		MaxIdempotencyEntries: ledger.DefaultMaxIdempotencyEntries,
	}
}

type PlaceOrderArgs struct {
	Type   OrderType // order type (MARKET or LIMIT)
	Bid    bool      // true for buy side
	Size   float64   // legacy float input (used only when UseFixedPoint=false)
	Price  float64   // legacy float input (used only for LIMIT when UseFixedPoint=false)
	Market Market    // market

	// Stage 2.3.2 fixed-point boundary used by HTTP and new callers.
	UseFixedPoint bool
	PriceTicks    domain.PriceTicks
	QtyUnits      domain.QtyUnits
	ClientOrderID string
	AccountID     uint64
}

type CancelOrderArgs struct {
	Market    Market
	OrderID   uint64
	AccountID uint64
}

type GetBookArgs struct {
	Market Market
}

// Command is the unit submitted to the single engine goroutine.
// Reply must be a buffered channel; Submit creates one with capacity 1 when nil.
type Command struct {
	Type    CommandType
	Place   *PlaceOrderArgs
	Cancel  *CancelOrderArgs
	GetBook *GetBookArgs

	CreateAccount        *CreateAccountArgs
	ChangeAccountStatus  *ChangeAccountStatusArgs
	CreateAsset          *CreateAssetArgs
	ChangeAssetStatus    *ChangeAssetStatusArgs
	SimulatedCredit      *SimulatedCreditArgs
	PrepareFundsMode     *PrepareFundsModeArgs
	ActivateFundsTrading *ActivateFundsTradingArgs

	Reply chan Reply

	// Mandatory command-level idempotency metadata for write commands.
	IdempotencyKey string
	ClientID       string
	RequestID      string
}

type MatchedOrder struct {
	ID    int64
	Price float64
	Size  float64
}

type OrderSnapshot struct {
	ID        int64
	Price     float64
	Size      float64
	Bid       bool
	Timestamp int64
}

type BookSnapshot struct {
	TotalBidVolume float64
	TotalAskVolume float64
	Asks           []OrderSnapshot
	Bids           []OrderSnapshot
}

type Reply struct {
	Sequence uint64
	Matches  []MatchedOrder
	Book     *BookSnapshot
	Err      error

	CommandSequence    uint64
	WALSequence        uint64
	EventSequenceStart uint64
	EventSequenceEnd   uint64
	OrderID            uint64
	IdempotentReplay   bool

	ManagementResult        *wal.ManagementResult
	OriginalResponseSummary *wal.ResponseSummary
	MatchesSummary          []wal.MatchSummary
}

// Engine is the single writer and sole owner of the published ledger
// StateStore. HTTP handlers must use Engine commands, never StateStore directly.
type Engine struct {
	state   atomic.Pointer[ledger.StateStore]
	markets map[Market]ledger.MarketBinding
	seq     uint64
	wal     walHandle
	cleanup func() error

	// applyFn defaults to ledger.ApplyBatch when nil. It is overridden only by
	// package-internal tests (restored with defer; tests not parallel).
	applyFn func(*ledger.StateStore, wal.EventBatch, uint64) (*ledger.StateStore, error)

	// saveSnapshotFn is the Engine's snapshot persistence boundary. It defaults
	// to ledger.SaveSnapshotFile and is overridden only by package-internal tests.
	saveSnapshotFn func(path string, state *ledger.StateStore) error

	// now returns command timestamps. It defaults to time.Now().UnixMilli and is
	// replaced only by package-internal tests.
	now func() int64

	snapshotPath string

	// lifecycleMu serializes Snapshot persistence with Close. It is the inner
	// lock: while held, SaveSnapshot must not acquire mu, failMu, the command
	// queue or WAL locks; it only reads the published atomic pointer and calls
	// saveSnapshotFn.
	lifecycleMu sync.Mutex
	// closing is set before Close stops the command loop so that new
	// SaveSnapshot calls and new commands are rejected deterministically.
	closing atomic.Bool

	cmds chan Command
	stop chan struct{}
	done chan struct{}

	mu        sync.RWMutex
	closed    bool
	closeOnce sync.Once
	closeErr  error

	failMu  sync.RWMutex
	failErr error
}

// DefaultMarketSpec returns the compatibility default fixed-point spec.
func DefaultMarketSpec() domain.MarketSpec {
	return marketSpecFromBinding(DefaultMarketBinding())
}

func marketSpecFromBinding(binding ledger.MarketBinding) domain.MarketSpec {
	return domain.MarketSpec{
		PriceScale: binding.PriceScale,
		QtyScale:   binding.QtyScale,
		TickSize:   domain.PriceTicks(binding.TickSize),
		LotSize:    domain.QtyUnits(binding.LotSize),
	}
}

func defaultMarketSpecs() map[Market]domain.MarketSpec {
	return map[Market]domain.MarketSpec{
		MarketETH: DefaultMarketSpec(),
	}
}

// MarketSpecFor returns the compatibility fixed-point spec for a market in the
// default configuration. New code must use Engine.MarketBindingFor.
func MarketSpecFor(market Market) (domain.MarketSpec, error) {
	spec, ok := defaultMarketSpecs()[market]
	if !ok {
		return domain.MarketSpec{}, ErrMarketNotFound
	}
	return spec, nil
}

// MarketBindingFor returns this engine's immutable market binding.
func (e *Engine) MarketBindingFor(market Market) (ledger.MarketBinding, bool) {
	binding, ok := e.markets[market]
	return binding, ok
}

// MarketSpecFor returns a pure value conversion of this engine's market
// binding for callers that still need domain.MarketSpec.
func (e *Engine) MarketSpecFor(market Market) (domain.MarketSpec, error) {
	binding, ok := e.markets[market]
	if !ok {
		return domain.MarketSpec{}, ErrMarketNotFound
	}
	return marketSpecFromBinding(binding), nil
}

// NewEngine creates a default-configured Engine backed by a temporary WAL
// directory that is removed on Close. It panics if initialization fails,
// preserving the historical convenience API.
func NewEngine() *Engine {
	eng, err := NewEngineWithConfig(DefaultEngineConfig())
	if err != nil {
		panic(fmt.Sprintf("engine: initialize engine: %v", err))
	}
	return eng
}

// StateSnapshot returns an independent deep copy of the currently published
// ledger state. It is intended for inspection/tests; HTTP handlers do not use it.
func (e *Engine) StateSnapshot() *ledger.StateStore {
	current := e.state.Load()
	if current == nil {
		return nil
	}
	return current.Clone()
}

func (e *Engine) run() {
	// Closing the WAL and running cleanup is owned by CloseWithError so that
	// in-progress Snapshot writes (which hold lifecycleMu) complete before the
	// WAL lock is released or the ephemeral directory is removed.
	defer func() {
		if r := recover(); r != nil {
			_ = e.failStop(fmt.Errorf("%w: run panic: %v", ErrInternalState, r))
		}
		close(e.done)
	}()
	for {
		select {
		case cmd := <-e.cmds:
			e.exec(cmd)
		case <-e.stop:
			for {
				select {
				case cmd := <-e.cmds:
					e.exec(cmd)
				default:
					return
				}
			}
		}
	}
}

func (e *Engine) exec(cmd Command) {
	reply := e.execute(cmd)
	if reply.Err == nil && !reply.IdempotentReplay {
		e.seq++
		reply.Sequence = e.seq
	}
	deliver(cmd.Reply, reply)
}

func (e *Engine) execute(cmd Command) (reply Reply) {
	defer func() {
		if r := recover(); r != nil {
			// Internal panic is a fail-stop condition, never a business rejection.
			reply = Reply{Err: e.failStop(fmt.Errorf("%w: panic: %v", ErrInternalState, r))}
		}
	}()

	switch cmd.Type {
	case CmdGetBook:
		if cmd.GetBook == nil {
			return Reply{Err: fmt.Errorf("%w: missing get book args", ErrInvalidCommand)}
		}
		return e.executeGetBook(*cmd.GetBook)
	case CmdPlaceOrder:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.Place == nil {
			return Reply{Err: fmt.Errorf("%w: missing place order args", ErrInvalidCommand)}
		}
		return e.executePlaceOrder(cmd, *cmd.Place)
	case CmdCancelOrder:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.Cancel == nil {
			return Reply{Err: fmt.Errorf("%w: missing cancel order args", ErrInvalidCommand)}
		}
		return e.executeCancelOrder(cmd, *cmd.Cancel)
	case CmdCreateAccount:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.CreateAccount == nil {
			return Reply{Err: fmt.Errorf("%w: missing create account args", ErrInvalidCommand)}
		}
		return e.executeCreateAccount(cmd, *cmd.CreateAccount)
	case CmdChangeAccountStatus:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.ChangeAccountStatus == nil {
			return Reply{Err: fmt.Errorf("%w: missing change account status args", ErrInvalidCommand)}
		}
		return e.executeChangeAccountStatus(cmd, *cmd.ChangeAccountStatus)
	case CmdCreateAsset:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.CreateAsset == nil {
			return Reply{Err: fmt.Errorf("%w: missing create asset args", ErrInvalidCommand)}
		}
		return e.executeCreateAsset(cmd, *cmd.CreateAsset)
	case CmdChangeAssetStatus:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.ChangeAssetStatus == nil {
			return Reply{Err: fmt.Errorf("%w: missing change asset status args", ErrInvalidCommand)}
		}
		return e.executeChangeAssetStatus(cmd, *cmd.ChangeAssetStatus)
	case CmdSimulatedCredit:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.SimulatedCredit == nil {
			return Reply{Err: fmt.Errorf("%w: missing simulated credit args", ErrInvalidCommand)}
		}
		return e.executeSimulatedCredit(cmd, *cmd.SimulatedCredit)
	case CmdPrepareFundsMode:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.PrepareFundsMode == nil {
			return Reply{Err: fmt.Errorf("%w: missing prepare funds mode args", ErrInvalidCommand)}
		}
		return e.executePrepareFundsMode(cmd, *cmd.PrepareFundsMode)
	case CmdActivateFundsTrading:
		if err := e.Failure(); err != nil {
			return Reply{Err: err}
		}
		if cmd.ActivateFundsTrading == nil {
			return Reply{Err: fmt.Errorf("%w: missing activate funds trading args", ErrInvalidCommand)}
		}
		return e.executeActivateFundsTrading(cmd, *cmd.ActivateFundsTrading)
	default:
		return Reply{Err: fmt.Errorf("%w: unknown command type %d", ErrInvalidCommand, cmd.Type)}
	}
}

// Submit enqueues cmd and waits for its reply or until ctx is done. The command
// stays queued and is still executed if ctx is cancelled after enqueue.
func (e *Engine) Submit(ctx context.Context, cmd Command) (Reply, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if cmd.Reply == nil {
		cmd.Reply = make(chan Reply, 1)
	}
	if err := e.Enqueue(cmd); err != nil {
		return Reply{}, err
	}
	return e.Wait(ctx, cmd.Reply)
}

// Enqueue submits cmd without waiting for the reply.
func (e *Engine) Enqueue(cmd Command) error {
	if cmd.Reply == nil || cap(cmd.Reply) < 1 {
		return ErrReplyChannelRequired
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.closed || e.closing.Load() {
		return ErrEngineClosed
	}

	select {
	case e.cmds <- cmd:
		return nil
	case <-e.stop:
		return ErrEngineClosed
	}
}

// Wait waits for the reply to an already enqueued command.
func (e *Engine) Wait(ctx context.Context, reply <-chan Reply) (Reply, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case res := <-reply:
		if res.Err != nil {
			return res, res.Err
		}
		return res, nil
	case <-ctx.Done():
		return Reply{}, ctx.Err()
	case <-e.done:
		select {
		case res := <-reply:
			if res.Err != nil {
				return res, res.Err
			}
			return res, nil
		default:
			return Reply{}, ErrEngineClosed
		}
	}
}

// Close stops accepting new commands, drains already enqueued commands, closes
// the WAL, and waits for the engine goroutine to exit. Close is idempotent.
func (e *Engine) Close() {
	if err := e.CloseWithError(); err != nil {
		fmt.Fprintf(os.Stderr, "engine close error: %v\n", err)
	}
}

// CloseWithError is Close that also returns any WAL or cleanup close error
// without ignoring it. It is idempotent.
//
// Ordering (Stage 3.6): set closing/closed and stop accepting commands, wait
// for the single-writer loop to drain already queued commands, wait for any
// in-progress SaveSnapshot (holding lifecycleMu) to finish, then close the WAL
// and run cleanup. Queued SaveSnapshot calls that acquire lifecycleMu after
// closing is set re-check it and return ErrEngineClosed without writing.
func (e *Engine) CloseWithError() error {
	e.closeOnce.Do(func() {
		e.mu.Lock()
		e.closed = true
		e.closing.Store(true)
		close(e.stop)
		e.mu.Unlock()
		<-e.done

		// Wait for an in-progress SaveSnapshot to complete (including temp
		// cleanup or rename). Queued saves will observe closing=true after
		// acquiring the lock and return ErrEngineClosed without touching files.
		e.lifecycleMu.Lock()
		e.lifecycleMu.Unlock()

		var errs []error
		if e.wal != nil {
			if err := e.wal.Close(); err != nil {
				errs = append(errs, fmt.Errorf("engine: close WAL: %w", err))
			}
		}
		if e.cleanup != nil {
			if err := e.cleanup(); err != nil {
				errs = append(errs, fmt.Errorf("engine: cleanup WAL: %w", err))
			}
		}
		e.closeErr = errors.Join(errs...)
	})
	return e.closeErr
}

func deliver(reply chan<- Reply, res Reply) {
	if reply == nil {
		return
	}
	select {
	case reply <- res:
	default:
	}
}
