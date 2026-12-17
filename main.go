package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/engine"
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

type Exchange struct {
	engine *engine.Engine
}

func NewExchange() *Exchange {
	return &Exchange{
		engine: engine.NewEngine(),
	}
}

func NewExchangeWithWAL(path string) (*Exchange, error) {
	eng, err := engine.OpenEngine(path)
	if err != nil {
		return nil, err
	}
	return &Exchange{engine: eng}, nil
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

	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	ClientID       string `json:"clientId,omitempty"`
	ClientOrderID  string `json:"clientOrderId,omitempty"`
	RequestID      string `json:"requestId,omitempty"`
}

type MatchedOrder struct {
	Id    int64   `json:"id"`
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

func errorStatus(err error) int {
	if errors.Is(err, engine.ErrEngineClosed) {
		return http.StatusServiceUnavailable
	}
	if errors.Is(err, engine.ErrEngineFailed) || errors.Is(err, engine.ErrInternalState) {
		return http.StatusInternalServerError
	}
	return http.StatusBadRequest
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func requestIdempotencyMeta(c echo.Context, fallbackKey, fallbackClientID, fallbackRequestID string) (key, clientID, requestID string) {
	key = c.Request().Header.Get("Idempotency-Key")
	if key == "" {
		key = fallbackKey
	}
	clientID = c.Request().Header.Get("X-Client-ID")
	if clientID == "" {
		clientID = fallbackClientID
	}
	requestID = c.Request().Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = fallbackRequestID
	}
	return key, clientID, requestID
}

func (ex *Exchange) handlePlaceOrder(c echo.Context) error {
	var placeOrderReq PlaceOrderReq
	dec := json.NewDecoder(c.Request().Body)
	dec.UseNumber()
	if err := dec.Decode(&placeOrderReq); err != nil {
		return c.JSON(http.StatusExpectationFailed, nil)
	}

	switch placeOrderReq.Type {
	case LimitOrder, MarketOrder:
	default:
		return c.JSON(http.StatusExpectationFailed, map[string]any{
			"msg": "invalid order type",
		})
	}

	spec, err := engine.MarketSpecFor(placeOrderReq.Market)
	if err != nil {
		return c.JSON(errorStatus(err), map[string]any{
			"msg": err.Error(),
		})
	}
	sizeUnits, err := domain.ParseQtyUnitsNumber(placeOrderReq.Size, spec)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"msg": err.Error(),
		})
	}
	var priceTicks domain.PriceTicks
	if placeOrderReq.Type == LimitOrder {
		priceTicks, err = domain.ParsePriceTicksNumber(placeOrderReq.Price, spec)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]any{
				"msg": err.Error(),
			})
		}
	}

	idempotencyKey, clientID, requestID := requestIdempotencyMeta(
		c, placeOrderReq.IdempotencyKey, placeOrderReq.ClientID, placeOrderReq.RequestID)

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
		},
		IdempotencyKey: idempotencyKey,
		ClientID:       clientID,
		RequestID:      requestID,
	})
	if err != nil {
		if isContextError(err) {
			return err
		}
		return c.JSON(errorStatus(err), map[string]any{
			"msg": err.Error(),
		})
	}

	if placeOrderReq.Type == LimitOrder {
		return c.JSON(200, map[string]any{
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

	return c.JSON(200, map[string]any{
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
		if isContextError(err) {
			return err
		}
		return c.JSON(errorStatus(err), map[string]any{
			"msg": err.Error(),
		})
	}

	snapshot := reply.Book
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
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"msg": "order not found",
		})
	}

	idempotencyKey, clientID, requestID := requestIdempotencyMeta(c, "", "", "")
	_, err = ex.engine.Submit(c.Request().Context(), engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:  MarketETH,
			OrderID: id,
		},
		IdempotencyKey: idempotencyKey,
		ClientID:       clientID,
		RequestID:      requestID,
	})
	if err != nil {
		if isContextError(err) {
			return err
		}
		return c.JSON(errorStatus(err), map[string]any{
			"msg": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"msg": "order cancelled",
	})
}
