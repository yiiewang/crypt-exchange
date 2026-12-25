package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func main() {
	fmt.Println("Hello Crypto Exchange!")
	if err := runServer(":3000", defaultWALPath()); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

type OrderType = engine.OrderType

// writeJSON writes a JSON response with the same media type and encoder
// behavior the previous echo handlers produced.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

const (
	MarketOrder = engine.MarketOrder
	LimitOrder  = engine.LimitOrder
)

type Market = engine.Market

const (
	MarketETH = engine.MarketETH
)

// ExchangeConfig binds the Engine Genesis configuration with the preferred
// default market used by cancel requests that do not carry a market path.
type ExchangeConfig struct {
	Engine        engine.EngineConfig
	DefaultMarket Market
}

func DefaultExchangeConfig() ExchangeConfig {
	ec := engine.DefaultEngineConfig()
	return ExchangeConfig{
		Engine:        ec,
		DefaultMarket: Market(ec.Markets[0].Market),
	}
}

func validateExchangeConfig(cfg ExchangeConfig) error {
	if err := cfg.Engine.Validate(); err != nil {
		return err
	}
	if cfg.DefaultMarket == "" {
		return errors.New("default market is required")
	}
	for _, binding := range cfg.Engine.Markets {
		if binding.Market == string(cfg.DefaultMarket) {
			return nil
		}
	}
	return fmt.Errorf("default market %q is not configured", cfg.DefaultMarket)
}

type Exchange struct {
	engine        *engine.Engine
	defaultMarket Market
	config        ExchangeConfig
}

func newExchangeFromEngine(eng *engine.Engine, cfg ExchangeConfig) *Exchange {
	return &Exchange{engine: eng, defaultMarket: cfg.DefaultMarket, config: cfg}
}

func NewExchange() *Exchange {
	cfg := DefaultExchangeConfig()
	eng, err := engine.NewEngineWithConfig(cfg.Engine)
	if err != nil {
		panic(fmt.Sprintf("exchange: initialize engine: %v", err))
	}
	return newExchangeFromEngine(eng, cfg)
}

func NewExchangeWithConfig(cfg ExchangeConfig) (*Exchange, error) {
	if err := validateExchangeConfig(cfg); err != nil {
		return nil, err
	}
	eng, err := engine.NewEngineWithConfig(cfg.Engine)
	if err != nil {
		return nil, err
	}
	return newExchangeFromEngine(eng, cfg), nil
}

func NewExchangeWithWAL(path string) (*Exchange, error) {
	return NewExchangeWithWALConfig(path, DefaultExchangeConfig())
}

func NewExchangeWithWALConfig(path string, cfg ExchangeConfig) (*Exchange, error) {
	if err := validateExchangeConfig(cfg); err != nil {
		return nil, err
	}
	eng, err := engine.OpenEngineWithConfig(path, cfg.Engine)
	if err != nil {
		return nil, err
	}
	return newExchangeFromEngine(eng, cfg), nil
}

func (ex *Exchange) Close() {
	if err := ex.CloseWithError(); err != nil {
		fmt.Fprintf(os.Stderr, "exchange close error: %v\n", err)
	}
}

func (ex *Exchange) CloseWithError() error {
	if ex == nil || ex.engine == nil {
		return nil
	}
	return ex.engine.CloseWithError()
}

type PlaceOrderReq struct {
	Type   OrderType   `json:"type"` // limit or market
	Bid    bool        `json:"bid"`
	Size   json.Number `json:"size"`
	Price  json.Number `json:"price"`
	Market Market      `json:"market"`

	AccountID     json.RawMessage `json:"accountId"`
	ClientOrderID string          `json:"clientOrderId,omitempty"`

	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	ClientID       string `json:"clientId,omitempty"`
	RequestID      string `json:"requestId,omitempty"`
}

type MatchedOrder struct {
	Id    int64   `json:"id"`
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

func errorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, engine.ErrEngineClosed):
		return http.StatusServiceUnavailable, "engine closed"
	case errors.Is(err, engine.ErrEngineFailed), errors.Is(err, engine.ErrInternalState):
		return http.StatusInternalServerError, "internal error"
	case errors.Is(err, engine.ErrInsufficientLiquidity):
		return http.StatusBadRequest, "insufficient liquidity"
	case errors.Is(err, engine.ErrIdempotencyConflict):
		return http.StatusBadRequest, "idempotency conflict"
	case errors.Is(err, ledger.ErrResourceLimit):
		return http.StatusBadRequest, "resource limit exceeded"
	case errors.Is(err, engine.ErrOrderNotFound):
		return http.StatusBadRequest, "order not found"
	default:
		return http.StatusBadRequest, err.Error()
	}
}

