package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/cloakscn/crypto-exchange/domain"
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

// Default ETH integration configuration. Production market precision remains
// configuration-driven; these values preserve the existing Go/HTTP API numeric
// representation (two decimal places) while all state is stored as fixed point.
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
	ErrIdempotencyConflict   = domain.ErrIdempotencyConflict
	ErrInternalState         = errors.New("internal state error")
	ErrEngineFailed          = errors.New("engine fail-stop")
	ErrFailStop              = ErrEngineFailed
)

type CommandType uint8

const (
	CmdPlaceOrder CommandType = iota + 1
	CmdCancelOrder
	CmdGetBook
)

type PlaceOrderArgs struct {
	Type   OrderType // 订单类型（市价单或限价单）
	Bid    bool      // 是否为买方订单（true 为买，false 为卖）
	Size   float64   // 旧版数量输入（仅在 UseFixedPoint=false 时使用）
	Price  float64   // 旧版价格输入（仅限价单且 UseFixedPoint=false 时使用）
	Market Market    // 交易市场

	// Stage 2.3.2 fixed-point boundary used by HTTP and new callers.
	UseFixedPoint bool
	PriceTicks    domain.PriceTicks
	QtyUnits      domain.QtyUnits
	ClientOrderID string
}

type CancelOrderArgs struct {
	Market  Market
	OrderID int64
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
	Reply   chan Reply

	// Optional command-level idempotency metadata.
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

	// Stage 2.3.2 metadata (zero for non-event commands such as GET /book).
	CommandSequence    uint64
	WALSequence        uint64
	EventSequenceStart uint64
	EventSequenceEnd   uint64
	OrderID            uint64
	IdempotentReplay   bool
}

// Engine is the single writer and sole owner of the published domain
// StateStore. HTTP handlers must use Engine commands, never StateStore directly.
type Engine struct {
	state   atomic.Pointer[domain.StateStore]
	markets map[Market]domain.MarketSpec
	seq     uint64
	wal     walHandle
	cleanup func() error
	applyFn func(*domain.StateStore, domain.EventBatch) (*domain.StateStore, error)

	snapshotPath  string
	snapshotHooks snapshotHooks
	snapshotMu    sync.Mutex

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
	return domain.MarketSpec{
		PriceScale: DefaultPriceScale,
		QtyScale:   DefaultQtyScale,
		TickSize:   DefaultTickSize,
		LotSize:    DefaultLotSize,
	}
}

func defaultMarketSpecs() map[Market]domain.MarketSpec {
	return map[Market]domain.MarketSpec{
		MarketETH: DefaultMarketSpec(),
	}
}

// MarketSpecFor returns the configured fixed-point spec for a market.
func MarketSpecFor(market Market) (domain.MarketSpec, error) {
	spec, ok := defaultMarketSpecs()[market]
	if !ok {
		return domain.MarketSpec{}, ErrMarketNotFound
	}
	return spec, nil
}

// MarketSpecFor returns this engine's fixed-point spec for a market.
func (e *Engine) MarketSpecFor(market Market) (domain.MarketSpec, error) {
	spec, ok := e.markets[market]
	if !ok {
		return domain.MarketSpec{}, ErrMarketNotFound
	}
	return spec, nil
}

func NewEngine() *Engine {
	return NewEngineWithMarketSpecs(defaultMarketSpecs())
}

// NewEngineWithMarketSpecs creates an Engine with explicit market specs backed
// by a temporary WAL directory that is removed on Close.
func NewEngineWithMarketSpecs(specs map[Market]domain.MarketSpec) *Engine {
	return newEphemeralEngine(specs)
}

// StateSnapshot returns an independent deep copy of the currently published
// domain state. It is intended for inspection/tests; HTTP handlers do not use it.
func (e *Engine) StateSnapshot() *domain.StateStore {
	current := e.state.Load()
	if current == nil {
		return nil
	}
	return current.Clone()
}

func (e *Engine) currentState() *domain.StateStore {
	current := e.state.Load()
	if current == nil {
		return domain.NewStateStore()
	}
	return current
}

func (e *Engine) run() {
	defer func() {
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
	case CmdGetBook:
		if cmd.GetBook == nil {
			return Reply{Err: fmt.Errorf("%w: missing get book args", ErrInvalidCommand)}
		}
		return e.executeGetBook(*cmd.GetBook)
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

	if e.closed {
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
func (e *Engine) CloseWithError() error {
	e.closeOnce.Do(func() {
		e.mu.Lock()
		e.closed = true
		close(e.stop)
		e.mu.Unlock()
		<-e.done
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
