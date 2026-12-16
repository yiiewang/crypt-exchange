package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo"
)

func newTestServer(t *testing.T) (*echo.Echo, *Exchange) {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = httpErrorHandler
	ex := NewExchange()
	t.Cleanup(ex.Close)

	e.GET("/book/:market", ex.handleGetBook)
	e.POST("/order", ex.handlePlaceOrder)
	e.DELETE("/order/:id", ex.cancelOrder)
	return e, ex
}

func doRequest(t *testing.T, e *echo.Echo, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHTTPOrderLifecycleAndBookFormat(t *testing.T) {
	e, _ := newTestServer(t)

	rec := doRequest(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":20,"price":9000,"market":"ETH"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("place limit status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var placeResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &placeResp); err != nil {
		t.Fatalf("decode place response: %v", err)
	}
	if placeResp["msg"] != "limit order placed" {
		t.Fatalf("place response = %v", placeResp)
	}

	rec = doRequest(t, e, http.MethodGet, "/book/ETH", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get book status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book response: %v", err)
	}
	if book.TotalBidVolume != 20 || book.TotalAskVolume != 0 {
		t.Fatalf("unexpected volumes: %+v", book)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 9000 || book.Bids[0].Size != 20 || !book.Bids[0].Bid {
		t.Fatalf("unexpected bids: %+v", book.Bids)
	}
	orderID := book.Bids[0].Id

	rec = doRequest(t, e, http.MethodPost, "/order",
		`{"type":"MARKET","bid":false,"size":10,"market":"ETH"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("place market status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var marketResp struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &marketResp); err != nil {
		t.Fatalf("decode market response: %v", err)
	}
	if len(marketResp.Matches) != 1 {
		t.Fatalf("matches len = %d, want 1", len(marketResp.Matches))
	}
	match := marketResp.Matches[0]
	if match.Id != orderID || match.Price != 9000 || match.Size != 10 {
		t.Fatalf("unexpected match: %+v", match)
	}

	rec = doRequest(t, e, http.MethodGet, "/book/ETH", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get book status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book response: %v", err)
	}
	if book.TotalBidVolume != 10 || len(book.Bids) != 1 || book.Bids[0].Size != 10 {
		t.Fatalf("unexpected book after partial fill: %+v", book)
	}

	cancelTarget := fmt.Sprintf("/order/%d", orderID)
	rec = doRequest(t, e, http.MethodDelete, cancelTarget, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var cancelResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &cancelResp); err != nil {
		t.Fatalf("decode cancel response: %v", err)
	}
	if cancelResp["msg"] != "order cancelled" {
		t.Fatalf("cancel response = %v", cancelResp)
	}

	rec = doRequest(t, e, http.MethodDelete, cancelTarget, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate cancel status = %d, want 400", rec.Code)
	}
	var errResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if errResp["msg"] != "order not found" {
		t.Fatalf("duplicate cancel response = %v", errResp)
	}
}

func TestHTTPErrorsPreserveFormat(t *testing.T) {
	e, _ := newTestServer(t)

	rec := doRequest(t, e, http.MethodGet, "/book/UNKNOWN", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown market get status = %d, want 400", rec.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["msg"] != "market not found" {
		t.Fatalf("unknown market response = %v", resp)
	}

	rec = doRequest(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":1,"price":100,"market":"UNKNOWN"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown market order status = %d, want 400", rec.Code)
	}
	resp = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["msg"] != "market not found" {
		t.Fatalf("unknown market order response = %v", resp)
	}

	rec = doRequest(t, e, http.MethodPost, "/order",
		`{"type":"STOP","bid":true,"size":1,"price":100,"market":"ETH"}`)
	if rec.Code != http.StatusExpectationFailed {
		t.Fatalf("invalid type status = %d, want 417", rec.Code)
	}
	resp = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["msg"] != "invalid order type" {
		t.Fatalf("invalid type response = %v", resp)
	}

	rec = doRequest(t, e, http.MethodDelete, "/order/not-a-number", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id cancel status = %d, want 400", rec.Code)
	}
	resp = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["msg"] != "order not found" {
		t.Fatalf("invalid id cancel response = %v", resp)
	}
}
