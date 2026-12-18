package wal

type CommandType string

const (
	CommandPlaceLimit           CommandType = "PLACE_LIMIT"
	CommandPlaceMarket          CommandType = "PLACE_MARKET"
	CommandCancel               CommandType = "CANCEL"
	CommandCreateAccount        CommandType = "CREATE_ACCOUNT"
	CommandChangeAccountStatus  CommandType = "CHANGE_ACCOUNT_STATUS"
	CommandCreateAsset          CommandType = "CREATE_ASSET"
	CommandChangeAssetStatus    CommandType = "CHANGE_ASSET_STATUS"
	CommandSimulatedCredit      CommandType = "SIMULATED_CREDIT"
	CommandPrepareFundsMode     CommandType = "PREPARE_FUNDS_MODE"
	CommandActivateFundsTrading CommandType = "ACTIVATE_FUNDS_TRADING"
)

type EnvelopeScope string

const (
	ScopeGlobal EnvelopeScope = "GLOBAL"
	ScopeMarket EnvelopeScope = "MARKET"
)

type ResultKind string

const (
	ResultOrder                 ResultKind = "ORDER"
	ResultAccountCreated        ResultKind = "ACCOUNT_CREATED"
	ResultAccountStatusChanged  ResultKind = "ACCOUNT_STATUS_CHANGED"
	ResultAssetCreated          ResultKind = "ASSET_CREATED"
	ResultAssetStatusChanged    ResultKind = "ASSET_STATUS_CHANGED"
	ResultCreditApplied         ResultKind = "CREDIT_APPLIED"
	ResultFundsModePrepared     ResultKind = "FUNDS_MODE_PREPARED"
	ResultFundsTradingActivated ResultKind = "FUNDS_TRADING_ACTIVATED"
)

type ExecutionStatus string

const (
	ExecutionSucceeded ExecutionStatus = "SUCCEEDED"
	ExecutionRejected  ExecutionStatus = "REJECTED"
)

type EventType string

const (
	EventAccountCreated         EventType = "AccountCreated"
	EventAccountStatusChanged   EventType = "AccountStatusChanged"
	EventAssetCreated           EventType = "AssetCreated"
	EventAssetStatusChanged     EventType = "AssetStatusChanged"
	EventFundsModePrepared      EventType = "FundsModePrepared"
	EventFundsTradingActivated  EventType = "FundsTradingActivated"
	EventSimulatedCreditApplied EventType = "SimulatedCreditApplied"
	EventJournalPosted          EventType = "JournalPosted"
	EventReservationCreated     EventType = "ReservationCreated"
	EventReservationConsumed    EventType = "ReservationConsumed"
	EventReservationReleased    EventType = "ReservationReleased"
	EventTradeSettled           EventType = "TradeSettled"
	EventOrderAccepted          EventType = "OrderAccepted"
	EventOrderRejected          EventType = "OrderRejected"
	EventOrderOpened            EventType = "OrderOpened"
	EventTradeExecuted          EventType = "TradeExecuted"
	EventOrderPartiallyFilled   EventType = "OrderPartiallyFilled"
	EventOrderFilled            EventType = "OrderFilled"
	EventOrderCanceled          EventType = "OrderCanceled"
)

type AccountType string

const (
	AccountUser   AccountType = "USER"
	AccountSystem AccountType = "SYSTEM"
)

type AccountStatus string

const (
	AccountActive AccountStatus = "ACTIVE"
	AccountFrozen AccountStatus = "FROZEN"
)

type AssetStatus string

const (
	AssetActive   AssetStatus = "ACTIVE"
	AssetDisabled AssetStatus = "DISABLED"
)

type ReservationStatus string

const (
	ReservationActive ReservationStatus = "ACTIVE"
	ReservationClosed ReservationStatus = "CLOSED"
)

type Direction string

const (
	DirectionDebit  Direction = "DEBIT"
	DirectionCredit Direction = "CREDIT"
)

type LedgerAccountCode string