func errorStatus(err error) int {
	status, _ := errorResponse(err)
	return status
}

func writeEngineError(w http.ResponseWriter, err error) {
	status, msg := errorResponse(err)
	writeJSON(w, status, map[string]any{"msg": msg})
}

func parseStrictPositiveUint(text string) (uint64, bool) {
	if text == "" {
		return 0, false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return 0, false
		}
	}
	value, err := strconv.ParseUint(text, 10, 64)
	if err != nil || value == 0 {
		return 0, false
	}
	return value, true
}

func chooseMetaField(headerVal, bodyVal, field string, maxLen int) (string, string) {
	if headerVal != "" && bodyVal != "" && headerVal != bodyVal {
		return "", fmt.Sprintf("conflicting %s in header and body", field)
	}
	value := headerVal
	if value == "" {
		value = bodyVal
	}
	if !ledger.ValidVisibleASCII(value, maxLen) {
		return "", fmt.Sprintf("missing or invalid %s", field)
	}
	return value, ""
}

func (ex *Exchange) handlePlaceOrder(w http.ResponseWriter, r *http.Request) {
	var placeOrderReq PlaceOrderReq
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&placeOrderReq); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "invalid request"})
		return
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "invalid request"})
		return
	}

	switch placeOrderReq.Type {
	case LimitOrder, MarketOrder:
	default:
		writeJSON(w, http.StatusExpectationFailed, map[string]any{
			"msg": "invalid order type",
		})
		return
	}

	idempotencyKey, msg := chooseMetaField(r.Header.Get("Idempotency-Key"), placeOrderReq.IdempotencyKey, "idempotencyKey", ledger.MaxKeyLength)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}
	clientID, msg := chooseMetaField(r.Header.Get("X-Client-ID"), placeOrderReq.ClientID, "clientId", ledger.MaxClientIDLength)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}
	requestID, msg := chooseMetaField(r.Header.Get("X-Request-ID"), placeOrderReq.RequestID, "requestId", ledger.MaxRequestIDLen)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}
	accountID, ok := parseStrictPositiveUint(string(placeOrderReq.AccountID))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "invalid accountId"})
		return
	}
	if !wal.ValidClientOrderID(placeOrderReq.ClientOrderID) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "invalid clientOrderId"})
		return
	}

	binding, ok := ex.engine.MarketBindingFor(placeOrderReq.Market)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "market not found"})
		return
	}
	spec := domain.MarketSpec{
		PriceScale: binding.PriceScale,
		QtyScale:   binding.QtyScale,
		TickSize:   domain.PriceTicks(binding.TickSize),
		LotSize:    domain.QtyUnits(binding.LotSize),
	}
	sizeUnits, err := domain.ParseQtyUnitsNumber(placeOrderReq.Size, spec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": err.Error()})
		return
	}
	var priceTicks domain.PriceTicks
	if placeOrderReq.Type == LimitOrder {
		priceTicks, err = domain.ParsePriceTicksNumber(placeOrderReq.Price, spec)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"msg": err.Error()})
			return
		}
	}

	reply, err := ex.engine.Submit(r.Context(), engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:          placeOrderReq.Type,
			Bid:           placeOrderReq.Bid,
			Market:        placeOrderReq.Market,
			UseFixedPoint: true,
			PriceTicks:    priceTicks,
			QtyUnits:      sizeUnits,
			ClientOrderID: placeOrderReq.ClientOrderID,
			AccountID:     accountID,
		},
		IdempotencyKey: idempotencyKey,
		ClientID:       clientID,
		RequestID:      requestID,
	})
	if err != nil {
		writeEngineError(w, err)
		return
	}

	if placeOrderReq.Type == LimitOrder {
		writeJSON(w, http.StatusOK, map[string]any{
			"msg": "limit order placed",
		})
		return
	}
	matchOrders := make([]*MatchedOrder, len(reply.Matches))
	for i, match := range reply.Matches {
		matchOrders[i] = &MatchedOrder{
			Id:    match.ID,
			Price: match.Price,
			Size:  match.Size,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"matches": matchOrders,
	})
	return
}

