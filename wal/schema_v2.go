package wal

import (
	"encoding/json"

	"github.com/cloakscn/crypto-exchange/domain"
)

// SchemaVersionV2 is the EventBatch schema version understood by the strict
// V2 codec. It is independent from the WAL frame FormatVersion.
const SchemaVersionV2 uint8 = 2

// V2EventBatch is the strict, versioned EventBatch DTO for schemaVersion=2.
// IdempotencyKey and IdempotencyResult are pointers so absence can be told
// apart from explicit null. AccountVersionChanges is always present in JSON;
// nil in Go denotes a missing field and is rejected by the V2 encoder.
type V2EventBatch struct {
	SchemaVersion         uint8                  `json:"schemaVersion"`
	WALSequence           uint64                 `json:"walSequence"`
	CommandSequence       uint64                 `json:"commandSequence"`
	CommandType           string                 `json:"commandType"`
	RequestID             string                 `json:"requestId"`
	IdempotencyKey        *string                `json:"idempotencyKey,omitempty"`
	Events                []V2Event              `json:"events"`
	CreatedAt             int64                  `json:"createdAt"`
	IdempotencyResult     *V2IdempotencyResult   `json:"idempotencyResult,omitempty"`
	AccountVersionChanges []AccountVersionChange `json:"accountVersionChanges"`
}

// V2Event is the outer {type,data} dispatch wrapper used by V2 EventBatch.
type V2Event struct {
	Type string          `json:"type"`
	Data V2EventEnvelope `json:"data"`
}

// V2EventEnvelope is the fixed V2 event envelope. Payload contains the raw
// event-specific JSON object; the V2 decoder validates it as a typed payload
// for the declared EventType before accepting the batch.
type V2EventEnvelope struct {
	EventSequence  uint64          `json:"eventSequence"`
	SchemaVersion  uint8           `json:"schemaVersion"`
	EventType      string          `json:"eventType"`
	PayloadVersion uint8           `json:"payloadVersion"`
	Scope          string          `json:"scope"`
	Market         string          `json:"market"`
	Timestamp      int64           `json:"timestamp"`
	Payload        json.RawMessage `json:"payload"`
}

// AccountVersionChange is one entry of accountVersionChanges. The Go field
// name is AccountID; the only accepted JSON key is accountId.
type AccountVersionChange struct {
	AccountID        uint64 `json:"accountId"`
	ExpectedSequence uint64 `json:"expectedSequence"`
	NewSequence      uint64 `json:"newSequence"`
}

// Record is one decoded WAL record with exactly one of V1 or V2 populated.
type Record struct {
	WALSequence    uint64
	FrameTimestamp int64
	SchemaVersion  uint8
	V1             *domain.EventBatch
	V2             *V2EventBatch
}

// V2ResponseSummary is the structured original response summary.
type V2ResponseSummary struct {
	HTTPStatus int32  `json:"httpStatus"`
	Outcome    string `json:"outcome"`
	Message    string `json:"message"`
}

// V2MatchSummary is one entry of the V2 matchesSummary array.
type V2MatchSummary struct {
	MakerOrderID uint64 `json:"makerOrderId"`
	Price        int64  `json:"price"`
	Size         int64  `json:"size"`
}

// V2ManagementResult carries the result-kind specific management fields. Only
// fields for the selected ResultKind are present; nil pointers encode absence.
type V2ManagementResult struct {
	AccountID           *uint64   `json:"accountId,omitempty"`
	AccountType         *string   `json:"accountType,omitempty"`
	PreviousStatus      *string   `json:"previousStatus,omitempty"`
	NewStatus           *string   `json:"newStatus,omitempty"`
	AssetID             *string   `json:"assetId,omitempty"`
	Scale               *uint8    `json:"scale,omitempty"`
	CreditID            *uint64   `json:"creditId,omitempty"`
	JournalID           *uint64   `json:"journalId,omitempty"`
	Amount              *int64    `json:"amount,omitempty"`
	ControlVersion      *uint64   `json:"controlVersion,omitempty"`
	ConfigHash          *[32]byte `json:"configHash,omitempty"`
	FundsModeEnabled    *bool     `json:"fundsModeEnabled,omitempty"`
	FundsTradingEnabled *bool     `json:"fundsTradingEnabled,omitempty"`
}

