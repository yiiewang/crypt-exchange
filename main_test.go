package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/engine"
	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

const rootBootstrapWALRecords = 11

func newTestServer(t *testing.T) (http.Handler, *Exchange) {
	t.Helper()
	ex := NewExchange()
	t.Cleanup(ex.Close)
	bootstrapTradingExchange(t, ex)
	return newHTTPHandlerWithExchange(ex), ex
}

func newHTTPHandlerWithExchange(ex *Exchange) http.Handler {
	mux := http.NewServeMux()
	registerRoutes(mux, ex)
	return mux
}

func doHTTP(t *testing.T, e http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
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

func authHeaders(key string) map[string]string {
	return map[string]string{
		"Idempotency-Key": key,
		"X-Client-ID":     "http-client",
		"X-Request-ID":    "req-" + key,
	}
}

func limitBody(accountID uint64, clientOrderID string, bid bool, size, price string) string {
	return fmt.Sprintf(`{"type":"LIMIT","bid":%t,"size":%s,"price":%s,"market":"ETH","accountId":%d,"clientOrderId":%q}`,
		bid, size, price, accountID, clientOrderID)
}

func marketBody(accountID uint64, clientOrderID string, bid bool, size string) string {
	return fmt.Sprintf(`{"type":"MARKET","bid":%t,"size":%s,"market":"ETH","accountId":%d,"clientOrderId":%q}`,
		bid, size, accountID, clientOrderID)
}

func bootstrapTradingExchange(t *testing.T, ex *Exchange) {
	t.Helper()
	cmds := []engine.Command{
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 1, AccountType: wal.AccountSystem}},
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}},
		{Type: engine.CmdCreateAccount, CreateAccount: &engine.CreateAccountArgs{AccountID: 3, AccountType: wal.AccountUser}},
		{Type: engine.CmdCreateAsset, CreateAsset: &engine.CreateAssetArgs{AssetID: "ETH", Scale: 2}},
		{Type: engine.CmdCreateAsset, CreateAsset: &engine.CreateAssetArgs{AssetID: "USDT", Scale: 2}},
		{Type: engine.CmdPrepareFundsMode, PrepareFundsMode: &engine.PrepareFundsModeArgs{Reason: "prepare", Actor: wal.ActorSystem}},
		{Type: engine.CmdActivateFundsTrading, ActivateFundsTrading: &engine.ActivateFundsTradingArgs{Reason: "activate", Actor: wal.ActorSystem}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 2, AssetID: "ETH", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 3, AssetID: "USDT", Amount: 1_000_000_000_000}},
		{Type: engine.CmdSimulatedCredit, SimulatedCredit: &engine.SimulatedCreditArgs{AccountID: 3, AssetID: "ETH", Amount: 1_000_000_000_000}},
	}
	for i, cmd := range cmds {
		cmd.ClientID = "setup-client"
		cmd.IdempotencyKey = fmt.Sprintf("setup-key-%d", i+1)
		cmd.RequestID = fmt.Sprintf("setup-req-%d", i+1)
		reply, err := ex.engine.Submit(context.Background(), cmd)
		if err != nil {
			t.Fatalf("bootstrap command %d (%d): %v", i+1, cmd.Type, err)
		}
		if reply.Err != nil || reply.ManagementResult == nil {
			t.Fatalf("bootstrap command %d (%d) unexpected reply: %+v", i+1, cmd.Type, reply)
		}
	}
}

func strictWALRecordsForRoot(t *testing.T, path string, cfg engine.EngineConfig) []wal.Record {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	validator := func(snapshotPath string, _ uint64) error {
		_, err := ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)
		return err
	}
	w, err := wal.OpenStrict(abs, wal.WithSnapshotValidator(validator))
	if err != nil {
		t.Fatalf("OpenStrict(%s): %v", abs, err)
	}
	records, readErr := w.ReadAllRecords()
	closeErr := w.Close()
	if readErr != nil {
		t.Fatalf("ReadAllRecords: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("WAL close: %v", closeErr)
	}
	return records
}