type Order struct {
	Id        int64   `json:"id"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
	Bid       bool    `json:"bid"`
	Timestamp int64   `json:"timestamp"`
}

type OrderbookRep struct {
	TotalBidVolume float64  `json:"totalBidVolume"`
	TotalAskVolume float64  `json:"totalAskVolume"`
	Asks           []*Order `json:"asks"`
	Bids           []*Order `json:"bids"`
}

func (ex *Exchange) handleGetBook(w http.ResponseWriter, r *http.Request) {
	market := Market(r.PathValue("market"))
	reply, err := ex.engine.Submit(r.Context(), engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: market},
	})
	if err != nil {
		writeEngineError(w, err)
		return
	}
	snapshot := reply.Book
	if snapshot == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"msg": "internal error"})
		return
	}
	orderbookRep := OrderbookRep{
		TotalBidVolume: snapshot.TotalBidVolume,
		TotalAskVolume: snapshot.TotalAskVolume,
		Asks:           make([]*Order, 0, len(snapshot.Asks)),
		Bids:           make([]*Order, 0, len(snapshot.Bids)),
	}
	for _, order := range snapshot.Asks {
		orderbookRep.Asks = append(orderbookRep.Asks, &Order{
			Id:        order.ID,
			Price:     order.Price,
			Size:      order.Size,
			Bid:       order.Bid,
			Timestamp: order.Timestamp,
		})
	}
	for _, order := range snapshot.Bids {
		orderbookRep.Bids = append(orderbookRep.Bids, &Order{
			Id:        order.ID,
			Price:     order.Price,
			Size:      order.Size,
			Bid:       order.Bid,
			Timestamp: order.Timestamp,
		})
	}
	writeJSON(w, http.StatusOK, orderbookRep)
	return
}

func (ex *Exchange) cancelOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseStrictPositiveUint(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "order not found"})
		return
	}
	accountID, ok := parseStrictPositiveUint(r.Header.Get("X-Account-ID"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": "invalid accountId"})
		return
	}
	idempotencyKey, msg := chooseMetaField(r.Header.Get("Idempotency-Key"), "", "idempotencyKey", ledger.MaxKeyLength)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}
	clientID, msg := chooseMetaField(r.Header.Get("X-Client-ID"), "", "clientId", ledger.MaxClientIDLength)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}
	requestID, msg := chooseMetaField(r.Header.Get("X-Request-ID"), "", "requestId", ledger.MaxRequestIDLen)
	if msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"msg": msg})
		return
	}

	_, err := ex.engine.Submit(r.Context(), engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:    ex.defaultMarket,
			OrderID:   id,
			AccountID: accountID,
		},
		IdempotencyKey: idempotencyKey,
		ClientID:       clientID,
		RequestID:      requestID,
	})
	if err != nil {
		writeEngineError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"msg": "order cancelled",
	})
	return
}
