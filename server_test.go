package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/wal"
	"github.com/labstack/echo"
)

func newEchoWithExchange(ex *Exchange) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = httpErrorHandler
	registerRoutes(e, ex)
	return e
}

func callHTTP(t *testing.T, e *echo.Echo, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func mustCountWALRecords(t *testing.T, path string) int {
	t.Helper()
	w, err := wal.Open(path)
	if err != nil {
		t.Fatalf("open WAL for count: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
	}()
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	return len(batches)
}

func TestHTTPPersistenceAndIdempotencyAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	e := newEchoWithExchange(ex)

	limitHeaders := map[string]string{
		"Idempotency-Key": "http-limit-key",
		"X-Client-ID":     "http-client",
	}
	limitBody := `{"type":"LIMIT","bid":true,"size":10,"price":10000,"market":"ETH"}`
	if rec := callHTTP(t, e, http.MethodPost, "/order", limitBody, limitHeaders); rec.Code != http.StatusOK {
		t.Fatalf("place limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := callHTTP(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":false,"size":5,"price":11000,"market":"ETH"}`, nil); rec.Code != http.StatusOK {
		t.Fatalf("place ask status=%d body=%s", rec.Code, rec.Body.String())
	}
	marketHeaders := map[string]string{
		"Idempotency-Key": "http-market-key",
		"X-Client-ID":     "http-client",
	}
	marketBody := `{"type":"MARKET","bid":true,"size":2,"market":"ETH"}`
	rec := callHTTP(t, e, http.MethodPost, "/order", marketBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("market status=%d body=%s", rec.Code, rec.Body.String())
	}
	var firstMarket struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &firstMarket); err != nil {
		t.Fatalf("decode market: %v", err)
	}
	if len(firstMarket.Matches) != 1 || firstMarket.Matches[0].Id != 2 ||
		firstMarket.Matches[0].Price != 11000 || firstMarket.Matches[0].Size != 2 {
		t.Fatalf("unexpected market matches: %+v", firstMarket.Matches)
	}
	cancelHeaders := map[string]string{
		"Idempotency-Key": "http-cancel-key",
		"X-Client-ID":     "http-client",
	}
	if rec := callHTTP(t, e, http.MethodDelete, "/order/2", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if got := mustCountWALRecords(t, path); got != 4 {
		t.Fatalf("WAL records after first run = %d want 4", got)
	}

	ex, err = NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("restart NewExchangeWithWAL: %v", err)
	}
	e = newEchoWithExchange(ex)
	rec = callHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("book after restart status=%d body=%s", rec.Code, rec.Body.String())
	}
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Id != 1 || book.Bids[0].Price != 10000 ||
		book.Bids[0].Size != 10 || len(book.Asks) != 0 ||
		book.TotalBidVolume != 10 || book.TotalAskVolume != 0 {
		t.Fatalf("unexpected restored book: %+v", book)
	}

	if rec := callHTTP(t, e, http.MethodPost, "/order", limitBody, limitHeaders); rec.Code != http.StatusOK {
		t.Fatalf("replay limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = callHTTP(t, e, http.MethodPost, "/order", marketBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("replay market status=%d body=%s", rec.Code, rec.Body.String())
	}
	var replayMarket struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &replayMarket); err != nil {
		t.Fatalf("decode replay market: %v", err)
	}
	if len(replayMarket.Matches) != 1 || replayMarket.Matches[0] != firstMarket.Matches[0] {
		t.Fatalf("replayed matches differ: first=%+v replay=%+v", firstMarket.Matches, replayMarket.Matches)
	}
	if rec := callHTTP(t, e, http.MethodDelete, "/order/2", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("replay cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := callHTTP(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":10,"price":10001,"market":"ETH"}`, limitHeaders); rec.Code != http.StatusBadRequest {
		t.Fatalf("idempotency conflict status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = callHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var afterBook OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &afterBook); err != nil {
		t.Fatalf("decode book after replay: %v", err)
	}
	if len(afterBook.Bids) != 1 || afterBook.Bids[0].Id != 1 ||
		afterBook.Bids[0].Size != 10 || len(afterBook.Asks) != 0 {
		t.Fatalf("replay changed book: %+v", afterBook)
	}
	if got := mustCountWALRecordsAfterClose(t, ex, path); got != 4 {
		t.Fatalf("replay/conflict appended WAL records: got %d want 4", got)
	}
}

func mustCountWALRecordsAfterClose(t *testing.T, ex *Exchange, path string) int {
	t.Helper()
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	return mustCountWALRecords(t, path)
}

func TestHTTPPersistenceFailureReturns500AndFailStops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	e := newEchoWithExchange(ex)
	defer func() {
		if err := ex.CloseWithError(); err != nil {
			t.Fatalf("CloseWithError: %v", err)
		}
	}()

	firstBody := `{"type":"LIMIT","bid":true,"size":92233720368547758.07,"price":10000,"market":"ETH"}`
	if rec := callHTTP(t, e, http.MethodPost, "/order", firstBody, nil); rec.Code != http.StatusOK {
		t.Fatalf("first huge limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	secondBody := `{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH"}`
	if rec := callHTTP(t, e, http.MethodPost, "/order", secondBody, nil); rec.Code != http.StatusInternalServerError {
		t.Fatalf("overflow status=%d want 500 body=%s", rec.Code, rec.Body.String())
	}
	if rec := callHTTP(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":1,"price":9999,"market":"ETH"}`, nil); rec.Code != http.StatusInternalServerError {
		t.Fatalf("write after fail-stop status=%d want 500 body=%s", rec.Code, rec.Body.String())
	}
	if rec := callHTTP(t, e, http.MethodDelete, "/order/1", "", nil); rec.Code != http.StatusInternalServerError {
		t.Fatalf("cancel after fail-stop status=%d want 500 body=%s", rec.Code, rec.Body.String())
	}
	rec := callHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("safe query after fail-stop status=%d body=%s", rec.Code, rec.Body.String())
	}
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Id != 1 {
		t.Fatalf("unexpected book after fail-stop: %+v", book)
	}
	if got := mustCountWALRecordsAfterClose(t, ex, path); got != 2 {
		t.Fatalf("WAL records after WAL-success/Apply-failure = %d want 2", got)
	}
}

