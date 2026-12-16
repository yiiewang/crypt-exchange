package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/cloakscn/crypto-exchange/orderbook"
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

var (
	ErrEngineClosed          = errors.New("engine closed")
	ErrMarketNotFound        = errors.New("market not found")
	ErrOrderNotFound         = errors.New("order not found")
	ErrInvalidOrderType      = errors.New("invalid order type")
	ErrInsufficientLiquidity = errors.New("insufficient liquidity")
	ErrInvalidCommand        = errors.New("invalid command")
	ErrReplyChannelRequired  = errors.New("reply channel must be buffered with capacity >= 1")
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
	Size   float64   // 订单数量
	Price  float64   // 订单价格（仅限价单使用，市价单忽略）
	Market Market    // 交易市场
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
}

// Engine is the single owner of all orderbooks. Commands are executed serially
// by one goroutine; callers must not access orderbooks directly.
type Engine struct {
	orderbooks map[Market]*orderbook.Orderbook
	seq        uint64

	cmds chan Command
	stop chan struct{}
	done chan struct{}

	mu        sync.RWMutex
	closed    bool
	closeOnce sync.Once
}

func NewEngine() *Engine {
	e := &Engine{
		orderbooks: map[Market]*orderbook.Orderbook{
			MarketETH: orderbook.NewOrderbook(),
		},
		cmds: make(chan Command, 1024),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go e.run()
	return e
}

func (e *Engine) run() {
	defer close(e.done)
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
	if reply.Err == nil {
		e.seq++
		reply.Sequence = e.seq
	}
	deliver(cmd.Reply, reply)
}

func (e *Engine) execute(cmd Command) (reply Reply) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(error); ok {
				reply = Reply{Err: fmt.Errorf("%w: %v", ErrInsufficientLiquidity, err)}
				return
			}
			reply = Reply{Err: fmt.Errorf("%w: %v", ErrInsufficientLiquidity, r)}
		}
	}()

	switch cmd.Type {
	case CmdPlaceOrder:
		if cmd.Place == nil {
			return Reply{Err: fmt.Errorf("%w: missing place order args", ErrInvalidCommand)}
		}
		return e.placeOrder(*cmd.Place)
	case CmdCancelOrder:
		if cmd.Cancel == nil {
			return Reply{Err: fmt.Errorf("%w: missing cancel order args", ErrInvalidCommand)}
		}
		return e.cancelOrder(*cmd.Cancel)
	case CmdGetBook:
		if cmd.GetBook == nil {
			return Reply{Err: fmt.Errorf("%w: missing get book args", ErrInvalidCommand)}
		}
		return e.getBook(*cmd.GetBook)
	default:
		return Reply{Err: fmt.Errorf("%w: unknown command type %d", ErrInvalidCommand, cmd.Type)}
	}
}

func (e *Engine) placeOrder(args PlaceOrderArgs) Reply {
	ob, ok := e.orderbooks[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}

	switch args.Type {
	case LimitOrder:
		order := orderbook.NewOrder(args.Bid, args.Size)
		ob.PlaceLimitOrder(args.Price, order)
		return Reply{}
	case MarketOrder:
		order := orderbook.NewOrder(args.Bid, args.Size)
		matches := ob.PlaceMarketOrder(order)
		matched := make([]MatchedOrder, len(matches))
		for i, match := range matches {
			makerID := match.Bid.Id
			if order.Bid {
				makerID = match.Ask.Id
			}
			matched[i] = MatchedOrder{
				ID:    makerID,
				Price: match.Price,
				Size:  match.SizeFilled,
			}
		}
		return Reply{Matches: matched}
	default:
		return Reply{Err: ErrInvalidOrderType}
	}
}

func (e *Engine) cancelOrder(args CancelOrderArgs) Reply {
	ob, ok := e.orderbooks[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}

	order, ok := ob.Orders[args.OrderID]
	if !ok || order.Limit == nil {
		return Reply{Err: ErrOrderNotFound}
	}
	if err := ob.CancelOrder(order); err != nil {
		return Reply{Err: err}
	}
	return Reply{}
}

func (e *Engine) getBook(args GetBookArgs) Reply {
	ob, ok := e.orderbooks[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}

	snapshot := &BookSnapshot{
		TotalBidVolume: ob.BitTotalVolume(),
		TotalAskVolume: ob.AskTotalVolume(),
		Asks:           []OrderSnapshot{},
		Bids:           []OrderSnapshot{},
	}

	for _, limit := range ob.Asks() {
		for _, order := range limit.Orders {
			snapshot.Asks = append(snapshot.Asks, OrderSnapshot{
				ID:        order.Id,
				Price:     limit.Price,
				Size:      order.Size,
				Bid:       order.Bid,
				Timestamp: order.Timestamp,
			})
		}
	}
	for _, limit := range ob.Bids() {
		for _, order := range limit.Orders {
			snapshot.Bids = append(snapshot.Bids, OrderSnapshot{
				ID:        order.Id,
				Price:     limit.Price,
				Size:      order.Size,
				Bid:       order.Bid,
				Timestamp: order.Timestamp,
			})
		}
	}

	return Reply{Book: snapshot}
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

// Close stops accepting new commands, drains already enqueued commands, and
// waits for the engine goroutine to exit. Close is idempotent.
func (e *Engine) Close() {
	e.closeOnce.Do(func() {
		e.mu.Lock()
		e.closed = true
		close(e.stop)
		e.mu.Unlock()
		<-e.done
	})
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