const (
	LedgerUserAvailable    LedgerAccountCode = "USER_AVAILABLE"
	LedgerUserReserved     LedgerAccountCode = "USER_RESERVED"
	LedgerExchangeCustody  LedgerAccountCode = "EXCHANGE_CUSTODY"
	LedgerExternalClearing LedgerAccountCode = "EXTERNAL_CLEARING"
	LedgerFeeRevenue       LedgerAccountCode = "FEE_REVENUE"
)

type Side string

const (
	SideBid Side = "BID"
	SideAsk Side = "ASK"
)

type OrderType string

const (
	OrderLimit  OrderType = "LIMIT"
	OrderMarket OrderType = "MARKET"
)

type OrderRejectedReason string

const (
	OrderRejectedInsufficientLiquidity OrderRejectedReason = "INSUFFICIENT_LIQUIDITY"
)

type OrderCanceledReason string

const (
	OrderCanceledByClient OrderCanceledReason = "CANCELED"
)

type Actor string

const (
	ActorClient Actor = "CLIENT"
	ActorSystem Actor = "SYSTEM"
)

type JournalSourceType string

const (
	JournalOrderFunding      JournalSourceType = "ORDER_FUNDING"
	JournalTradeSettlement   JournalSourceType = "TRADE_SETTLEMENT"
	JournalOrderCancellation JournalSourceType = "ORDER_CANCELLATION"
	JournalSimulatedCredit   JournalSourceType = "SIMULATED_CREDIT"
)

type ReservationSourceType string

const (
	ReservationOrderFunding      ReservationSourceType = "ORDER_FUNDING"
	ReservationTradeSettlement   ReservationSourceType = "TRADE_SETTLEMENT"
	ReservationOrderCancellation ReservationSourceType = "ORDER_CANCELLATION"
)

type ReservationReason string

const (
	ReservationReasonOrderCancellation ReservationReason = "ORDER_CANCELLATION"
	ReservationReasonTradeSettlement   ReservationReason = "TRADE_SETTLEMENT"
	ReservationReasonPriceImprovement  ReservationReason = "PRICE_IMPROVEMENT"
)

const RetentionPolicyPermanent = "permanent"

type EventBatch struct {
	WALSequence           uint64                 `json:"walSequence"`
	CommandSequence       uint64                 `json:"commandSequence"`
	CommandType           CommandType            `json:"commandType"`
	RequestID             string                 `json:"requestId"`
	IdempotencyKey        *string                `json:"idempotencyKey,omitempty"`
	Events                []Event                `json:"events"`
	CreatedAt             int64                  `json:"createdAt"`
	IdempotencyResult     *IdempotencyResult     `json:"idempotencyResult,omitempty"`
	AccountVersionChanges []AccountVersionChange `json:"accountVersionChanges"`
}

type Event struct {
	Type EventType     `json:"type"`
	Data EventEnvelope `json:"data"`
}

// EventPayload is the closed set of strongly typed event payload DTOs.
type EventPayload interface {
	eventPayload()
}

type EventEnvelope struct {
	EventSequence uint64        `json:"eventSequence"`
	EventType     EventType     `json:"eventType"`
	Scope         EnvelopeScope `json:"scope"`
	Market        string        `json:"market"`
	Timestamp     int64         `json:"timestamp"`
	Payload       EventPayload  `json:"payload"`
}

type AccountVersionChange struct {
	AccountID        uint64 `json:"accountId"`
	ExpectedSequence uint64 `json:"expectedSequence"`
	NewSequence      uint64 `json:"newSequence"`
}

type ResponseSummary struct {
	HTTPStatus int32  `json:"httpStatus"`
	Outcome    string `json:"outcome"`
	Message    string `json:"message"`
}

type MatchSummary struct {
	MakerOrderID uint64 `json:"makerOrderId"`
	Price        int64  `json:"price"`
	Size         int64  `json:"size"`
}

