package main

import (
	"context"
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
	"github.com/labstack/echo"
)

func main() {
	fmt.Println("Hello Crypto Exchange!")
	if err := runServer(":3000", defaultWALPath()); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

type OrderType = engine.OrderType

func httpErrorHandler(err error, c echo.Context) {
	fmt.Println(err)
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

func writeEngineError(c echo.Context, err error) error {
	if isContextError(err) {
		return err
	}
	status, msg := errorResponse(err)
	return c.JSON(status, map[string]any{"msg": msg})
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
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

func (ex *Exchange) handlePlaceOrder(c echo.Context) error {
	var placeOrderReq PlaceOrderReq
	dec := json.NewDecoder(c.Request().Body)
	dec.UseNumber()
	if err := dec.Decode(&placeOrderReq); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "invalid request"})
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "invalid request"})
	}

	switch placeOrderReq.Type {
	case LimitOrder, MarketOrder:
	default:
		return c.JSON(http.StatusExpectationFailed, map[string]any{
			"msg": "invalid order type",
		})
	}

	idempotencyKey, msg := chooseMetaField(c.Request().Header.Get("Idempotency-Key"), placeOrderReq.IdempotencyKey, "idempotencyKey", ledger.MaxKeyLength)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}
	clientID, msg := chooseMetaField(c.Request().Header.Get("X-Client-ID"), placeOrderReq.ClientID, "clientId", ledger.MaxClientIDLength)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}
	requestID, msg := chooseMetaField(c.Request().Header.Get("X-Request-ID"), placeOrderReq.RequestID, "requestId", ledger.MaxRequestIDLen)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}
	accountID, ok := parseStrictPositiveUint(string(placeOrderReq.AccountID))
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "invalid accountId"})
	}
	if !wal.ValidClientOrderID(placeOrderReq.ClientOrderID) {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "invalid clientOrderId"})
	}

	binding, ok := ex.engine.MarketBindingFor(placeOrderReq.Market)
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "market not found"})
	}
	spec := domain.MarketSpec{
		PriceScale: binding.PriceScale,
		QtyScale:   binding.QtyScale,
		TickSize:   domain.PriceTicks(binding.TickSize),
		LotSize:    domain.QtyUnits(binding.LotSize),
	}
	sizeUnits, err := domain.ParseQtyUnitsNumber(placeOrderReq.Size, spec)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": err.Error()})
	}
	var priceTicks domain.PriceTicks
	if placeOrderReq.Type == LimitOrder {
		priceTicks, err = domain.ParsePriceTicksNumber(placeOrderReq.Price, spec)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]any{"msg": err.Error()})
		}
	}

	reply, err := ex.engine.Submit(c.Request().Context(), engine.Command{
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
		return writeEngineError(c, err)
	}

	if placeOrderReq.Type == LimitOrder {
		return c.JSON(http.StatusOK, map[string]any{
			"msg": "limit order placed",
		})
	}
	matchOrders := make([]*MatchedOrder, len(reply.Matches))
	for i, match := range reply.Matches {
		matchOrders[i] = &MatchedOrder{
			Id:    match.ID,
			Price: match.Price,
			Size:  match.Size,
		}
	}
	return c.JSON(http.StatusOK, map[string]any{
		"matches": matchOrders,
	})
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

func (ex *Exchange) handleGetBook(c echo.Context) error {
	market := Market(c.Param("market"))
	reply, err := ex.engine.Submit(c.Request().Context(), engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: market},
	})
	if err != nil {
		return writeEngineError(c, err)
	}
	snapshot := reply.Book
	if snapshot == nil {
		return c.JSON(http.StatusInternalServerError, map[string]any{"msg": "internal error"})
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
	return c.JSON(http.StatusOK, orderbookRep)
}

func (ex *Exchange) cancelOrder(c echo.Context) error {
	id, ok := parseStrictPositiveUint(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "order not found"})
	}
	accountID, ok := parseStrictPositiveUint(c.Request().Header.Get("X-Account-ID"))
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": "invalid accountId"})
	}
	idempotencyKey, msg := chooseMetaField(c.Request().Header.Get("Idempotency-Key"), "", "idempotencyKey", ledger.MaxKeyLength)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}
	clientID, msg := chooseMetaField(c.Request().Header.Get("X-Client-ID"), "", "clientId", ledger.MaxClientIDLength)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}
	requestID, msg := chooseMetaField(c.Request().Header.Get("X-Request-ID"), "", "requestId", ledger.MaxRequestIDLen)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]any{"msg": msg})
	}

	_, err := ex.engine.Submit(c.Request().Context(), engine.Command{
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
		return writeEngineError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"msg": "order cancelled",
	})
}