func TestHTTPRouterNotFoundAndMethodNotAllowed(t *testing.T) {
	e, _ := newTestServer(t)

	if rec := doHTTP(t, e, http.MethodGet, "/unknown", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown route status = %d, want 404", rec.Code)
	}
	if rec := doHTTP(t, e, http.MethodPut, "/order", "", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /order status = %d, want 405", rec.Code)
	} else if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "POST") {
		t.Fatalf("PUT /order Allow = %q, want contains POST", allow)
	}
	if rec := doHTTP(t, e, http.MethodPost, "/book/ETH", "", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /book status = %d, want 405", rec.Code)
	}
	if rec := doHTTP(t, e, http.MethodGet, "/book/ETH/extra", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("nested book route status = %d, want 404", rec.Code)
	}
	if rec := doHTTP(t, e, http.MethodGet, "/book/ETH/", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("trailing slash book route status = %d, want 404", rec.Code)
	}
}

func TestHTTPOrderLifecycleAndBookFormat(t *testing.T) {
	e, _ := newTestServer(t)

	rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(3, "life-cid-1", true, "20", "9000"), authHeaders("life-limit"))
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

	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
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

	rec = doHTTP(t, e, http.MethodPost, "/order", marketBody(2, "life-cid-2", false, "10"), authHeaders("life-market"))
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

	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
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
	cancelHeaders := authHeaders("life-cancel")
	cancelHeaders["X-Account-ID"] = "3"
	rec = doHTTP(t, e, http.MethodDelete, cancelTarget, "", cancelHeaders)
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

	dupHeaders := authHeaders("life-cancel-2")
	dupHeaders["X-Account-ID"] = "3"
	rec = doHTTP(t, e, http.MethodDelete, cancelTarget, "", dupHeaders)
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

	rec := doHTTP(t, e, http.MethodGet, "/book/UNKNOWN", "", nil)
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

	rec = doHTTP(t, e, http.MethodPost, "/order",
		`{"type":"LIMIT","bid":true,"size":1,"price":100,"market":"UNKNOWN","accountId":2,"clientOrderId":"c1"}`,
		authHeaders("err-market"))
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

	rec = doHTTP(t, e, http.MethodPost, "/order",
		`{"type":"STOP","bid":true,"size":1,"price":100,"market":"ETH","accountId":2,"clientOrderId":"c1"}`,
		authHeaders("err-type"))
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

	rec = doHTTP(t, e, http.MethodPost, "/order", `{bad json`, authHeaders("err-json"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d, want 400", rec.Code)
	}

	rec = doHTTP(t, e, http.MethodDelete, "/order/not-a-number", "", nil)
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

func TestHTTPPrecisionUsesRawDecimalParsing(t *testing.T) {
	e, _ := newTestServer(t)

	rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "prec-cid", true, "1.25", "9000.5"), authHeaders("prec-valid"))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid decimal limit status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 9000.5 || book.Bids[0].Size != 1.25 || book.TotalBidVolume != 1.25 {
		t.Fatalf("unexpected book: %+v", book)
	}

	cases := []string{
		limitBody(2, "prec-bad-1", true, "0.10000000000000001", "9000"),
		limitBody(2, "prec-bad-2", true, "1.001", "9000"),
		limitBody(2, "prec-bad-3", true, "0", "9000"),
		limitBody(2, "prec-bad-4", true, "1", "-9000"),
		marketBody(2, "prec-bad-5", true, "1.001"),
	}
	for i, body := range cases {
		rec = doHTTP(t, e, http.MethodPost, "/order", body, authHeaders(fmt.Sprintf("prec-invalid-%d", i)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid request %d status=%d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after rejects: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 9000.5 || book.Bids[0].Size != 1.25 {
		t.Fatalf("rejected requests changed book: %+v", book)
	}
}

func TestHTTPIdempotencyReplayAndConflict(t *testing.T) {
	e, ex := newTestServer(t)
	headers := authHeaders("idem-limit")
	body := limitBody(2, "idem-cid-1", true, "10", "10000")

	rec := doHTTP(t, e, http.MethodPost, "/order", body, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("first idempotent limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Size != 10 || book.TotalBidVolume != 10 {
		t.Fatalf("unexpected book after first limit: %+v", book)
	}
	firstID := book.Bids[0].Id

	rec = doHTTP(t, e, http.MethodPost, "/order", body, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("replay idempotent limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(ex.engine.StateSnapshot().Orders) != 1 {
		t.Fatalf("replay duplicated order: %d orders", len(ex.engine.StateSnapshot().Orders))
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after replay: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Id != firstID || book.Bids[0].Size != 10 || book.TotalBidVolume != 10 {
		t.Fatalf("replay duplicated limit order: %+v", book)
	}

	conflictBody := limitBody(2, "idem-cid-1", true, "10", "10001")
	rec = doHTTP(t, e, http.MethodPost, "/order", conflictBody, headers)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("idempotency conflict status=%d body=%s", rec.Code, rec.Body.String())
	}
	var conflictResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &conflictResp); err != nil {
		t.Fatalf("decode conflict response: %v", err)
	}
	if conflictResp["msg"] != "idempotency conflict" {
		t.Fatalf("conflict response = %v", conflictResp)
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after conflict: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 10000 || book.Bids[0].Id != firstID {
		t.Fatalf("idempotency conflict changed book: %+v", book)
	}

	rec = doHTTP(t, e, http.MethodPost, "/order", limitBody(3, "idem-cid-2", false, "5", "11000"), authHeaders("idem-ask"))
	if rec.Code != http.StatusOK {
		t.Fatalf("place ask limit status=%d body=%s", rec.Code, rec.Body.String())
	}
	marketHeaders := authHeaders("idem-market")
	marketReqBody := marketBody(2, "idem-cid-3", true, "2")
	rec = doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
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
	rec = doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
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
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book after market replay: %v", err)
	}
	if len(book.Asks) != 1 || book.Asks[0].Size != 3 || book.TotalAskVolume != 3 {
		t.Fatalf("market replay executed twice: %+v", book)
	}
}

func TestStage36HTTPRequiredMetadataRejected(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	baseBody := func(accountRaw, cid, extra string) string {
		return fmt.Sprintf(`{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH","accountId":%s,"clientOrderId":%q%s}`,
			accountRaw, cid, extra)
	}
	h := func(mod func(map[string]string)) map[string]string {
		headers := authHeaders("meta-case")
		if mod != nil {
			mod(headers)
		}
		return headers
	}
	postCases := []struct {
		name string
		body string
		hdr  map[string]string
	}{
		{"missing accountId", `{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH","clientOrderId":"c1"}`, h(nil)},
		{"zero accountId", baseBody("0", "c1", ""), h(nil)},
		{"negative accountId", baseBody("-1", "c1", ""), h(nil)},
		{"decimal accountId", baseBody("2.0", "c1", ""), h(nil)},
		{"exponent accountId", baseBody("2e0", "c1", ""), h(nil)},
		{"string accountId", baseBody(`"2"`, "c1", ""), h(nil)},
		{"null accountId", baseBody("null", "c1", ""), h(nil)},
		{"overflow accountId", baseBody("18446744073709551616", "c1", ""), h(nil)},
		{"missing clientOrderId", `{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH","accountId":2}`, h(nil)},
		{"empty clientOrderId", baseBody("2", "", ""), h(nil)},
		{"invalid clientOrderId", baseBody("2", "bad id", ""), h(nil)},
		{"missing all metadata", baseBody("2", "c1", ""), nil},
		{"missing client header", baseBody("2", "c1", ""), h(func(m map[string]string) { delete(m, "X-Client-ID") })},
		{"missing request header", baseBody("2", "c1", ""), h(func(m map[string]string) { delete(m, "X-Request-ID") })},
		{"too long idempotency key", baseBody("2", "c1", ""), h(func(m map[string]string) { m["Idempotency-Key"] = strings.Repeat("a", ledger.MaxKeyLength+1) })},
		{"conflicting idempotency body/header", baseBody("2", "c1", `,"idempotencyKey":"different"`), h(nil)},
		{"trailing json token", baseBody("2", "c1", "") + ` {}`, h(nil)},
	}
	for _, tc := range postCases {
		rec := doHTTP(t, e, http.MethodPost, "/order", tc.body, tc.hdr)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status=%d body=%s, want 400", tc.name, rec.Code, rec.Body.String())
		}
	}

	delCases := []struct {
		name string
		hdr  map[string]string
	}{
		{"missing X-Account-ID", authHeaders("meta-del-1")},
		{"zero X-Account-ID", func() map[string]string {
			m := authHeaders("meta-del-2")
			m["X-Account-ID"] = "0"
			return m
		}()},
		{"non-numeric X-Account-ID", func() map[string]string {
			m := authHeaders("meta-del-3")
			m["X-Account-ID"] = "abc"
			return m
		}()},
		{"missing cancel idempotency", func() map[string]string {
			m := authHeaders("meta-del-4")
			delete(m, "Idempotency-Key")
			m["X-Account-ID"] = "2"
			return m
		}()},
		{"missing cancel client", func() map[string]string {
			m := authHeaders("meta-del-5")
			delete(m, "X-Client-ID")
			m["X-Account-ID"] = "2"
			return m
		}()},
		{"missing cancel request", func() map[string]string {
			m := authHeaders("meta-del-6")
			delete(m, "X-Request-ID")
			m["X-Account-ID"] = "2"
			return m
		}()},
	}
	for _, tc := range delCases {
		rec := doHTTP(t, e, http.MethodDelete, "/order/1", "", tc.hdr)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status=%d body=%s, want 400", tc.name, rec.Code, rec.Body.String())
		}
	}

	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords {
		t.Fatalf("rejected HTTP requests wrote WAL: records=%d want %d", len(records), rootBootstrapWALRecords)
	}
}

func TestStage36HTTPPlaceAccountAndClientOrderID(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	body := `{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH","accountId":2,"clientOrderId":"body-cid-1","idempotencyKey":"body-key-1","clientId":"body-client","requestId":"body-req-1"}`
	rec := doHTTP(t, e, http.MethodPost, "/order", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("body metadata place status=%d body=%s", rec.Code, rec.Body.String())
	}
	state := ex.engine.StateSnapshot()
	if len(state.Orders) != 1 || state.Orders[1].AccountID != 2 || state.Orders[1].ClientOrderID != "body-cid-1" {
		t.Fatalf("unexpected stored order: %+v", state.Orders[1])
	}
	if _, ok := state.IdempotencyIndex[ledger.IdempotencyKey{ClientID: "body-client", Scope: wal.CommandPlaceLimit, Key: "body-key-1"}]; !ok {
		t.Fatal("missing persisted idempotency entry for body metadata")
	}
	// Replay same request: no duplicate order.
	rec = doHTTP(t, e, http.MethodPost, "/order", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("body metadata replay status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(ex.engine.StateSnapshot().Orders) != 1 {
		t.Fatal("replay created duplicate order")
	}
	// Same key with different accountId changes RequestHash -> conflict.
	conflict := strings.Replace(body, `"accountId":2`, `"accountId":3`, 1)
	rec = doHTTP(t, e, http.MethodPost, "/order", conflict, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("account conflict status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Different key and different clientOrderId accepted as new order.
	body2 := `{"type":"LIMIT","bid":true,"size":1,"price":10000,"market":"ETH","accountId":2,"clientOrderId":"body-cid-2","idempotencyKey":"body-key-2","clientId":"body-client","requestId":"body-req-2"}`
	rec = doHTTP(t, e, http.MethodPost, "/order", body2, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("second order status=%d body=%s", rec.Code, rec.Body.String())
	}
	state = ex.engine.StateSnapshot()
	if len(state.Orders) != 2 || state.Orders[2].ClientOrderID != "body-cid-2" {
		t.Fatalf("unexpected second order: %+v", state.Orders)
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+2 {
		t.Fatalf("WAL records=%d want %d", len(records), rootBootstrapWALRecords+2)
	}
}

func TestStage36HTTPUseNumberPrecisionUsesInstanceBinding(t *testing.T) {
	cfg := ExchangeConfig{
		Engine: engine.EngineConfig{
			Markets: []ledger.MarketBinding{{
				Market: "ETH", BaseAssetID: "ETH", QuoteAssetID: "USDT",
				PriceScale: 1000, QtyScale: 1000, TickSize: 1, LotSize: 1,
			}},
			MaxIdempotencyEntries: 1024,
		},
		DefaultMarket: MarketETH,
	}
	ex, err := NewExchangeWithConfig(cfg)
	if err != nil {
		t.Fatalf("NewExchangeWithConfig: %v", err)
	}
	t.Cleanup(ex.Close)
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	body := limitBody(2, "custom-cid", true, "10.000", "10.501")
	rec := doHTTP(t, e, http.MethodPost, "/order", body, authHeaders("custom-prec"))
	if rec.Code != http.StatusOK {
		t.Fatalf("custom binding place status=%d body=%s", rec.Code, rec.Body.String())
	}
	state := ex.engine.StateSnapshot()
	if len(state.Orders) != 1 || state.Orders[1].Price != 10501 || state.Orders[1].OriginalSize != 10000 {
		t.Fatalf("unexpected custom binding order: %+v", state.Orders[1])
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if len(book.Bids) != 1 || book.Bids[0].Price != 10.501 || book.Bids[0].Size != 10 {
		t.Fatalf("unexpected custom binding book: %+v", book)
	}

	// The default server uses PriceScale=100 and rejects the 3-decimal price.
	defaultE, _ := newTestServer(t)
	rec = doHTTP(t, defaultE, http.MethodPost, "/order", body, authHeaders("default-prec"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("default binding accepted 3-decimal price: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestStage36HTTPCancelAccountHeaderAndReplay(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "cancel-ask", false, "5", "11000"), authHeaders("cancel-place-1")); rec.Code != http.StatusOK {
		t.Fatalf("place ask status=%d body=%s", rec.Code, rec.Body.String())
	}
	cancelHeaders := authHeaders("cancel-replay")
	cancelHeaders["X-Account-ID"] = "2"
	if rec := doHTTP(t, e, http.MethodDelete, "/order/1", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	book := ex.engine.StateSnapshot()
	if len(book.Orderbooks["ETH"].Asks) != 0 {
		t.Fatalf("order not removed from book: %+v", book.Orderbooks["ETH"])
	}
	if rec := doHTTP(t, e, http.MethodDelete, "/order/1", "", cancelHeaders); rec.Code != http.StatusOK {
		t.Fatalf("cancel replay status=%d body=%s", rec.Code, rec.Body.String())
	}
	secondCancel := authHeaders("cancel-replay-2")
	secondCancel["X-Account-ID"] = "2"
	rec := doHTTP(t, e, http.MethodDelete, "/order/1", "", secondCancel)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("repeated cancel status=%d want 400 body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode repeat cancel: %v", err)
	}
	if resp["msg"] != "order not found" {
		t.Fatalf("repeated cancel msg=%v", resp)
	}

	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "cancel-ask-2", false, "5", "11000"), authHeaders("cancel-place-2")); rec.Code != http.StatusOK {
		t.Fatalf("second ask status=%d body=%s", rec.Code, rec.Body.String())
	}
	wrongAccount := authHeaders("cancel-wrong-account")
	wrongAccount["X-Account-ID"] = "3"
	rec = doHTTP(t, e, http.MethodDelete, "/order/2", "", wrongAccount)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong account cancel status=%d want 400 body=%s", rec.Code, rec.Body.String())
	}
	_ = resp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode wrong account: %v", err)
	}
	if resp["msg"] != "order not found" {
		t.Fatalf("wrong account cancel msg=%v", resp)
	}

	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+3 {
		t.Fatalf("WAL records=%d want %d", len(records), rootBootstrapWALRecords+3)
	}
}

func TestStage36HTTPIdempotentReplayAndResponseLoss(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "loss-ask", false, "5", "11000"), authHeaders("loss-ask")); rec.Code != http.StatusOK {
		t.Fatalf("ask status=%d body=%s", rec.Code, rec.Body.String())
	}
	marketHeaders := authHeaders("loss-market")
	marketReqBody := marketBody(3, "loss-buy", true, "2")
	rec := doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("market status=%d body=%s", rec.Code, rec.Body.String())
	}
	var first struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatalf("decode first market: %v", err)
	}
	if len(first.Matches) != 1 || first.Matches[0].Id != 1 || first.Matches[0].Price != 11000 || first.Matches[0].Size != 2 {
		t.Fatalf("unexpected matches: %+v", first.Matches)
	}
	// Simulate a lost response: client retries the identical request.
	rec = doHTTP(t, e, http.MethodPost, "/order", marketReqBody, marketHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("retry status=%d body=%s", rec.Code, rec.Body.String())
	}
	var second struct {
		Matches []MatchedOrder `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &second); err != nil {
		t.Fatalf("decode retry: %v", err)
	}
	if len(second.Matches) != 1 || second.Matches[0] != first.Matches[0] {
		t.Fatalf("retry matches differ: first=%+v second=%+v", first.Matches, second.Matches)
	}
	state := ex.engine.StateSnapshot()
	if len(state.Orders) != 2 || len(state.Trades) != 1 {
		t.Fatalf("retry executed twice: orders=%d trades=%d", len(state.Orders), len(state.Trades))
	}
	if rec := doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("book status=%d", rec.Code)
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+2 {
		t.Fatalf("WAL records=%d want %d", len(records), rootBootstrapWALRecords+2)
	}
}

func TestStage36HTTPConflictNoWAL(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "conflict-http", true, "1", "10000"), authHeaders("http-conflict-key")); rec.Code != http.StatusOK {
		t.Fatalf("place status=%d body=%s", rec.Code, rec.Body.String())
	}
	before := ex.engine.StateSnapshot()
	rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(2, "conflict-http", true, "1", "10001"), authHeaders("http-conflict-key"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("conflict status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode conflict: %v", err)
	}
	if resp["msg"] != "idempotency conflict" {
		t.Fatalf("conflict msg=%v", resp)
	}
	if len(ex.engine.StateSnapshot().Orders) != len(before.Orders) {
		t.Fatal("conflict changed orders")
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords+1 {
		t.Fatalf("WAL records=%d want %d", len(records), rootBootstrapWALRecords+1)
	}
}

func TestStage36HTTPBookSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	rec := doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty book status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"asks":[]`) || !strings.Contains(body, `"bids":[]`) ||
		!strings.Contains(body, `"totalBidVolume":0`) || !strings.Contains(body, `"totalAskVolume":0`) {
		t.Fatalf("unexpected empty book JSON: %s", body)
	}
	if rec := doHTTP(t, e, http.MethodPost, "/order", limitBody(3, "book-cid", true, "2.5", "123.45"), authHeaders("book-limit")); rec.Code != http.StatusOK {
		t.Fatalf("book order status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	var book OrderbookRep
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil {
		t.Fatalf("decode book: %v", err)
	}
	if book.TotalBidVolume != 2.5 || len(book.Bids) != 1 || book.Bids[0].Price != 123.45 || book.Bids[0].Size != 2.5 || !book.Bids[0].Bid {
		t.Fatalf("unexpected book: %+v", book)
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	rec = doHTTP(t, e, http.MethodGet, "/book/ETH", "", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("book after close status=%d body=%s, want 503", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode closed response: %v", err)
	}
	if resp["msg"] != "engine closed" {
		t.Fatalf("closed book msg=%v", resp)
	}
}

func TestStage36HTTPCancelOrderIDParseBoundaries(t *testing.T) {
	cfg := engine.DefaultEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	ex, err := NewExchangeWithWAL(path)
	if err != nil {
		t.Fatalf("NewExchangeWithWAL: %v", err)
	}
	bootstrapTradingExchange(t, ex)
	e := newHTTPHandlerWithExchange(ex)

	ids := []string{"0", "-1", "+1", "1.0", "1e2", "abc", "18446744073709551616", "18446744073709551615", "1"}
	for i, id := range ids {
		headers := authHeaders(fmt.Sprintf("parse-boundary-%d", i))
		headers["X-Account-ID"] = "2"
		rec := doHTTP(t, e, http.MethodDelete, "/order/"+id, "", headers)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("id %q status=%d body=%s, want 400", id, rec.Code, rec.Body.String())
		}
		var resp map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("id %q decode: %v", id, err)
		}
		if resp["msg"] != "order not found" {
			t.Fatalf("id %q msg=%v, want order not found", id, resp)
		}
	}
	if err := ex.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecordsForRoot(t, path, cfg); len(records) != rootBootstrapWALRecords {
		t.Fatalf("rejected cancel paths wrote WAL: %d", len(records))
	}
}
