package domain

// Side is the direction of an order.
type Side uint8

const (
	SideBid Side = iota + 1
	SideAsk
)

func (s Side) Valid() bool {
	return s == SideBid || s == SideAsk
}

func (s Side) String() string {
	switch s {
	case SideBid:
		return "BID"
	case SideAsk:
		return "ASK"
	default:
		return "UNKNOWN"
	}
}

func (s Side) Opposite() Side {
	switch s {
	case SideBid:
		return SideAsk
	case SideAsk:
		return SideBid
	default:
		return 0
	}
}

// OrderType identifies limit and market orders.
type OrderType uint8

const (
	OrderTypeLimit OrderType = iota + 1
	OrderTypeMarket
)

func (t OrderType) Valid() bool {
	return t == OrderTypeLimit || t == OrderTypeMarket
}

func (t OrderType) String() string {
	switch t {
	case OrderTypeLimit:
		return "LIMIT"
	case OrderTypeMarket:
		return "MARKET"
	default:
		return "UNKNOWN"
	}
}

// OrderStatus is the explicit lifecycle state of an order.
type OrderStatus uint8

const (
	StatusNew OrderStatus = iota + 1
	StatusOpen
	StatusPartiallyFilled
	StatusFilled
	StatusCanceled
	StatusRejected
)

func (s OrderStatus) Valid() bool {
	return s >= StatusNew && s <= StatusRejected
}

func (s OrderStatus) IsTerminal() bool {
	return s == StatusFilled || s == StatusCanceled || s == StatusRejected
}

func (s OrderStatus) String() string {
	switch s {
	case StatusNew:
		return "NEW"
	case StatusOpen:
		return "OPEN"
	case StatusPartiallyFilled:
		return "PARTIALLY_FILLED"
	case StatusFilled:
		return "FILLED"
	case StatusCanceled:
		return "CANCELED"
	case StatusRejected:
		return "REJECTED"
	default:
		return "UNKNOWN"
	}
}

// Order is the persistent-shaped domain order model. Prices and quantities are
// fixed-point integers; no float64 values are accepted by this model.
type Order struct {
	OrderID       uint64
	ClientOrderID string
	Market        string
	Side          Side
	OrderType     OrderType
	Price         PriceTicks
	OriginalSize  QtyUnits
	RemainingSize QtyUnits
	FilledSize    QtyUnits
	CanceledSize  QtyUnits
	Status        OrderStatus
	Version       uint64
	CreatedAt     int64
	UpdatedAt     int64
	PlacementSeq  uint64

	// Limit points to the resting price level when the order is in the book.
	Limit        *Limit
	LastTradeID  uint64
	LastEventSeq uint64
}

// Trade is the independent trade ledger record. Trade.Size maps one-to-one to
// TradeExecuted.Quantity (the event field named quantity).
type Trade struct {
	TradeID       uint64
	Market        string
	TakerOrderID  uint64
	MakerOrderID  uint64
	Price         PriceTicks
	Size          QtyUnits // Trade.Size == TradeExecuted.Quantity
	EventSequence uint64
	Timestamp     int64

	TakerSide          Side
	MakerSide          Side
	TakerVersionBefore uint64
	MakerVersionBefore uint64
	CommandSequence    uint64
}

// Limit is the derived orderbook price-level projection owned by StateStore.
type Limit struct {
	Price       PriceTicks
	Side        Side
	Orders      []*Order
	TotalVolume QtyUnits
}

// Orderbook is the per-market derived orderbook projection.
type Orderbook struct {
	Market    string
	Asks      []*Limit
	Bids      []*Limit
	AskLimits map[PriceTicks]*Limit
	BidLimits map[PriceTicks]*Limit
}