func TestServerStartupFailureDoesNotServeAndReleasesWALLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	e := newEchoWithExchange(ex)
	if rec := callHTTP(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH"}`, nil); rec.Code != http.StatusOK {
		t.Fatalf("place status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	corrupted := append([]byte(nil), raw...)
	corrupted[len(corrupted)-1] ^= 0xff
	if err := os.WriteFile(path, corrupted, 0o600); err != nil {
		t.Fatalf("write corrupted WAL: %v", err)
	}

	if _, err := NewExchangeWithWAL(path); !errors.Is(err, wal.ErrCRCMismatch) {
		t.Fatalf("startup error = %v, want %v", err, wal.ErrCRCMismatch)
	}
	if err := runServer("127.0.0.1:0", path); !errors.Is(err, wal.ErrCRCMismatch) {
		t.Fatalf("runServer error = %v, want startup corruption error", err)
	}
	// Startup failure must have closed/released the WAL lock.
	w, err := wal.Open(path)
	if w != nil {
		_ = w.Close()
	}
	if !errors.Is(err, wal.ErrCRCMismatch) {
		t.Fatalf("WAL lock not released after startup failure: %v", err)
	}
}

func TestServeListenerShutdownStopsHTTPThenClosesWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- serveListener(ln, ex, stop)
	}()

	url := "http://" + ln.Addr().String() + "/order"
	var resp *http.Response
	deadline := time.Now().Add(5 * time.Second)
	for {
		req, reqErr := http.NewRequest(http.MethodPost, url,
			bytes.NewBufferString(`{"type":"LIMIT","bid":true,"size":5,"price":10000,"market":"ETH"}`))
		if reqErr != nil {
			t.Fatalf("new request: %v", reqErr)
		}
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Timeout: time.Second}
		resp, err = client.Do(req)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not start: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HTTP place status=%d body=%s", resp.StatusCode, body)
	}
	if !bytes.Contains(body, []byte("limit order placed")) {
		t.Fatalf("unexpected response body: %s", body)
	}

	// Book query over HTTP while running.
	bookResp, err := http.Get("http://" + ln.Addr().String() + "/book/ETH")
	if err != nil {
		t.Fatalf("book request: %v", err)
	}
	bookBody, _ := io.ReadAll(bookResp.Body)
	_ = bookResp.Body.Close()
	if bookResp.StatusCode != http.StatusOK ||
		!bytes.Contains(bookBody, []byte(`"totalBidVolume":5`)) {
		t.Fatalf("book status=%d body=%s", bookResp.StatusCode, bookBody)
	}

	close(stop)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serveListener returned error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for graceful shutdown")
	}

	// HTTP listener must no longer accept requests.
	client := &http.Client{Timeout: 200 * time.Millisecond}
	if _, err := client.Get("http://" + ln.Addr().String() + "/book/ETH"); err == nil {
		t.Fatal("HTTP server still accepted requests after shutdown")
	}
	// WAL must be closed (lock released) and data durable/recoverable.
	if got := mustCountWALRecords(t, path); got != 1 {
		t.Fatalf("WAL records after shutdown = %d want 1", got)
	}
	ex2, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("restart after shutdown: %v", err)
	}
	e2 := newEchoWithExchange(ex2)
	rec := callHTTP(t, e2, http.MethodGet, "/book/ETH", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recovered book status=%d body=%s", rec.Code, rec.Body.String())
	}
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode recovered book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Size != 5 || book.TotalBidVolume != 5 {
		t.Fatalf("unexpected recovered book: %+v", book)
	}
	if err := ex2.CloseWithError(); err != nil {
		t.Fatalf("close restarted exchange: %v", err)
	}
}

