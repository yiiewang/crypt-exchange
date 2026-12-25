package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func TestHTTPPersistenceAndIdempotencyAcrossRestart(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	limitHeaders := authHeaders("http-limit-key")
	limitBodyStr := limitBody(3, "persist-bid", true, "10", "10000")
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBodyStr, limitHeaders); rec.Code != http.StatusOK {
		t.Fatalf("place limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "persist-ask", false, "5", "11000"), authHeaders("http-ask-key")); rec.Code != http.StatusOK {
		t.Fatalf("place ask status=%d body=%s", rec.Code, rec.Body.String())
	}
	marketHeaders := authHeaders("http-market-key")
	marketReqBody := marketBody(3, "persist-buy", true, "2")
	rec := doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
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
	cancelHeaders := authHeaders("http-cancel-key")
	cancelHeaders["X-Account-ID"] = "2"
	if rec := doHTTP(t, e, http.MethodDelete, "/order/2", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+4 {
		t.Fatalf("WAL records after first run = %d want %d", len(records), rootBootstrapWALRecords+4)
	}

	ex, err = NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("restart NewExchangeWithWAL: %v", err)
	}
	t.Cleanup(func() { _ = ex.CloseWithError() })
	e = newHTTPHandlerWithExchange(ex)
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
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

	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBodyStr, limitHeaders); rec.Code != http.StatusOK {
		t.Fatalf("replay limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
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
	if rec := doHTTP(t, e, http.MethodDelete, "/order/2", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("replay cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(3, "persist-bid", true, "10", "10001"), limitHeaders); rec.Code != http.StatusBadRequest {
		t.Fatalf("idempotency conflict status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var afterBook OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &afterBook); err != nil {
		t.Fatalf("decode book after replay: %v", err)
	}
	if len(afterBook.Bids) != 1 || afterBook.Bids[0].Id != 1 ||
		afterBook.Bids[0].Size != 10 || len(afterBook.Asks) != 0 {
		t.Fatalf("replay changed book: %+v", afterBook)
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+4 {
		t.Fatalf("replay/conflict appended WAL records: got %d want %d", len(records), rootBootstrapWALRecords+4)
	}
}

func TestHTTPBusinessRejectionDoesNotWriteWAL(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	// Unknown account rejection is command-level, not fail-stop.
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(99, "no-acct", true, "1", "10000"), authHeaders("biz-noacct")); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown account status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Insufficient balance rejection.
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "too-big", true, "1000000000.00", "9000"), authHeaders("biz-balance")); rec.Code != http.StatusBadRequest {
		t.Fatalf("insufficient balance status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Engine remains healthy and can commit a valid order.
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(3, "valid-after-reject", true, "1", "10000"), authHeaders("biz-valid")); rec.Code != http.StatusOK {
		t.Fatalf("valid order after reject status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+1 {
		t.Fatalf("business rejections wrote WAL: records=%d want %d", len(records), rootBootstrapWALRecords+1)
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
	if got := errorStatus(engine.ErrEngineClosed); got != http.StatusServiceUnavailable {
		t.Fatalf("closed status = %d want 503", got)
	}
	if got := errorStatus(fmt.Errorf("wrapped: %w", ledger.ErrResourceLimit)); got != http.StatusBadRequest {
		t.Fatalf("resource limit status = %d want 400", got)
	}
	if status, msg := errorResponse(engine.ErrEngineClosed); status != http.StatusServiceUnavailable || msg != "engine closed" {
		t.Fatalf("closed response = %d %q", status, msg)
	}
	if status, msg := errorResponse(engine.ErrEngineFailed); status != http.StatusInternalServerError || msg != "internal error" {
		t.Fatalf("fail-stop response = %d %q", status, msg)
	}
	if status, msg := errorResponse(engine.ErrInsufficientLiquidity); status != http.StatusBadRequest || msg != "insufficient liquidity" {
		t.Fatalf("insufficient liquidity response = %d %q", status, msg)
	}
}

func dirEntryNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestServerStartupFailureDoesNotServeAndReleasesWALLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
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
	dir := filepath.Dir(path)
	beforeEntries := dirEntryNames(t, dir)

	if _, err := NewExchangeWithWAL(path); !errors.Is(err, wal.ErrCRCMismatch) || !errors.Is(err, wal.ErrCorruptWAL) {
		t.Fatalf("startup error = %v, want ErrCRCMismatch/ErrCorruptWAL", err)
	}
	if err := runServer("127.0.0.1:0", path); !errors.Is(err, wal.ErrCRCMismatch) {
		t.Fatalf("runServer error = %v, want startup corruption error", err)
	}
	if afterEntries := dirEntryNames(t, dir); len(afterEntries) != len(beforeEntries) {
		t.Fatalf("directory entries changed after startup failure: %v -> %v", beforeEntries, afterEntries)
	}
	// Startup failure must have closed/released the WAL lock without creating .lock.
	if _, err := wal.OpenStrict(path); !errors.Is(err, wal.ErrCRCMismatch) || errors.Is(err, wal.ErrLocked) {
		t.Fatalf("WAL lock not released after startup failure: %v", err)
	}
	if afterEntries := dirEntryNames(t, dir); len(afterEntries) != len(beforeEntries) {
		t.Fatalf("OpenStrict probe changed directory entries: %v -> %v", beforeEntries, afterEntries)
	}
}

func TestServeListenerShutdownStopsHTTPThenClosesWAL(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- serveListener(ln, ex, stop) }()
	baseURL := "http://" + ln.Addr().String()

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

	req, err := http.NewRequest(http.MethodPost, baseURL+"/order", bytes.NewBufferString(limitBody(3, "srv-cid", true, "5", "10000")))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range authHeaders("srv-limit") {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{Timeout: time.Second}).Do(req)
	if err != nil {
		t.Fatalf("place request: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("limit order placed")) {
		t.Fatalf("HTTP place status=%d body=%s", resp.StatusCode, body)
	}
	bookResp, err := http.Get(baseURL + "/book/ETH")
	if err != nil {
		t.Fatalf("book request: %v", err)
	}
	bookBody, _ := io.ReadAll(bookResp.Body)
	_ = bookResp.Body.Close()
	if bookResp.StatusCode != http.StatusOK || !bytes.Contains(bookBody, []byte(`"totalBidVolume":5`)) {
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
	client := &http.Client{Timeout: 200 * time.Millisecond}
	if _, err := client.Get(baseURL + "/book/ETH"); err == nil {
		t.Fatal("HTTP server still accepted requests after shutdown")
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+1 {
		t.Fatalf("WAL records after shutdown = %d want %d", len(records), rootBootstrapWALRecords+1)
	}
	ex2, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("restart after shutdown: %v", err)
	}
	t.Cleanup(func() { _ = ex2.CloseWithError() })
	e2 := newHTTPHandlerWithExchange(ex2)
	rec := doHTTP(t, e2, http.MethodGet, "/book/ETH", "", nil)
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

func TestStage36ServerShutdownOrder(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- serveListener(ln, ex, stop) }()
	baseURL := "http://" + ln.Addr().String()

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

	pr, pw := io.Pipe()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/order", pr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range authHeaders("inflight-key") {
		req.Header.Set(k, v)
	}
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

	close(stop)
	select {
	case err := <-done:
		t.Fatalf("serveListener returned before active request completed: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	// Engine and WAL must still be open/locked while the active handler waits.
	if _, err := wal.OpenStrict(path); !errors.Is(err, wal.ErrLocked) {
		t.Fatalf("WAL lock state during shutdown = %v, want ErrLocked", err)
	}
	if _, err := pw.Write([]byte(`"price":10000,"market":"ETH","accountId":3,"clientOrderId":"inflight-cid"}`)); err != nil {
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
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+1 {
		t.Fatalf("WAL records after in-flight shutdown = %d want %d", len(records), rootBootstrapWALRecords+1)
	}
}

func TestStage36ServerStartupNoSideEffects(t *testing.T) {
	t.Run("invalid config creates nothing", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "nested", "data", "wal.log")
		cfg := ExchangeConfig{Engine: engine.EngineConfig{}, DefaultMarket: MarketETH}
		if err := runServerWithConfig("127.0.0.1:0", path, cfg); err == nil {
			t.Fatal("runServerWithConfig accepted empty markets")
		}
		if _, err := os.Stat(filepath.Join(root, "nested")); !os.IsNotExist(err) {
			t.Fatalf("invalid config created directory: %v", err)
		}
	})
	t.Run("invalid default market creates nothing", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "nested", "wal.log")
		cfg := DefaultExchangeConfig()
		cfg.DefaultMarket = Market("UNKNOWN")
		if err := runServerWithConfig("127.0.0.1:0", path, cfg); err == nil {
			t.Fatal("runServerWithConfig accepted unknown default market")
		}
		if _, err := os.Stat(filepath.Join(root, "nested")); !os.IsNotExist(err) {
			t.Fatalf("invalid default market created directory: %v", err)
		}
	})
	t.Run("legacy data directory unchanged", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		snapPath := engine.SnapshotPathForWAL(path)
		if err := os.WriteFile(snapPath, []byte("CXSNlegacy"), 0o600); err != nil {
			t.Fatalf("write legacy snapshot: %v", err)
		}
		beforeEntries := dirEntryNames(t, dir)
		beforeBytes, err := os.ReadFile(snapPath)
		if err != nil {
			t.Fatalf("read legacy snapshot: %v", err)
		}
		err = runServerWithConfig("127.0.0.1:0", path, DefaultExchangeConfig())
		if err == nil || !errors.Is(err, wal.ErrLegacySnapshotFormat) {
			t.Fatalf("runServer error = %v, want ErrLegacySnapshotFormat", err)
		}
		if afterEntries := dirEntryNames(t, dir); len(afterEntries) != len(beforeEntries) {
			t.Fatalf("directory entries changed: %v -> %v", beforeEntries, afterEntries)
		}
		afterBytes, err := os.ReadFile(snapPath)
		if err != nil {
			t.Fatalf("read snapshot after failure: %v", err)
		}
		if string(afterBytes) != string(beforeBytes) {
			t.Fatal("legacy snapshot bytes changed")
		}
	})
}

func TestStage36ServerStartupListenFailureKeepsCreatedWAL(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("busy listen: %v", err)
	}
	defer busy.Close()
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "wal.log")
	err = runServerWithConfig(busy.Addr().String(), path, DefaultExchangeConfig())
	if err == nil {
		t.Fatal("runServerWithConfig unexpectedly succeeded on busy address")
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("created WAL missing after listen failure: %v", statErr)
	}
	if entries := dirEntryNames(t, filepath.Dir(path)); len(entries) != 1 || entries[0] != "wal.log" {
		t.Fatalf("unexpected data directory entries: %v", entries)
	}
	// WAL lock must be released and the created WAL readable via OpenStrict.
	if records := strictWALRecordsForRoot(t, path, engine.DefaultEngineConfig()); len(records) != 0 {
		t.Fatalf("created WAL records = %d, want 0", len(records))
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