// V2IdempotencyResult is the strict V2 idempotency result DTO. ORDER results
// carry OrderID and MatchesSummary; management results carry ManagementResult.
type V2IdempotencyResult struct {
	ClientID                string              `json:"clientId"`
	Key                     string              `json:"key"`
	Scope                   string              `json:"scope"`
	RequestHash             [32]byte            `json:"requestHash"`
	ExecutionStatus         string              `json:"executionStatus"`
	OriginalResponseSummary V2ResponseSummary   `json:"originalResponseSummary"`
	OrderID                 *uint64             `json:"orderId,omitempty"`
	MatchesSummary          *[]V2MatchSummary   `json:"matchesSummary,omitempty"`
	ManagementResult        *V2ManagementResult `json:"managementResult,omitempty"`
	WALSequence             uint64              `json:"walSequence"`
	EventSequenceStart      uint64              `json:"eventSequenceStart"`
	EventSequenceEnd        uint64              `json:"eventSequenceEnd"`
	CommandSequence         uint64              `json:"commandSequence"`
	CreatedAt               int64               `json:"createdAt"`
	ExpiresAt               *int64              `json:"expiresAt"`
	RetentionPolicy         string              `json:"retentionPolicy"`
	SchemaVersion           uint8               `json:"schemaVersion"`
	ResultKind              string              `json:"resultKind"`
}

// V2Flags is the nested flags object.
type V2Flags struct {
	FundsModeEnabled    bool `json:"fundsModeEnabled"`
	FundsTradingEnabled bool `json:"fundsTradingEnabled"`
}

// V2Posting is one nested posting entry.
type V2Posting struct {
	AccountID         uint64 `json:"accountId"`
	LedgerAccountCode string `json:"ledgerAccountCode"`
	AssetID           string `json:"assetId"`
	Direction         string `json:"direction"`
	Amount            int64  `json:"amount"`
}

// V2 order and trade payloads.
type V2OrderAcceptedPayload struct {
	OrderID       uint64 `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	RequestID     string `json:"requestId"`
	Origin        string `json:"origin"`
	AccountID     uint64 `json:"accountId"`
	ReservationID uint64 `json:"reservationId"`
	Side          string `json:"side"`
	OrderType     string `json:"orderType"`
	Price         int64  `json:"price"`
	OriginalSize  int64  `json:"originalSize"`
	OrderVersion  uint64 `json:"orderVersion"`
}

type V2OrderRejectedPayload struct {
	OrderID       uint64 `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	RequestID     string `json:"requestId"`
	Origin        string `json:"origin"`
	AccountID     uint64 `json:"accountId"`
	ReservationID uint64 `json:"reservationId"`
	Side          string `json:"side"`
	OrderType     string `json:"orderType"`
	Price         int64  `json:"price"`
	OriginalSize  int64  `json:"originalSize"`
	Reason        string `json:"reason"`
	OrderVersion  uint64 `json:"orderVersion"`
}