type ManagementResult struct {
	AccountID           *uint64      `json:"accountId,omitempty"`
	AccountType         *AccountType `json:"accountType,omitempty"`
	PreviousStatus      *string      `json:"previousStatus,omitempty"`
	NewStatus           *string      `json:"newStatus,omitempty"`
	AssetID             *string      `json:"assetId,omitempty"`
	Scale               *uint8       `json:"scale,omitempty"`
	CreditID            *uint64      `json:"creditId,omitempty"`
	JournalID           *uint64      `json:"journalId,omitempty"`
	Amount              *int64       `json:"amount,omitempty"`
	ControlVersion      *uint64      `json:"controlVersion,omitempty"`
	ConfigHash          *[32]byte    `json:"configHash,omitempty"`
	FundsModeEnabled    *bool        `json:"fundsModeEnabled,omitempty"`
	FundsTradingEnabled *bool        `json:"fundsTradingEnabled,omitempty"`
}

type IdempotencyResult struct {
	ClientID                string            `json:"clientId"`
	Key                     string            `json:"key"`
	Scope                   CommandType       `json:"scope"`
	RequestHash             [32]byte          `json:"requestHash"`
	ExecutionStatus         ExecutionStatus   `json:"executionStatus"`
	OriginalResponseSummary ResponseSummary   `json:"originalResponseSummary"`
	OrderID                 *uint64           `json:"orderId,omitempty"`
	MatchesSummary          *[]MatchSummary   `json:"matchesSummary,omitempty"`
	ManagementResult        *ManagementResult `json:"managementResult,omitempty"`
	WALSequence             uint64            `json:"walSequence"`
	EventSequenceStart      uint64            `json:"eventSequenceStart"`
	EventSequenceEnd        uint64            `json:"eventSequenceEnd"`
	CommandSequence         uint64            `json:"commandSequence"`
	CreatedAt               int64             `json:"createdAt"`
	ExpiresAt               *int64            `json:"expiresAt"`
	RetentionPolicy         string            `json:"retentionPolicy"`
	ResultKind              ResultKind        `json:"resultKind"`
}

type Flags struct {
	FundsModeEnabled    bool `json:"fundsModeEnabled"`
	FundsTradingEnabled bool `json:"fundsTradingEnabled"`
}

type Posting struct {
	AccountID         uint64            `json:"accountId"`
	LedgerAccountCode LedgerAccountCode `json:"ledgerAccountCode"`
	AssetID           string            `json:"assetId"`
	Direction         Direction         `json:"direction"`
	Amount            int64             `json:"amount"`
}

type OrderAcceptedPayload struct {
	OrderID       uint64    `json:"orderId"`
	ClientOrderID string    `json:"clientOrderId"`
	RequestID     string    `json:"requestId"`
	AccountID     uint64    `json:"accountId"`
	ReservationID uint64    `json:"reservationId"`
	Side          Side      `json:"side"`
	OrderType     OrderType `json:"orderType"`
	Price         int64     `json:"price"`
	OriginalSize  int64     `json:"originalSize"`
	OrderVersion  uint64    `json:"orderVersion"`
}

type OrderRejectedPayload struct {
	OrderID       uint64              `json:"orderId"`
	ClientOrderID string              `json:"clientOrderId"`
	RequestID     string              `json:"requestId"`
	AccountID     uint64              `json:"accountId"`
	ReservationID uint64              `json:"reservationId"`
	Side          Side                `json:"side"`
	OrderType     OrderType           `json:"orderType"`
	Price         int64               `json:"price"`
	OriginalSize  int64               `json:"originalSize"`
	Reason        OrderRejectedReason `json:"reason"`
	OrderVersion  uint64              `json:"orderVersion"`
}

