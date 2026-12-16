package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/labstack/echo"
)

func main() {
	fmt.Println("Hello Crypto Exchange!")
	e := echo.New()
	e.HTTPErrorHandler = httpErrorHandler

	ex := NewExchange()
	e.GET("/book/:market", ex.handleGetBook)
	e.POST("/order", ex.handlePlaceOrder)
	e.DELETE("/order/:id", ex.cancelOrder)

	e.Start(":3000")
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

func (ex *Exchange) Close() {
	ex.engine.Close()
}

type PlaceOrderReq struct {
	Type   OrderType `json:"type"` // limit or market
	Bid    bool      `json:"bid"`
	Size   float64   `json:"size"`
	Price  float64   `json:"price"`
	Market Market    `json:"market"`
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
	return http.StatusBadRequest
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (ex *Exchange) handlePlaceOrder(c echo.Context) error {
	var placeOrderReq PlaceOrderReq

	if err := json.NewDecoder(c.Request().Body).Decode(&placeOrderReq); err != nil {
		return c.JSON(http.StatusExpectationFailed, nil)
	}

	switch placeOrderReq.Type {
	case LimitOrder, MarketOrder:
	default:
		return c.JSON(http.StatusExpectationFailed, map[string]any{
			"msg": "invalid order type",
		})
	}

	reply, err := ex.engine.Submit(c.Request().Context(), engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:   placeOrderReq.Type,
			Bid:    placeOrderReq.Bid,
			Size:   placeOrderReq.Size,
			Price:  placeOrderReq.Price,
			Market: placeOrderReq.Market,
		},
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

	_, err = ex.engine.Submit(c.Request().Context(), engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:  MarketETH,
			OrderID: id,
		},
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
