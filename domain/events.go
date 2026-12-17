package domain

// SchemaVersionV1 is the current domain event and batch schema version.
const SchemaVersionV1 uint8 = 1

// EventType identifies a persisted domain event.
type EventType string

const (
	EventTypeOrderAccepted        EventType = "OrderAccepted"
	EventTypeOrderRejected        EventType = "OrderRejected"
	EventTypeOrderOpened          EventType = "OrderOpened"
	EventTypeTradeExecuted        EventType = "TradeExecuted"
	EventTypeOrderPartiallyFilled EventType = "OrderPartiallyFilled"
	EventTypeOrderFilled          EventType = "OrderFilled"
	EventTypeOrderCanceled        EventType = "OrderCanceled"
)

// EventBatch command types (v1 persisted command categories).
const (
	CommandTypePlaceLimit  = "PLACE_LIMIT"
	CommandTypePlaceMarket = "PLACE_MARKET"
	CommandTypeCancel      = "CANCEL"
)

// Rejection reasons for OrderRejected (order-level rejection only).
const (
	ReasonInsufficientLiquidity = "INSUFFICIENT_LIQUIDITY"
)

// EventMeta is the common event envelope shared by all domain events.
type EventMeta struct {
	EventSeq      uint64
	SchemaVersion uint8
	Timestamp     int64
	Market        string
}

func (m EventMeta) GetEventSeq() uint64     { return m.EventSeq }
func (m EventMeta) GetSchemaVersion() uint8 { return m.SchemaVersion }
func (m EventMeta) GetTimestamp() int64     { return m.Timestamp }
func (m EventMeta) GetMarket() string       { return m.Market }

// DomainEvent is the closed set of persisted domain events. CommandRejected is
// intentionally NOT a DomainEvent and is never placed in an EventBatch.
type DomainEvent interface {
	EventType() EventType
	GetEventSeq() uint64
	GetSchemaVersion() uint8
	GetTimestamp() int64
	GetMarket() string
}

// OrderAccepted creates a normal order record in NEW state.
type OrderAccepted struct {
	EventMeta
	OrderID       uint64
	ClientOrderID string
	RequestID     string
	Side          Side
	OrderType     OrderType
	Price         PriceTicks
	OriginalSize  QtyUnits
	OrderVersion  uint64
}

func (e *OrderAccepted) EventType() EventType { return EventTypeOrderAccepted }

// OrderRejected creates a terminal REJECTED order record and never enters the
// book. It is the only persisted rejection event; CommandRejected is separate.
type OrderRejected struct {
	EventMeta
	OrderID       uint64
	ClientOrderID string
	RequestID     string
	Side          Side
	OrderType     OrderType
	Price         PriceTicks
	OriginalSize  QtyUnits
	Reason        string
	OrderVersion  uint64
}

func (e *OrderRejected) EventType() EventType { return EventTypeOrderRejected }

// OrderOpened inserts a limit order's remaining quantity into the orderbook.
type OrderOpened struct {
	EventMeta
	OrderID       uint64
	ClientOrderID string
	Side          Side
	Price         PriceTicks
	RemainingSize QtyUnits
	OrderVersion  uint64
	PlacementSeq  uint64
}

func (e *OrderOpened) EventType() EventType { return EventTypeOrderOpened }

// TradeExecuted is the sole economic event that changes quantities and creates
// a Trade record. It does not change order status or order version.
type TradeExecuted struct {
	EventMeta
	TradeID              uint64
	TakerOrderID         uint64
	MakerOrderID         uint64
	Price                PriceTicks
	Quantity             QtyUnits // maps to Trade.Size
	TakerSide            Side
	MakerSide            Side
	ExpectedTakerVersion uint64
	ExpectedMakerVersion uint64

	CommandSequence    uint64
	RequestID          string
	TakerClientOrderID string
	MakerClientOrderID string
}

func (e *TradeExecuted) EventType() EventType { return EventTypeTradeExecuted }