type OrderOpenedPayload struct {
	OrderID       uint64 `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	AccountID     uint64 `json:"accountId"`
	ReservationID uint64 `json:"reservationId"`
	Side          Side   `json:"side"`
	Price         int64  `json:"price"`
	RemainingSize int64  `json:"remainingSize"`
	OrderVersion  uint64 `json:"orderVersion"`
	PlacementSeq  uint64 `json:"placementSeq"`
}

type TradeExecutedPayload struct {
	TradeID              uint64 `json:"tradeId"`
	TakerOrderID         uint64 `json:"takerOrderId"`
	MakerOrderID         uint64 `json:"makerOrderId"`
	Price                int64  `json:"price"`
	Quantity             int64  `json:"quantity"`
	TakerSide            Side   `json:"takerSide"`
	MakerSide            Side   `json:"makerSide"`
	ExpectedTakerVersion uint64 `json:"expectedTakerVersion"`
	ExpectedMakerVersion uint64 `json:"expectedMakerVersion"`
	CommandSequence      uint64 `json:"commandSequence"`
	RequestID            string `json:"requestId"`
	TakerClientOrderID   string `json:"takerClientOrderId"`
	MakerClientOrderID   string `json:"makerClientOrderId"`
}

type OrderPartiallyFilledPayload struct {
	OrderID              uint64 `json:"orderId"`
	ClientOrderID        string `json:"clientOrderId"`
	AccountID            uint64 `json:"accountId"`
	ReservationID        uint64 `json:"reservationId"`
	TradeID              uint64 `json:"tradeId"`
	FillSize             int64  `json:"fillSize"`
	CumulativeFilledSize int64  `json:"cumulativeFilledSize"`
	RemainingSize        int64  `json:"remainingSize"`
	OrderVersion         uint64 `json:"orderVersion"`
	ExecutedPrice        int64  `json:"executedPrice"`
}

type OrderFilledPayload OrderPartiallyFilledPayload

type OrderCanceledPayload struct {
	OrderID              uint64              `json:"orderId"`
	ClientOrderID        string              `json:"clientOrderId"`
	RequestID            string              `json:"requestId"`
	AccountID            uint64              `json:"accountId"`
	ReservationID        uint64              `json:"reservationId"`
	CanceledSize         int64               `json:"canceledSize"`
	CumulativeFilledSize int64               `json:"cumulativeFilledSize"`
	RemainingSize        int64               `json:"remainingSize"`
	OrderVersion         uint64              `json:"orderVersion"`
	Reason               OrderCanceledReason `json:"reason"`
}

type AccountCreatedPayload struct {
	AccountID   uint64        `json:"accountId"`
	AccountType AccountType   `json:"accountType"`
	Status      AccountStatus `json:"status"`
	CreatedAt   int64         `json:"createdAt"`
}

type AccountStatusChangedPayload struct {
	AccountID      uint64        `json:"accountId"`
	ExpectedStatus AccountStatus `json:"expectedStatus"`
	NewStatus      AccountStatus `json:"newStatus"`
	Reason         string        `json:"reason"`
	Actor          Actor         `json:"actor"`
}

type AssetCreatedPayload struct {
	AssetID   string      `json:"assetId"`
	Scale     uint8       `json:"scale"`
	Status    AssetStatus `json:"status"`
	CreatedAt int64       `json:"createdAt"`
}

type AssetStatusChangedPayload struct {
	AssetID        string      `json:"assetId"`
	ExpectedStatus AssetStatus `json:"expectedStatus"`
	NewStatus      AssetStatus `json:"newStatus"`
	Reason         string      `json:"reason"`
}

type FundsModePreparedPayload struct {
	ControlVersion        uint64   `json:"controlVersion"`
	ExpectedPreviousFlags Flags    `json:"expectedPreviousFlags"`
	NewFlags              Flags    `json:"newFlags"`
	ConfigHash            [32]byte `json:"configHash"`
	Reason                string   `json:"reason"`
	Actor                 Actor    `json:"actor"`
}

type FundsTradingActivatedPayload FundsModePreparedPayload

type SimulatedCreditAppliedPayload struct {
	CreditID      uint64            `json:"creditId"`
	AccountID     uint64            `json:"accountId"`
	AssetID       string            `json:"assetId"`
	Amount        int64             `json:"amount"`
	JournalID     uint64            `json:"journalId"`
	SourceType    JournalSourceType `json:"sourceType"`
	SourceID      uint64            `json:"sourceId"`
	SourceOrdinal uint32            `json:"sourceOrdinal"`
	RequestID     string            `json:"requestId"`
}

type JournalPostedPayload struct {
	JournalID     uint64            `json:"journalId"`
	SourceType    JournalSourceType `json:"sourceType"`
	SourceID      uint64            `json:"sourceId"`
	SourceOrdinal uint32            `json:"sourceOrdinal"`
	AssetID       string            `json:"assetId"`
	ReservationID uint64            `json:"reservationId"`
	Postings      []Posting         `json:"postings"`
}

type ReservationCreatedPayload struct {
	ReservationID    uint64            `json:"reservationId"`
	AccountID        uint64            `json:"accountId"`
	OrderID          uint64            `json:"orderId"`
	AssetID          string            `json:"assetId"`
	InitialAmount    int64             `json:"initialAmount"`
	RemainingAmount  int64             `json:"remainingAmount"`
	ConsumedAmount   int64             `json:"consumedAmount"`
	ReleasedAmount   int64             `json:"releasedAmount"`
	Status           ReservationStatus `json:"status"`
	Version          uint64            `json:"version"`
	FundingJournalID uint64            `json:"fundingJournalId"`
	SourceOrdinal    uint32            `json:"sourceOrdinal"`
}

type ReservationConsumedPayload struct {
	ReservationID   uint64                `json:"reservationId"`
	SourceType      ReservationSourceType `json:"sourceType"`
	SourceID        uint64                `json:"sourceId"`
	SourceOrdinal   uint32                `json:"sourceOrdinal"`
	Amount          int64                 `json:"amount"`
	RemainingBefore int64                 `json:"remainingBefore"`
	RemainingAfter  int64                 `json:"remainingAfter"`
	JournalID       uint64                `json:"journalId"`
	Reason          ReservationReason     `json:"reason"`
}

type ReservationReleasedPayload ReservationConsumedPayload

type TradeSettledPayload struct {
	TradeID             uint64 `json:"tradeId"`
	SettlementGroupID   uint64 `json:"settlementGroupId"`
	BuyerAccountID      uint64 `json:"buyerAccountId"`
	SellerAccountID     uint64 `json:"sellerAccountId"`
	BuyerReservationID  uint64 `json:"buyerReservationId"`
	SellerReservationID uint64 `json:"sellerReservationId"`
	BaseAssetID         string `json:"baseAssetId"`
	QuoteAssetID        string `json:"quoteAssetId"`
	BaseAmount          int64  `json:"baseAmount"`
	QuoteAmount         int64  `json:"quoteAmount"`
	BuyerConsumedQuote  int64  `json:"buyerConsumedQuote"`
	BuyerReleasedQuote  int64  `json:"buyerReleasedQuote"`
	SellerConsumedBase  int64  `json:"sellerConsumedBase"`
	SellerBaseReleased  int64  `json:"sellerBaseReleased"`
	QuoteJournalID      uint64 `json:"quoteJournalId"`
	BaseJournalID       uint64 `json:"baseJournalId"`
}

func (*OrderAcceptedPayload) eventPayload()          {}
func (*OrderRejectedPayload) eventPayload()          {}
func (*OrderOpenedPayload) eventPayload()            {}
func (*TradeExecutedPayload) eventPayload()          {}
func (*OrderPartiallyFilledPayload) eventPayload()   {}
func (*OrderFilledPayload) eventPayload()            {}
func (*OrderCanceledPayload) eventPayload()          {}
func (*AccountCreatedPayload) eventPayload()         {}
func (*AccountStatusChangedPayload) eventPayload()   {}
func (*AssetCreatedPayload) eventPayload()           {}
func (*AssetStatusChangedPayload) eventPayload()     {}
func (*FundsModePreparedPayload) eventPayload()      {}
func (*FundsTradingActivatedPayload) eventPayload()  {}
func (*SimulatedCreditAppliedPayload) eventPayload() {}
func (*JournalPostedPayload) eventPayload()          {}
func (*ReservationCreatedPayload) eventPayload()     {}
func (*ReservationConsumedPayload) eventPayload()    {}
func (*ReservationReleasedPayload) eventPayload()    {}
func (*TradeSettledPayload) eventPayload()           {}