func TestServeListenerWaitsForInFlightRequestBeforeClosingWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- serveListener(ln, ex, stop)
	}()
	baseURL := "http://" + ln.Addr().String()

	// Wait until the HTTP server is accepting requests.
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get(baseURL + "/book/ETH")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not start: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Send a request body in two parts so the handler is blocked in JSON
	// decoding while shutdown is initiated. The leading whitespace forces the
	// HTTP transport to flush a chunk before the JSON object is complete.
	pr, pw := io.Pipe()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/order", pr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	respCh := make(chan *http.Response, 1)
	errCh := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			errCh <- err
			return
		}
		respCh <- resp
	}()
	partial := strings.Repeat(" ", 8192) + `{"type":"LIMIT","bid":true,"size":5,`
	if _, err := pw.Write([]byte(partial)); err != nil {
		t.Fatalf("write partial request body: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	// Begin graceful shutdown while the request is still being processed.
	close(stop)
	select {
	case err := <-done:
		t.Fatalf("serveListener returned before active request completed: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	// Engine and WAL must still be open/locked while the active handler waits.
	if w, err := wal.Open(path); err == nil {
		_ = w.Close()
		t.Fatal("WAL was closed while an accepted HTTP request was still active")
	} else if !errors.Is(err, wal.ErrLocked) {
		t.Fatalf("WAL lock state during shutdown = %v, want %v", err, wal.ErrLocked)
	}

	if _, err := pw.Write([]byte(`"price":10000,"market":"ETH"}`)); err != nil {
		t.Fatalf("write remaining request body: %v", err)
	}
	if err := pw.Close(); err != nil {
		t.Fatalf("close request body: %v", err)
	}

	var resp *http.Response
	select {
	case resp = <-respCh:
	case err := <-errCh:
		t.Fatalf("in-flight request failed during shutdown: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for in-flight request response")
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("limit order placed")) {
		t.Fatalf("in-flight request response status=%d body=%s", resp.StatusCode, body)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serveListener shutdown error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for shutdown after active request completed")
	}
	if got := mustCountWALRecords(t, path); got != 1 {
		t.Fatalf("WAL records after in-flight shutdown = %d want 1", got)
	}
}

func TestErrorStatusMapsInternalAndFailStopTo500(t *testing.T) {
	if got := errorStatus(fmt.Errorf("wrapped: %w", engine.ErrEngineFailed)); got != http.StatusInternalServerError {
		t.Fatalf("fail-stop status = %d want 500", got)
	}
	if got := errorStatus(fmt.Errorf("wrapped: %w", engine.ErrInternalState)); got != http.StatusInternalServerError {
		t.Fatalf("internal status = %d want 500", got)
	}
	if got := errorStatus(engine.ErrIdempotencyConflict); got != http.StatusBadRequest {
		t.Fatalf("business status = %d want 400", got)
	}
}

func TestDefaultWALPathUsesEnvOrDataDir(t *testing.T) {
	t.Setenv("WAL_PATH", "/tmp/custom-wal.log")
	if got := defaultWALPath(); got != "/tmp/custom-wal.log" {
		t.Fatalf("WAL_PATH ignored: %q", got)
	}
	t.Setenv("WAL_PATH", "")
	if got := defaultWALPath(); got != filepath.Join("data", "wal", "wal.log") {
		t.Fatalf("default WAL path = %q", got)
	}
}