// OrderPartiallyFilled updates an order to PARTIALLY_FILLED after its trade.
type OrderPartiallyFilled struct {
	EventMeta
	OrderID              uint64
	ClientOrderID        string
	TradeID              uint64
	FillSize             QtyUnits
	CumulativeFilledSize QtyUnits
	RemainingSize        QtyUnits
	OrderVersion         uint64
	ExecutedPrice        PriceTicks
}

func (e *OrderPartiallyFilled) EventType() EventType { return EventTypeOrderPartiallyFilled }

// OrderFilled updates an order to the terminal FILLED state after its trade.
type OrderFilled struct {
	EventMeta
	OrderID              uint64
	ClientOrderID        string
	TradeID              uint64
	FillSize             QtyUnits
	CumulativeFilledSize QtyUnits
	RemainingSize        QtyUnits
	OrderVersion         uint64
	ExecutedPrice        PriceTicks
}

func (e *OrderFilled) EventType() EventType { return EventTypeOrderFilled }

// OrderCanceled cancels the remaining quantity of an OPEN/PARTIALLY_FILLED order.
type OrderCanceled struct {
	EventMeta
	OrderID              uint64
	ClientOrderID        string
	RequestID            string
	CanceledSize         QtyUnits
	CumulativeFilledSize QtyUnits
	RemainingSize        QtyUnits
	OrderVersion         uint64
	Reason               string
}

func (e *OrderCanceled) EventType() EventType { return EventTypeOrderCanceled }

// CommandRejected is a command-level result, not a domain event. It creates no
// order, allocates no OrderID/EventSeq/WALSeq, and is never written to WAL.
type CommandRejected struct {
	CommandType string
	Reason      string
	RequestID   string
}

// IdempotencyScope identifies the operation protected by an idempotency key.
type IdempotencyScope string

const (
	ScopePlaceLimit  IdempotencyScope = "PLACE_LIMIT"
	ScopePlaceMarket IdempotencyScope = "PLACE_MARKET"
	ScopeCancel      IdempotencyScope = "CANCEL"
)

func (s IdempotencyScope) Valid() bool {
	return s == ScopePlaceLimit || s == ScopePlaceMarket || s == ScopeCancel
}

// IdempotencyStatus is the persisted final execution status for a key.
type IdempotencyStatus string

const (
	IdempotencySucceeded IdempotencyStatus = "SUCCEEDED"
	IdempotencyRejected  IdempotencyStatus = "REJECTED"
)

func (s IdempotencyStatus) Valid() bool {
	return s == IdempotencySucceeded || s == IdempotencyRejected
}

// MatchSummary captures the original maker-side match summary for replayable
// idempotent responses.
type MatchSummary struct {
	MakerOrderID uint64
	Price        PriceTicks
	Size         QtyUnits
}

// ResponseSummary captures the canonical result summary of the first attempt.
type ResponseSummary struct {
	HTTPStatus int
	Outcome    string
	Message    string
}

// IdempotencyResult is the complete persisted idempotency metadata. It is
// carried inside EventBatch.IdempotencyResult in the same EventBatch (and in
// future WAL record); clientOrderID alone is never sufficient to restore it.
type IdempotencyResult struct {
	ClientID                string
	Key                     string
	Scope                   IdempotencyScope
	RequestHash             [32]byte
	ExecutionStatus         IdempotencyStatus
	OrderID                 uint64
	OriginalResponseSummary ResponseSummary
	MatchesSummary          []MatchSummary
	WALSequence             uint64
	EventSequenceStart      uint64
	EventSequenceEnd        uint64
	CommandSequence         uint64
	CreatedAt               int64
	ExpiresAt               *int64
	RetentionPolicy         string
	SchemaVersion           uint8
}

// EventBatch is the atomic unit of ApplyBatch (and future WAL record). One
// command produces one complete, self-contained ordered batch of events.
type EventBatch struct {
	SchemaVersion     uint8
	WALSequence       uint64
	CommandSequence   uint64
	CommandType       string
	RequestID         string
	IdempotencyKey    string
	Events            []DomainEvent
	CreatedAt         int64
	IdempotencyResult *IdempotencyResult
}
