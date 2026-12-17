package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requestWithServer(t *testing.T, e http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHTTPPrecisionUsesRawDecimalParsing(t *testing.T) {
	e, _ := newTestServer(t)

	// 1.25 and 9000.5 are exactly representable at the configured 2-decimal scale.
	rec := requestWithServer(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":1.25,"price":9000.5,"market":"ETH"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid decimal limit status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 9000.5 || book.Bids[0].Size != 1.25 || book.TotalBidVolume != 1.25 {
		t.Fatalf("unexpected book: %+v", book)
	}

	// 0.10000000000000001 would collapse to 0.1 in float64, but raw JSON text
	// must be rejected because it exceeds QtyScale=100 precision.
	cases := []string{
		`{"type":"LIMIT","bid":true,"size":0.10000000000000001,"price":9000,"market":"ETH"}`,
		`{"type":"LIMIT","bid":true,"size":1.001,"price":9000,"market":"ETH"}`,
		`{"type":"LIMIT","bid":true,"size":0,"price":9000,"market":"ETH"}`,
		`{"type":"LIMIT","bid":true,"size":1,"price":-9000,"market":"ETH"}`,
		`{"type":"MARKET","bid":true,"size":1.001,"market":"ETH"}`,
	}
	for i, body := range cases {
		rec = requestWithServer(t, e, http.MethodPost, "/order", body, nil)
		if rec.Code < 400 {
			t.Fatalf("invalid request %d accepted: status=%d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after rejects: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 9000.5 || book.Bids[0].Size != 1.25 {
		t.Fatalf("rejected requests changed book: %+v", book)
	}
}

func TestHTTPIdempotencyReplayAndConflict(t *testing.T) {
	e, _ := newTestServer(t)
	headers := map[string]string{
		"Idempotency-Key": "http-limit-key",
		"X-Client-ID":     "http-client",
	}

	body := `{"type":"LIMIT","bid":true,"size":10,"price":10000,"market":"ETH"}`
	rec := requestWithServer(t, e, http.MethodPost, "/order", body, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("first idempotent limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Size != 10 || book.TotalBidVolume != 10 {
		t.Fatalf("unexpected book after first limit: %+v", book)
	}
	firstID := book.Bids[0].Id

	rec = requestWithServer(t, e, http.MethodPost, "/order", body, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("replay idempotent limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after replay: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Id != firstID || book.Bids[0].Size != 10 || book.TotalBidVolume != 10 {
		t.Fatalf("replay duplicated limit order: %+v", book)
	}

	// Same key, different semantic request must be rejected without state change.
	conflictBody := `{"type":"LIMIT","bid":true,"size":10,"price":10001,"market":"ETH"}`
	rec = requestWithServer(t, e, http.MethodPost, "/order", conflictBody, headers)
	if rec.Code < 400 {
		t.Fatalf("idempotency conflict accepted: status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after conflict: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 10000 || book.Bids[0].Id != firstID {
		t.Fatalf("idempotency conflict changed book: %+v", book)
	}

	// Market response replay: same matches, no second trade/volume reduction.
	rec = requestWithServer(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":false,"size":5,"price":11000,"market":"ETH"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("place ask limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	marketHeaders := map[string]string{
		"Idempotency-Key": "http-market-key",
		"X-Client-ID":     "http-client",
	}
	marketBody := `{"type":"MARKET","bid":true,"size":2,"market":"ETH"}`
	rec = requestWithServer(t, e, http.MethodPost, "/order", marketBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("first idempotent market status=%d body=%s", rec.Code, rec.Body.String())
	}
	var firstMarket struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &firstMarket); err != nil {
		t.Fatalf("decode first market: %v", err)
	}
	if len(firstMarket.Matches) != 1 || firstMarket.Matches[0].Price != 11000 || firstMarket.Matches[0].Size != 2 {
		t.Fatalf("unexpected first market response: %+v", firstMarket)
	}
	rec = requestWithServer(t, e, http.MethodPost, "/order", marketBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("market replay status=%d body=%s", rec.Code, rec.Body.String())
	}
	var secondMarket struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &secondMarket); err != nil {
		t.Fatalf("decode replay market: %v", err)
	}
	if len(secondMarket.Matches) != 1 || secondMarket.Matches[0] != firstMarket.Matches[0] {
		t.Fatalf("market replay matches differ: first=%+v second=%+v", firstMarket, secondMarket)
	}
	rec = requestWithServer(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after market replay: %v", err)
	}
	if len(book.Asks) != 1 || book.Asks[0].Size != 3 || book.TotalAskVolume != 3 {
		t.Fatalf("market replay executed twice: %+v", book)
	}
}