type V2OrderOpenedPayload struct {
	OrderID       uint64 `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
	Origin        string `json:"origin"`
	AccountID     uint64 `json:"accountId"`
	ReservationID uint64 `json:"reservationId"`
	Side          string `json:"side"`
	Price         int64  `json:"price"`
	RemainingSize int64  `json:"remainingSize"`
	OrderVersion  uint64 `json:"orderVersion"`
	PlacementSeq  uint64 `json:"placementSeq"`
}

type V2TradeExecutedPayload struct {
	TradeID              uint64 `json:"tradeId"`
	Origin               string `json:"origin"`
	TakerOrderID         uint64 `json:"takerOrderId"`
	MakerOrderID         uint64 `json:"makerOrderId"`
	Price                int64  `json:"price"`
	Quantity             int64  `json:"quantity"`
	TakerSide            string `json:"takerSide"`
	MakerSide            string `json:"makerSide"`
	ExpectedTakerVersion uint64 `json:"expectedTakerVersion"`
	ExpectedMakerVersion uint64 `json:"expectedMakerVersion"`
	CommandSequence      uint64 `json:"commandSequence"`
	RequestID            string `json:"requestId"`
	TakerClientOrderID   string `json:"takerClientOrderId"`
	MakerClientOrderID   string `json:"makerClientOrderId"`
}

type V2OrderPartiallyFilledPayload struct {
	OrderID              uint64 `json:"orderId"`
	ClientOrderID        string `json:"clientOrderId"`
	Origin               string `json:"origin"`
	AccountID            uint64 `json:"accountId"`
	ReservationID        uint64 `json:"reservationId"`
	TradeID              uint64 `json:"tradeId"`
	FillSize             int64  `json:"fillSize"`
	CumulativeFilledSize int64  `json:"cumulativeFilledSize"`
	RemainingSize        int64  `json:"remainingSize"`
	OrderVersion         uint64 `json:"orderVersion"`
	ExecutedPrice        int64  `json:"executedPrice"`
}

type V2OrderFilledPayload V2OrderPartiallyFilledPayload

type V2OrderCanceledPayload struct {
	OrderID              uint64 `json:"orderId"`
	ClientOrderID        string `json:"clientOrderId"`
	RequestID            string `json:"requestId"`
	Origin               string `json:"origin"`
	AccountID            uint64 `json:"accountId"`
	ReservationID        uint64 `json:"reservationId"`
	CanceledSize         int64  `json:"canceledSize"`
	CumulativeFilledSize int64  `json:"cumulativeFilledSize"`
	RemainingSize        int64  `json:"remainingSize"`
	OrderVersion         uint64 `json:"orderVersion"`
	Reason               string `json:"reason"`
}

// V2 management and funding payloads.
type V2AccountCreatedPayload struct {
	AccountID   uint64 `json:"accountId"`
	AccountType string `json:"accountType"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"createdAt"`
}

type V2AccountStatusChangedPayload struct {
	AccountID      uint64 `json:"accountId"`
	ExpectedStatus string `json:"expectedStatus"`
	NewStatus      string `json:"newStatus"`
	Reason         string `json:"reason"`
	Actor          string `json:"actor"`
}

type V2AssetCreatedPayload struct {
	AssetID   string `json:"assetId"`
	Scale     uint8  `json:"scale"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"createdAt"`
}

type V2AssetStatusChangedPayload struct {
	AssetID        string `json:"assetId"`
	ExpectedStatus string `json:"expectedStatus"`
	NewStatus      string `json:"newStatus"`
	Reason         string `json:"reason"`
}

type V2FundsModePreparedPayload struct {
	ControlVersion        uint64   `json:"controlVersion"`
	ExpectedPreviousFlags V2Flags  `json:"expectedPreviousFlags"`
	NewFlags              V2Flags  `json:"newFlags"`
	ConfigHash            [32]byte `json:"configHash"`
	Reason                string   `json:"reason"`
	Actor                 string   `json:"actor"`
}

type V2FundsTradingActivatedPayload V2FundsModePreparedPayload

type V2SimulatedCreditAppliedPayload struct {
	CreditID      uint64 `json:"creditId"`
	AccountID     uint64 `json:"accountId"`
	AssetID       string `json:"assetId"`
	Amount        int64  `json:"amount"`
	JournalID     uint64 `json:"journalId"`
	SourceType    string `json:"sourceType"`
	SourceID      uint64 `json:"sourceId"`
	SourceOrdinal uint32 `json:"sourceOrdinal"`
	RequestID     string `json:"requestId"`
}

type V2JournalPostedPayload struct {
	JournalID     uint64      `json:"journalId"`
	SourceType    string      `json:"sourceType"`
	SourceID      uint64      `json:"sourceId"`
	SourceOrdinal uint32      `json:"sourceOrdinal"`
	AssetID       string      `json:"assetId"`
	ReservationID uint64      `json:"reservationId"`
	Postings      []V2Posting `json:"postings"`
}

type V2ReservationCreatedPayload struct {
	ReservationID    uint64 `json:"reservationId"`
	AccountID        uint64 `json:"accountId"`
	OrderID          uint64 `json:"orderId"`
	AssetID          string `json:"assetId"`
	InitialAmount    int64  `json:"initialAmount"`
	RemainingAmount  int64  `json:"remainingAmount"`
	ConsumedAmount   int64  `json:"consumedAmount"`
	ReleasedAmount   int64  `json:"releasedAmount"`
	Status           string `json:"status"`
	Version          uint64 `json:"version"`
	FundingJournalID uint64 `json:"fundingJournalId"`
	SourceOrdinal    uint32 `json:"sourceOrdinal"`
}

type V2ReservationConsumedPayload struct {
	ReservationID   uint64 `json:"reservationId"`
	SourceType      string `json:"sourceType"`
	SourceID        uint64 `json:"sourceId"`
	SourceOrdinal   uint32 `json:"sourceOrdinal"`
	Amount          int64  `json:"amount"`
	RemainingBefore int64  `json:"remainingBefore"`
	RemainingAfter  int64  `json:"remainingAfter"`
	JournalID       uint64 `json:"journalId"`
	Reason          string `json:"reason"`
}

type V2ReservationReleasedPayload V2ReservationConsumedPayload

type V2TradeSettledPayload struct {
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
