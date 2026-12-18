package wal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	maxUint8  = uint64(1<<8 - 1)
	maxUint32 = uint64(1<<32 - 1)
	maxUint64 = uint64(1<<64 - 1)
	maxInt32  = int64(1<<31 - 1)
	minInt32  = -int64(1 << 31)
	maxInt64  = int64(1<<63 - 1)
	minInt64  = -maxInt64 - 1
)

var v2OnlineCommandTypes = map[string]bool{
	"PLACE_LIMIT":            true,
	"PLACE_MARKET":           true,
	"CANCEL":                 true,
	"CREATE_ACCOUNT":         true,
	"CHANGE_ACCOUNT_STATUS":  true,
	"CREATE_ASSET":           true,
	"CHANGE_ASSET_STATUS":    true,
	"SIMULATED_CREDIT":       true,
	"PREPARE_FUNDS_MODE":     true,
	"ACTIVATE_FUNDS_TRADING": true,
}

var v2CommandResultKinds = map[string]string{
	"PLACE_LIMIT":            "ORDER",
	"PLACE_MARKET":           "ORDER",
	"CANCEL":                 "ORDER",
	"CREATE_ACCOUNT":         "ACCOUNT_CREATED",
	"CHANGE_ACCOUNT_STATUS":  "ACCOUNT_STATUS_CHANGED",
	"CREATE_ASSET":           "ASSET_CREATED",
	"CHANGE_ASSET_STATUS":    "ASSET_STATUS_CHANGED",
	"SIMULATED_CREDIT":       "CREDIT_APPLIED",
	"PREPARE_FUNDS_MODE":     "FUNDS_MODE_PREPARED",
	"ACTIVATE_FUNDS_TRADING": "FUNDS_TRADING_ACTIVATED",
}

var v2ResultKinds = map[string]bool{
	"ORDER":                   true,
	"ACCOUNT_CREATED":         true,
	"ACCOUNT_STATUS_CHANGED":  true,
	"ASSET_CREATED":           true,
	"ASSET_STATUS_CHANGED":    true,
	"CREDIT_APPLIED":          true,
	"FUNDS_MODE_PREPARED":     true,
	"FUNDS_TRADING_ACTIVATED": true,
}

var v2EventScopes = map[string]string{
	"OrderAccepted":          "MARKET",
	"OrderRejected":          "MARKET",
	"OrderOpened":            "MARKET",
	"TradeExecuted":          "MARKET",
	"OrderPartiallyFilled":   "MARKET",
	"OrderFilled":            "MARKET",
	"OrderCanceled":          "MARKET",
	"AccountCreated":         "GLOBAL",
	"AccountStatusChanged":   "GLOBAL",
	"AssetCreated":           "GLOBAL",
	"AssetStatusChanged":     "GLOBAL",
	"FundsModePrepared":      "GLOBAL",
	"FundsTradingActivated":  "GLOBAL",
	"SimulatedCreditApplied": "GLOBAL",
	"JournalPosted":          "",
	"ReservationCreated":     "MARKET",
	"ReservationConsumed":    "MARKET",
	"ReservationReleased":    "MARKET",
	"TradeSettled":           "MARKET",
}

func isV2EventType(s string) bool {
	_, ok := v2EventScopes[s]
	return ok
}

// detectSchemaVersion inspects only the top-level schemaVersion field. It is
// deliberately permissive about unrelated fields so the V1 decoder keeps its
// historical json.Unmarshal semantics.
func detectSchemaVersion(payload []byte) (uint8, bool, error) {
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return 0, false, nil
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return 0, false, nil
	}
	var saw1, saw2, sawUnsupported bool
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return 0, false, nil
		}
		key, ok := kt.(string)
		if !ok {
			return 0, false, nil
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, false, nil
		}
		if key != "schemaVersion" {
			continue
		}
		text := strings.TrimSpace(string(raw))
		if text == "" || strings.HasPrefix(text, "\"") {
			return 0, true, fmt.Errorf("invalid schemaVersion token")
		}
		for i := 0; i < len(text); i++ {
			if text[i] < '0' || text[i] > '9' {
				return 0, true, fmt.Errorf("invalid schemaVersion token %q", text)
			}
		}
		v, err := strconv.ParseUint(text, 10, 8)
		if err != nil {
			return 0, true, fmt.Errorf("invalid schemaVersion token %q", text)
		}
		switch v {
		case 1:
			saw1 = true
		case 2:
			saw2 = true
		default:
			sawUnsupported = true
		}
	}
	if _, err := dec.Token(); err != nil {
		return 0, false, nil
	}
	if _, err := dec.Token(); err != io.EOF {
		return 0, true, fmt.Errorf("trailing data after payload")
	}
	if saw2 {
		return 2, true, nil
	}
	if sawUnsupported {
		return 0, true, ErrUnsupportedSchemaVersion
	}
	if saw1 {
		return 1, true, nil
	}
	return 0, false, nil
}

// decodeVersionedPayload dispatches a WAL payload by its outermost
// schemaVersion. It returns exactly one of V1 or V2 set.
func decodeVersionedPayload(payload []byte) (Record, error) {
	ver, found, err := detectSchemaVersion(payload)
	if err != nil {
		if err == ErrUnsupportedSchemaVersion {
			return Record{}, fmt.Errorf("%w: %v", ErrUnsupportedSchemaVersion, err)
		}
		return Record{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	if found && ver == 2 {
		b, err := decodePayloadV2(payload)
		if err != nil {
			return Record{}, err
		}
		return Record{SchemaVersion: 2, WALSequence: b.WALSequence, V2: &b}, nil
	}
	// Missing schemaVersion is treated as a legacy V1 payload so existing V1
	// validation errors keep their historical classification.
	b, err := decodePayload(payload)
	if err != nil {
		return Record{}, err
	}
	sv := b.SchemaVersion
	if sv == 0 {
		sv = 1
	}
	return Record{SchemaVersion: sv, WALSequence: b.WALSequence, V1: &b}, nil
}

// encodePayloadV2 strictly validates a V2EventBatch through the same decoder
// used on read, then returns its canonical JSON payload.
func encodePayloadV2(batch V2EventBatch) ([]byte, error) {
	if batch.SchemaVersion != 2 {
		return nil, fmt.Errorf("%w: schemaVersion %d", ErrBatchSchemaMismatch, batch.SchemaVersion)
	}
	raw, err := json.Marshal(batch)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal V2 batch: %v", ErrInvalidPayload, err)
	}
	if len(raw) > MaxPayloadLength {
		return nil, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, len(raw))
	}
	if _, err := decodePayloadV2(raw); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	return raw, nil
}

func decodePayloadV2(payload []byte) (V2EventBatch, error) {
	if len(payload) == 0 {
		return V2EventBatch{}, fmt.Errorf("%w: empty payload", ErrInvalidPayload)
	}
	value, err := parseStrictJSON(payload)
	if err != nil {
		return V2EventBatch{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	obj, err := asObject(value)
	if err != nil {
		return V2EventBatch{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	batch, err := decodeV2BatchObject(obj)
	if err != nil {
		if errorsIsUnsupported(err) {
			return V2EventBatch{}, err
		}
		return V2EventBatch{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	return batch, nil
}

func errorsIsUnsupported(err error) bool {
	return err != nil && strings.Contains(err.Error(), ErrUnsupportedSchemaVersion.Error())
}

func parseStrictJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseStrictJSONValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("trailing data after JSON value")
		}
		return nil, err
	}
	return v, nil
}

func parseStrictJSONValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); ok {
		switch d {
		case '{':
			obj := make(map[string]any)
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := kt.(string)
				if !ok {
					return nil, fmt.Errorf("object key is not a string")
				}
				if _, dup := obj[key]; dup {
					return nil, fmt.Errorf("duplicate JSON key %q", key)
				}
				val, err := parseStrictJSONValue(dec)
				if err != nil {
					return nil, err
				}
				obj[key] = val
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim('}') {
				return nil, fmt.Errorf("object not terminated")
			}
			return obj, nil
		case '[':
			arr := make([]any, 0)
			for dec.More() {
				val, err := parseStrictJSONValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim(']') {
				return nil, fmt.Errorf("array not terminated")
			}
			return arr, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %q", d)
		}
	}
	switch tok.(type) {
	case nil, bool, string, json.Number:
		return tok, nil
	default:
		return nil, fmt.Errorf("unsupported JSON token %T", tok)
	}
}

func asObject(v any) (map[string]any, error) {
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected object")
	}
	return obj, nil
}

func asArray(v any) ([]any, error) {
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("expected array")
	}
	return arr, nil
}

func asString(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("expected string")
	}
	return s, nil
}

func asBool(v any) (bool, error) {
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("expected bool")
	}
	return b, nil
}

func exactKeys(obj map[string]any, keys ...string) error {
	allowed := make(map[string]bool, len(keys))
	for _, k := range keys {
		allowed[k] = true
		if _, ok := obj[k]; !ok {
			return fmt.Errorf("missing field %q", k)
		}
	}
	for k := range obj {
		if !allowed[k] {
			return fmt.Errorf("unknown field %q", k)
		}
	}
	return nil
}

func requiredAllowed(obj map[string]any, required, allowed []string) error {
	ok := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		ok[k] = true
	}
	for k := range obj {
		if !ok[k] {
			return fmt.Errorf("unknown field %q", k)
		}
	}
	for _, k := range required {
		if _, exists := obj[k]; !exists {
			return fmt.Errorf("missing field %q", k)
		}
	}
	return nil
}

func strictUint64(v any, min, max uint64) (uint64, error) {
	num, ok := v.(json.Number)
	if !ok {
		return 0, fmt.Errorf("expected integer")
	}
	s := string(num)
	if s == "" {
		return 0, fmt.Errorf("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid integer token %q", s)
		}
	}
	u, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("integer out of range: %q", s)
	}
	if u < min || u > max {
		return 0, fmt.Errorf("integer %d out of range", u)
	}
	return u, nil
}

func strictInt64(v any, min, max int64) (int64, error) {
	num, ok := v.(json.Number)
	if !ok {
		return 0, fmt.Errorf("expected integer")
	}
	s := string(num)
	if s == "" {
		return 0, fmt.Errorf("empty integer")
	}
	start := 0
	if s[0] == '-' {
		start = 1
		if len(s) == 1 {
			return 0, fmt.Errorf("invalid integer token %q", s)
		}
	}
	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid integer token %q", s)
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("integer out of range: %q", s)
	}
	if n < min || n > max {
		return 0, fmt.Errorf("integer %d out of range", n)
	}
	return n, nil
}

func fieldUint(obj map[string]any, key string, min, max uint64) (uint64, error) {
	v, ok := obj[key]
	if !ok {
		return 0, fmt.Errorf("missing field %q", key)
	}
	u, err := strictUint64(v, min, max)
	if err != nil {
		return 0, fmt.Errorf("field %q: %v", key, err)
	}
	return u, nil
}

func fieldInt(obj map[string]any, key string, min, max int64) (int64, error) {
	v, ok := obj[key]
	if !ok {
		return 0, fmt.Errorf("missing field %q", key)
	}
	n, err := strictInt64(v, min, max)
	if err != nil {
		return 0, fmt.Errorf("field %q: %v", key, err)
	}
	return n, nil
}

func fieldString(obj map[string]any, key string) (string, error) {
	v, ok := obj[key]
	if !ok {
		return "", fmt.Errorf("missing field %q", key)
	}
	s, err := asString(v)
	if err != nil {
		return "", fmt.Errorf("field %q: %v", key, err)
	}
	return s, nil
}

func fieldNonEmptyString(obj map[string]any, key string) (string, error) {
	s, err := fieldString(obj, key)
	if err != nil {
		return "", err
	}
	if s == "" {
		return "", fmt.Errorf("field %q must be non-empty", key)
	}
	return s, nil
}

func fieldEnum(obj map[string]any, key string, allowed ...string) (string, error) {
	s, err := fieldString(obj, key)
	if err != nil {
		return "", err
	}
	for _, a := range allowed {
		if s == a {
			return s, nil
		}
	}
	return "", fmt.Errorf("field %q has unsupported value %q", key, s)
}

func fieldBool(obj map[string]any, key string) (bool, error) {
	v, ok := obj[key]
	if !ok {
		return false, fmt.Errorf("missing field %q", key)
	}
	b, err := asBool(v)
	if err != nil {
		return false, fmt.Errorf("field %q: %v", key, err)
	}
	return b, nil
}

func fieldFixed32(obj map[string]any, key string) ([32]byte, error) {
	var out [32]byte
	v, ok := obj[key]
	if !ok {
		return out, fmt.Errorf("missing field %q", key)
	}
	arr, err := asArray(v)
	if err != nil {
		return out, fmt.Errorf("field %q: %v", key, err)
	}
	if len(arr) != 32 {
		return out, fmt.Errorf("field %q must have 32 elements", key)
	}
	for i, elem := range arr {
		u, err := strictUint64(elem, 0, maxUint8)
		if err != nil {
			return out, fmt.Errorf("field %q[%d]: %v", key, i, err)
		}
		out[i] = byte(u)
	}
	return out, nil
}

func validAssetID(s string) bool {
	if len(s) < 1 || len(s) > 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.' {
			continue
		}
		return false
	}
	return true
}

func validUint64NoOverflowIncrement(expected uint64) (uint64, error) {
	if expected == maxUint64 {
		return 0, fmt.Errorf("sequence overflow")
	}
	return expected + 1, nil
}

func decodeV2BatchObject(obj map[string]any) (V2EventBatch, error) {
	required := []string{
		"schemaVersion", "walSequence", "commandSequence", "commandType",
		"requestId", "events", "createdAt", "accountVersionChanges",
	}
	allowed := []string{
		"schemaVersion", "walSequence", "commandSequence", "commandType",
		"requestId", "idempotencyKey", "events", "createdAt",
		"idempotencyResult", "accountVersionChanges",
	}
	if err := requiredAllowed(obj, required, allowed); err != nil {
		return V2EventBatch{}, err
	}
	schemaVersion, err := fieldUint(obj, "schemaVersion", 0, maxUint8)
	if err != nil {
		return V2EventBatch{}, err
	}
	if schemaVersion != 2 {
		return V2EventBatch{}, fmt.Errorf("%w: schemaVersion %d", ErrUnsupportedSchemaVersion, schemaVersion)
	}
	walSeq, err := fieldUint(obj, "walSequence", 1, maxUint64)
	if err != nil {
		return V2EventBatch{}, err
	}
	cmdSeq, err := fieldUint(obj, "commandSequence", 1, maxUint64)
	if err != nil {
		return V2EventBatch{}, err
	}
	cmdType, err := fieldString(obj, "commandType")
	if err != nil {
		return V2EventBatch{}, err
	}
	if !v2OnlineCommandTypes[cmdType] {
		return V2EventBatch{}, fmt.Errorf("unknown commandType %q", cmdType)
	}
	requestID, err := fieldString(obj, "requestId")
	if err != nil {
		return V2EventBatch{}, err
	}
	if requestID == "" {
		return V2EventBatch{}, fmt.Errorf("requestId must be non-empty for commandType %q", cmdType)
	}
	createdAt, err := fieldInt(obj, "createdAt", 0, maxInt64)
	if err != nil {
		return V2EventBatch{}, err
	}

	eventsRaw, err := asArray(obj["events"])
	if err != nil {
		return V2EventBatch{}, fmt.Errorf("field %q: %v", "events", err)
	}
	if len(eventsRaw) == 0 {
		return V2EventBatch{}, fmt.Errorf("events must be non-empty")
	}
	events := make([]V2Event, 0, len(eventsRaw))
	for i, ev := range eventsRaw {
		decoded, err := decodeV2Event(ev)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("events[%d]: %v", i, err)
		}
		events = append(events, decoded)
	}

	avcRaw, err := asArray(obj["accountVersionChanges"])
	if err != nil {
		return V2EventBatch{}, fmt.Errorf("field %q: %v", "accountVersionChanges", err)
	}
	avcs := make([]AccountVersionChange, 0, len(avcRaw))
	var lastAccountID uint64
	for i, raw := range avcRaw {
		item, err := asObject(raw)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %v", i, err)
		}
		if err := exactKeys(item, "accountId", "expectedSequence", "newSequence"); err != nil {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %v", i, err)
		}
		accountID, err := fieldUint(item, "accountId", 1, maxUint64)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %v", i, err)
		}
		expectedSeq, err := fieldUint(item, "expectedSequence", 1, maxUint64)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %v", i, err)
		}
		newSeq, err := fieldUint(item, "newSequence", 1, maxUint64)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %v", i, err)
		}
		next, err := validUint64NoOverflowIncrement(expectedSeq)
		if err != nil || newSeq != next {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: newSequence must equal expectedSequence+1", i)
		}
		if i > 0 && accountID <= lastAccountID {
			return V2EventBatch{}, fmt.Errorf("accountVersionChanges must be strictly ascending and unique")
		}
		lastAccountID = accountID
		avcs = append(avcs, AccountVersionChange{AccountID: accountID, ExpectedSequence: expectedSeq, NewSequence: newSeq})
	}

	keyRaw, hasKey := obj["idempotencyKey"]
	resRaw, hasRes := obj["idempotencyResult"]
	if hasKey != hasRes {
		return V2EventBatch{}, fmt.Errorf("idempotencyKey and idempotencyResult must be present together")
	}
	if !hasKey {
		return V2EventBatch{}, fmt.Errorf("command %q requires idempotency pair", cmdType)
	}
	var idemKey *string
	var idemResult *V2IdempotencyResult
	if hasKey {
		s, err := asString(keyRaw)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("field idempotencyKey: %v", err)
		}
		if s == "" {
			return V2EventBatch{}, fmt.Errorf("idempotencyKey must be non-empty")
		}
		idemKey = &s
		objRes, err := asObject(resRaw)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("field idempotencyResult: %v", err)
		}
		result, err := decodeV2IdempotencyResult(objRes, cmdType, walSeq, cmdSeq)
		if err != nil {
			return V2EventBatch{}, fmt.Errorf("idempotencyResult: %v", err)
		}
		if result.Key != *idemKey {
			return V2EventBatch{}, fmt.Errorf("idempotencyResult.key must equal idempotencyKey")
		}
		wantKind := v2CommandResultKinds[cmdType]
		if result.ResultKind != wantKind {
			return V2EventBatch{}, fmt.Errorf("idempotencyResult.resultKind %q does not match commandType %q", result.ResultKind, cmdType)
		}
		if result.Scope != cmdType {
			return V2EventBatch{}, fmt.Errorf("idempotencyResult.scope %q does not match commandType %q", result.Scope, cmdType)
		}
		idemResult = &result
	}

	return V2EventBatch{
		SchemaVersion:         2,
		WALSequence:           walSeq,
		CommandSequence:       cmdSeq,
		CommandType:           cmdType,
		RequestID:             requestID,
		IdempotencyKey:        idemKey,
		Events:                events,
		CreatedAt:             createdAt,
		IdempotencyResult:     idemResult,
		AccountVersionChanges: avcs,
	}, nil
}

func decodeV2Event(v any) (V2Event, error) {
	obj, err := asObject(v)
	if err != nil {
		return V2Event{}, err
	}
	if err := exactKeys(obj, "type", "data"); err != nil {
		return V2Event{}, err
	}
	typ, err := fieldString(obj, "type")
	if err != nil {
		return V2Event{}, err
	}
	if !isV2EventType(typ) {
		return V2Event{}, fmt.Errorf("unknown EventType %q", typ)
	}
	dataObj, err := asObject(obj["data"])
	if err != nil {
		return V2Event{}, fmt.Errorf("data: %v", err)
	}
	if err := exactKeys(dataObj,
		"eventSequence", "schemaVersion", "eventType", "payloadVersion",
		"scope", "market", "timestamp", "payload"); err != nil {
		return V2Event{}, fmt.Errorf("data: %v", err)
	}
	evSeq, err := fieldUint(dataObj, "eventSequence", 1, maxUint64)
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	sv, err := fieldUint(dataObj, "schemaVersion", 0, maxUint8)
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	if sv != 2 {
		return V2Event{}, fmt.Errorf("data.schemaVersion must be 2")
	}
	evType, err := fieldString(dataObj, "eventType")
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	if evType != typ {
		return V2Event{}, fmt.Errorf("event type %q does not match data.eventType %q", typ, evType)
	}
	pv, err := fieldUint(dataObj, "payloadVersion", 0, maxUint8)
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	if pv != 1 {
		return V2Event{}, fmt.Errorf("data.payloadVersion must be 1")
	}
	scope, err := fieldEnum(dataObj, "scope", "GLOBAL", "MARKET")
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	market, err := fieldString(dataObj, "market")
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	if scope == "GLOBAL" && market != "" {
		return V2Event{}, fmt.Errorf("GLOBAL event must have market=\"\"")
	}
	if scope == "MARKET" && market == "" {
		return V2Event{}, fmt.Errorf("MARKET event requires non-empty market")
	}
	if wantScope := v2EventScopes[evType]; wantScope != "" && scope != wantScope {
		return V2Event{}, fmt.Errorf("eventType %q requires scope %s", evType, wantScope)
	}
	ts, err := fieldInt(dataObj, "timestamp", 0, maxInt64)
	if err != nil {
		return V2Event{}, fmt.Errorf("data.%v", err)
	}
	payloadObj, err := asObject(dataObj["payload"])
	if err != nil {
		return V2Event{}, fmt.Errorf("data.payload: %v", err)
	}
	if err := validateV2EventPayload(evType, payloadObj, scope, market); err != nil {
		return V2Event{}, fmt.Errorf("data.payload: %v", err)
	}
	payloadRaw, err := json.Marshal(payloadObj)
	if err != nil {
		return V2Event{}, fmt.Errorf("marshal payload: %v", err)
	}
	return V2Event{
		Type: typ,
		Data: V2EventEnvelope{
			EventSequence:  evSeq,
			SchemaVersion:  uint8(sv),
			EventType:      evType,
			PayloadVersion: uint8(pv),
			Scope:          scope,
			Market:         market,
			Timestamp:      ts,
			Payload:        payloadRaw,
		},
	}, nil
}

func decodeV2IdempotencyResult(obj map[string]any, commandType string, walSeq, cmdSeq uint64) (V2IdempotencyResult, error) {
	common := []string{
		"clientId", "key", "scope", "requestHash", "executionStatus",
		"originalResponseSummary", "walSequence", "eventSequenceStart",
		"eventSequenceEnd", "commandSequence", "createdAt", "expiresAt",
		"retentionPolicy", "schemaVersion", "resultKind",
	}
	allowed := append(append([]string{}, common...), "orderId", "matchesSummary", "managementResult")
	if err := requiredAllowed(obj, common, allowed); err != nil {
		return V2IdempotencyResult{}, err
	}
	clientID, err := fieldString(obj, "clientId")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	key, err := fieldNonEmptyString(obj, "key")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	scope, err := fieldString(obj, "scope")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if !v2OnlineCommandTypes[scope] {
		return V2IdempotencyResult{}, fmt.Errorf("unknown idempotency scope %q", scope)
	}
	requestHash, err := fieldFixed32(obj, "requestHash")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	executionStatus, err := fieldEnum(obj, "executionStatus", "SUCCEEDED", "REJECTED")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	respObj, err := asObject(obj["originalResponseSummary"])
	if err != nil {
		return V2IdempotencyResult{}, fmt.Errorf("originalResponseSummary: %v", err)
	}
	if err := exactKeys(respObj, "httpStatus", "outcome", "message"); err != nil {
		return V2IdempotencyResult{}, fmt.Errorf("originalResponseSummary: %v", err)
	}
	httpStatus, err := fieldInt(respObj, "httpStatus", minInt32, maxInt32)
	if err != nil {
		return V2IdempotencyResult{}, fmt.Errorf("originalResponseSummary.%v", err)
	}
	outcome, err := fieldNonEmptyString(respObj, "outcome")
	if err != nil {
		return V2IdempotencyResult{}, fmt.Errorf("originalResponseSummary.%v", err)
	}
	message, err := fieldString(respObj, "message")
	if err != nil {
		return V2IdempotencyResult{}, fmt.Errorf("originalResponseSummary.%v", err)
	}
	resultWalSeq, err := fieldUint(obj, "walSequence", 1, maxUint64)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	startSeq, err := fieldUint(obj, "eventSequenceStart", 1, maxUint64)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	endSeq, err := fieldUint(obj, "eventSequenceEnd", 1, maxUint64)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if endSeq < startSeq {
		return V2IdempotencyResult{}, fmt.Errorf("eventSequenceEnd must be >= eventSequenceStart")
	}
	resultCmdSeq, err := fieldUint(obj, "commandSequence", 1, maxUint64)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	createdAt, err := fieldInt(obj, "createdAt", 0, maxInt64)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if _, ok := obj["expiresAt"]; !ok {
		return V2IdempotencyResult{}, fmt.Errorf("missing field %q", "expiresAt")
	}
	if obj["expiresAt"] != nil {
		return V2IdempotencyResult{}, fmt.Errorf("expiresAt must be null")
	}
	retention, err := fieldString(obj, "retentionPolicy")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if retention != "permanent" {
		return V2IdempotencyResult{}, fmt.Errorf("retentionPolicy must be permanent")
	}
	sv, err := fieldUint(obj, "schemaVersion", 0, maxUint8)
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if sv != 2 {
		return V2IdempotencyResult{}, fmt.Errorf("idempotency result schemaVersion must be 2")
	}
	resultKind, err := fieldString(obj, "resultKind")
	if err != nil {
		return V2IdempotencyResult{}, err
	}
	if !v2ResultKinds[resultKind] {
		return V2IdempotencyResult{}, fmt.Errorf("unknown resultKind %q", resultKind)
	}
	if resultWalSeq != walSeq {
		return V2IdempotencyResult{}, fmt.Errorf("idempotency result walSequence must equal batch walSequence")
	}
	if resultCmdSeq != cmdSeq {
		return V2IdempotencyResult{}, fmt.Errorf("idempotency result commandSequence must equal batch commandSequence")
	}
	out := V2IdempotencyResult{
		ClientID:        clientID,
		Key:             key,
		Scope:           scope,
		RequestHash:     requestHash,
		ExecutionStatus: executionStatus,
		OriginalResponseSummary: V2ResponseSummary{
			HTTPStatus: int32(httpStatus),
			Outcome:    outcome,
			Message:    message,
		},
		WALSequence:        resultWalSeq,
		EventSequenceStart: startSeq,
		EventSequenceEnd:   endSeq,
		CommandSequence:    resultCmdSeq,
		CreatedAt:          createdAt,
		ExpiresAt:          nil,
		RetentionPolicy:    retention,
		SchemaVersion:      uint8(sv),
		ResultKind:         resultKind,
	}
	if resultKind == "ORDER" {
		orderID, err := fieldUint(obj, "orderId", 1, maxUint64)
		if err != nil {
			return V2IdempotencyResult{}, err
		}
		if _, ok := obj["managementResult"]; ok {
			return V2IdempotencyResult{}, fmt.Errorf("ORDER result must not have managementResult")
		}
		msRaw, ok := obj["matchesSummary"]
		if !ok {
			return V2IdempotencyResult{}, fmt.Errorf("ORDER result requires matchesSummary")
		}
		matches, err := decodeV2MatchesSummary(msRaw)
		if err != nil {
			return V2IdempotencyResult{}, err
		}
		out.OrderID = &orderID
		out.MatchesSummary = &matches
	} else {
		if _, ok := obj["orderId"]; ok {
			return V2IdempotencyResult{}, fmt.Errorf("management result must omit orderId")
		}
		if _, ok := obj["matchesSummary"]; ok {
			return V2IdempotencyResult{}, fmt.Errorf("management result must omit matchesSummary")
		}
		mrRaw, ok := obj["managementResult"]
		if !ok {
			return V2IdempotencyResult{}, fmt.Errorf("management result requires managementResult")
		}
		mrObj, err := asObject(mrRaw)
		if err != nil {
			return V2IdempotencyResult{}, fmt.Errorf("managementResult: %v", err)
		}
		mr, err := decodeV2ManagementResult(resultKind, mrObj)
		if err != nil {
			return V2IdempotencyResult{}, fmt.Errorf("managementResult: %v", err)
		}
		out.ManagementResult = &mr
	}
	return out, nil
}

func decodeV2MatchesSummary(v any) ([]V2MatchSummary, error) {
	arr, err := asArray(v)
	if err != nil {
		return nil, err
	}
	out := make([]V2MatchSummary, 0, len(arr))
	for i, raw := range arr {
		obj, err := asObject(raw)
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %v", i, err)
		}
		if err := exactKeys(obj, "makerOrderId", "price", "size"); err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %v", i, err)
		}
		makerID, err := fieldUint(obj, "makerOrderId", 1, maxUint64)
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %v", i, err)
		}
		price, err := fieldInt(obj, "price", 1, maxInt64)
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %v", i, err)
		}
		size, err := fieldInt(obj, "size", 1, maxInt64)
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %v", i, err)
		}
		out = append(out, V2MatchSummary{MakerOrderID: makerID, Price: price, Size: size})
	}
	return out, nil
}

func decodeV2ManagementResult(kind string, obj map[string]any) (V2ManagementResult, error) {
	var out V2ManagementResult
	switch kind {
	case "ACCOUNT_CREATED":
		if err := exactKeys(obj, "accountId", "accountType"); err != nil {
			return out, err
		}
		accountID, err := fieldUint(obj, "accountId", 1, maxUint64)
		if err != nil {
			return out, err
		}
		accountType, err := fieldEnum(obj, "accountType", "USER", "SYSTEM")
		if err != nil {
			return out, err
		}
		out.AccountID = &accountID
		out.AccountType = &accountType
	case "ACCOUNT_STATUS_CHANGED":
		if err := exactKeys(obj, "accountId", "previousStatus", "newStatus"); err != nil {
			return out, err
		}
		accountID, err := fieldUint(obj, "accountId", 1, maxUint64)
		if err != nil {
			return out, err
		}
		prev, err := fieldEnum(obj, "previousStatus", "ACTIVE", "FROZEN")
		if err != nil {
			return out, err
		}
		next, err := fieldEnum(obj, "newStatus", "ACTIVE", "FROZEN")
		if err != nil {
			return out, err
		}
		if prev == next {
			return out, fmt.Errorf("newStatus must differ from previousStatus")
		}
		out.AccountID = &accountID
		out.PreviousStatus = &prev
		out.NewStatus = &next
	case "ASSET_CREATED":
		if err := exactKeys(obj, "assetId", "scale"); err != nil {
			return out, err
		}
		assetID, err := fieldString(obj, "assetId")
		if err != nil {
			return out, err
		}
		if !validAssetID(assetID) {
			return out, fmt.Errorf("invalid assetId")
		}
		scale, err := fieldUint(obj, "scale", 0, 18)
		if err != nil {
			return out, err
		}
		out.AssetID = &assetID
		scale8 := uint8(scale)
		out.Scale = &scale8
	case "ASSET_STATUS_CHANGED":
		if err := exactKeys(obj, "assetId", "previousStatus", "newStatus"); err != nil {
			return out, err
		}
		assetID, err := fieldString(obj, "assetId")
		if err != nil {
			return out, err
		}
		if !validAssetID(assetID) {
			return out, fmt.Errorf("invalid assetId")
		}
		prev, err := fieldEnum(obj, "previousStatus", "ACTIVE", "DISABLED")
		if err != nil {
			return out, err
		}
		next, err := fieldEnum(obj, "newStatus", "ACTIVE", "DISABLED")
		if err != nil {
			return out, err
		}
		if prev == next {
			return out, fmt.Errorf("newStatus must differ from previousStatus")
		}
		out.AssetID = &assetID
		out.PreviousStatus = &prev
		out.NewStatus = &next
	case "CREDIT_APPLIED":
		if err := exactKeys(obj, "creditId", "journalId", "accountId", "assetId", "amount"); err != nil {
			return out, err
		}
		creditID, err := fieldUint(obj, "creditId", 1, maxUint64)
		if err != nil {
			return out, err
		}
		journalID, err := fieldUint(obj, "journalId", 1, maxUint64)
		if err != nil {
			return out, err
		}
		accountID, err := fieldUint(obj, "accountId", 1, maxUint64)
		if err != nil {
			return out, err
		}
		assetID, err := fieldString(obj, "assetId")
		if err != nil {
			return out, err
		}
		if !validAssetID(assetID) {
			return out, fmt.Errorf("invalid assetId")
		}
		amount, err := fieldInt(obj, "amount", 1, maxInt64)
		if err != nil {
			return out, err
		}
		out.CreditID = &creditID
		out.JournalID = &journalID
		out.AccountID = &accountID
		out.AssetID = &assetID
		out.Amount = &amount
	case "FUNDS_MODE_PREPARED", "FUNDS_TRADING_ACTIVATED":
		if err := exactKeys(obj, "controlVersion", "configHash", "fundsModeEnabled", "fundsTradingEnabled"); err != nil {
			return out, err
		}
		controlVersion, err := fieldUint(obj, "controlVersion", 1, maxUint64)
		if err != nil {
			return out, err
		}
		configHash, err := fieldFixed32(obj, "configHash")
		if err != nil {
			return out, err
		}
		mode, err := fieldBool(obj, "fundsModeEnabled")
		if err != nil {
			return out, err
		}
		trading, err := fieldBool(obj, "fundsTradingEnabled")
		if err != nil {
			return out, err
		}
		if !mode {
			return out, fmt.Errorf("fundsModeEnabled must be true")
		}
		if kind == "FUNDS_MODE_PREPARED" && trading {
			return out, fmt.Errorf("fundsTradingEnabled must be false for FUNDS_MODE_PREPARED")
		}
		if kind == "FUNDS_TRADING_ACTIVATED" && !trading {
			return out, fmt.Errorf("fundsTradingEnabled must be true for FUNDS_TRADING_ACTIVATED")
		}
		out.ControlVersion = &controlVersion
		out.ConfigHash = &configHash
		out.FundsModeEnabled = &mode
		out.FundsTradingEnabled = &trading
	default:
		return out, fmt.Errorf("unsupported resultKind %q", kind)
	}
	return out, nil
}

func validateV2EventPayload(eventType string, obj map[string]any, scope, market string) error {
	switch eventType {
	case "OrderAccepted":
		if err := exactKeys(obj, "orderId", "clientOrderId", "requestId", "origin", "accountId", "reservationId", "side", "orderType", "price", "originalSize", "orderVersion"); err != nil {
			return err
		}
		return validateOrderPayload(obj, "OrderAccepted")
	case "OrderRejected":
		if err := exactKeys(obj, "orderId", "clientOrderId", "requestId", "origin", "accountId", "reservationId", "side", "orderType", "price", "originalSize", "reason", "orderVersion"); err != nil {
			return err
		}
		if err := validateOrderPayload(obj, "OrderRejected"); err != nil {
			return err
		}
		if _, err := fieldEnum(obj, "reason", "INSUFFICIENT_LIQUIDITY"); err != nil {
			return err
		}
		resID, err := fieldUint(obj, "reservationId", 0, maxUint64)
		if err != nil {
			return err
		}
		if resID != 0 {
			return fmt.Errorf("OrderRejected reservationId must be 0")
		}
		return nil
	case "OrderOpened":
		if err := exactKeys(obj, "orderId", "clientOrderId", "origin", "accountId", "reservationId", "side", "price", "remainingSize", "orderVersion", "placementSeq"); err != nil {
			return err
		}
		if err := validateOrderBase(obj, true); err != nil {
			return err
		}
		if price, err := fieldInt(obj, "price", 1, maxInt64); err != nil {
			return err
		} else if price <= 0 {
			return fmt.Errorf("price must be >0")
		}
		if _, err := fieldInt(obj, "remainingSize", 1, maxInt64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "orderVersion", 2, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "placementSeq", 1, maxUint64); err != nil {
			return err
		}
		return nil
	case "TradeExecuted":
		if err := exactKeys(obj, "tradeId", "origin", "takerOrderId", "makerOrderId", "price", "quantity", "takerSide", "makerSide", "expectedTakerVersion", "expectedMakerVersion", "commandSequence", "requestId", "takerClientOrderId", "makerClientOrderId"); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "tradeId", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldEnum(obj, "origin", "FUNDED"); err != nil {
			return err
		}
		takerID, err := fieldUint(obj, "takerOrderId", 1, maxUint64)
		if err != nil {
			return err
		}
		makerID, err := fieldUint(obj, "makerOrderId", 1, maxUint64)
		if err != nil {
			return err
		}
		if takerID == makerID {
			return fmt.Errorf("takerOrderId must differ from makerOrderId")
		}
		if _, err := fieldInt(obj, "price", 1, maxInt64); err != nil {
			return err
		}
		if _, err := fieldInt(obj, "quantity", 1, maxInt64); err != nil {
			return err
		}
		takerSide, err := fieldEnum(obj, "takerSide", "BID", "ASK")
		if err != nil {
			return err
		}
		makerSide, err := fieldEnum(obj, "makerSide", "BID", "ASK")
		if err != nil {
			return err
		}
		if takerSide == makerSide {
			return fmt.Errorf("takerSide and makerSide must differ")
		}
		if _, err := fieldUint(obj, "expectedTakerVersion", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "expectedMakerVersion", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "commandSequence", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldString(obj, "requestId"); err != nil {
			return err
		}
		if _, err := fieldString(obj, "takerClientOrderId"); err != nil {
			return err
		}
		if _, err := fieldString(obj, "makerClientOrderId"); err != nil {
			return err
		}
		return nil
	case "OrderPartiallyFilled", "OrderFilled":
		if err := exactKeys(obj, "orderId", "clientOrderId", "origin", "accountId", "reservationId", "tradeId", "fillSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "executedPrice"); err != nil {
			return err
		}
		if err := validateOrderBase(obj, false); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "orderVersion", 2, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "tradeId", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldInt(obj, "fillSize", 1, maxInt64); err != nil {
			return err
		}
		if _, err := fieldInt(obj, "cumulativeFilledSize", 1, maxInt64); err != nil {
			return err
		}
		remaining, err := fieldInt(obj, "remainingSize", 0, maxInt64)
		if err != nil {
			return err
		}
		if eventType == "OrderFilled" && remaining != 0 {
			return fmt.Errorf("OrderFilled remainingSize must be 0")
		}
		if eventType == "OrderPartiallyFilled" && remaining <= 0 {
			return fmt.Errorf("OrderPartiallyFilled remainingSize must be >0")
		}
		if _, err := fieldInt(obj, "executedPrice", 1, maxInt64); err != nil {
			return err
		}
		return nil
	case "OrderCanceled":
		if err := exactKeys(obj, "orderId", "clientOrderId", "requestId", "origin", "accountId", "reservationId", "canceledSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "reason"); err != nil {
			return err
		}
		if err := validateOrderBase(obj, false); err != nil {
			return err
		}
		if _, err := fieldString(obj, "requestId"); err != nil {
			return err
		}
		if _, err := fieldInt(obj, "canceledSize", 1, maxInt64); err != nil {
			return err
		}
		if _, err := fieldInt(obj, "cumulativeFilledSize", 0, maxInt64); err != nil {
			return err
		}
		remaining, err := fieldInt(obj, "remainingSize", 0, maxInt64)
		if err != nil {
			return err
		}
		if remaining != 0 {
			return fmt.Errorf("OrderCanceled remainingSize must be 0")
		}
		if _, err := fieldUint(obj, "orderVersion", 2, maxUint64); err != nil {
			return err
		}
		if _, err := fieldEnum(obj, "reason", "CANCELED"); err != nil {
			return err
		}
		return nil
	case "AccountCreated":
		if err := exactKeys(obj, "accountId", "accountType", "status", "createdAt"); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "accountId", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldEnum(obj, "accountType", "USER", "SYSTEM"); err != nil {
			return err
		}
		if status, err := fieldString(obj, "status"); err != nil || status != "ACTIVE" {
			if err != nil {
				return err
			}
			return fmt.Errorf("AccountCreated status must be ACTIVE")
		}
		if _, err := fieldInt(obj, "createdAt", 0, maxInt64); err != nil {
			return err
		}
		return nil
	case "AccountStatusChanged":
		if err := exactKeys(obj, "accountId", "expectedStatus", "newStatus", "reason", "actor"); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "accountId", 1, maxUint64); err != nil {
			return err
		}
		prev, err := fieldEnum(obj, "expectedStatus", "ACTIVE", "FROZEN")
		if err != nil {
			return err
		}
		next, err := fieldEnum(obj, "newStatus", "ACTIVE", "FROZEN")
		if err != nil {
			return err
		}
		if prev == next {
			return fmt.Errorf("newStatus must differ from expectedStatus")
		}
		if _, err := fieldNonEmptyString(obj, "reason"); err != nil {
			return err
		}
		if _, err := fieldEnum(obj, "actor", "CLIENT", "SYSTEM", "MIGRATION"); err != nil {
			return err
		}
		return nil
	case "AssetCreated":
		if err := exactKeys(obj, "assetId", "scale", "status", "createdAt"); err != nil {
			return err
		}
		if assetID, err := fieldString(obj, "assetId"); err != nil || !validAssetID(assetID) {
			if err != nil {
				return err
			}
			return fmt.Errorf("invalid assetId")
		}
		if _, err := fieldUint(obj, "scale", 0, 18); err != nil {
			return err
		}
		if status, err := fieldString(obj, "status"); err != nil || status != "ACTIVE" {
			if err != nil {
				return err
			}
			return fmt.Errorf("AssetCreated status must be ACTIVE")
		}
		if _, err := fieldInt(obj, "createdAt", 0, maxInt64); err != nil {
			return err
		}
		return nil
	case "AssetStatusChanged":
		if err := exactKeys(obj, "assetId", "expectedStatus", "newStatus", "reason"); err != nil {
			return err
		}
		if assetID, err := fieldString(obj, "assetId"); err != nil || !validAssetID(assetID) {
			if err != nil {
				return err
			}
			return fmt.Errorf("invalid assetId")
		}
		prev, err := fieldEnum(obj, "expectedStatus", "ACTIVE", "DISABLED")
		if err != nil {
			return err
		}
		next, err := fieldEnum(obj, "newStatus", "ACTIVE", "DISABLED")
		if err != nil {
			return err
		}
		if prev == next {
			return fmt.Errorf("newStatus must differ from expectedStatus")
		}
		if _, err := fieldNonEmptyString(obj, "reason"); err != nil {
			return err
		}
		return nil
	case "FundsModePrepared", "FundsTradingActivated":
		return validateFundsPayload(eventType, obj)
	case "SimulatedCreditApplied":
		if err := exactKeys(obj, "creditId", "accountId", "assetId", "amount", "journalId", "sourceType", "sourceId", "sourceOrdinal", "requestId"); err != nil {
			return err
		}
		creditID, err := fieldUint(obj, "creditId", 1, maxUint64)
		if err != nil {
			return err
		}
		if _, err := fieldUint(obj, "accountId", 1, maxUint64); err != nil {
			return err
		}
		if assetID, err := fieldString(obj, "assetId"); err != nil || !validAssetID(assetID) {
			if err != nil {
				return err
			}
			return fmt.Errorf("invalid assetId")
		}
		if _, err := fieldInt(obj, "amount", 1, maxInt64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "journalId", 1, maxUint64); err != nil {
			return err
		}
		if sourceType, err := fieldString(obj, "sourceType"); err != nil || sourceType != "SIMULATED_CREDIT" {
			if err != nil {
				return err
			}
			return fmt.Errorf("sourceType must be SIMULATED_CREDIT")
		}
		sourceID, err := fieldUint(obj, "sourceId", 1, maxUint64)
		if err != nil {
			return err
		}
		if sourceID != creditID {
			return fmt.Errorf("sourceId must equal creditId")
		}
		ordinal, err := fieldUint(obj, "sourceOrdinal", 1, maxUint32)
		if err != nil {
			return err
		}
		if ordinal != 1 {
			return fmt.Errorf("sourceOrdinal must be 1")
		}
		if _, err := fieldNonEmptyString(obj, "requestId"); err != nil {
			return err
		}
		if scope != "GLOBAL" || market != "" {
			return fmt.Errorf("SimulatedCreditApplied must be GLOBAL")
		}
		return nil
	case "JournalPosted":
		return validateJournalPosted(obj, scope, market)
	case "ReservationCreated":
		if err := exactKeys(obj, "reservationId", "accountId", "orderId", "assetId", "initialAmount", "remainingAmount", "consumedAmount", "releasedAmount", "status", "version", "fundingJournalId", "sourceOrdinal"); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "reservationId", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "accountId", 1, maxUint64); err != nil {
			return err
		}
		if _, err := fieldUint(obj, "orderId", 1, maxUint64); err != nil {
			return err
		}
		if assetID, err := fieldString(obj, "assetId"); err != nil || !validAssetID(assetID) {
			if err != nil {
				return err
			}
			return fmt.Errorf("invalid assetId")
		}
		initial, err := fieldInt(obj, "initialAmount", 1, maxInt64)
		if err != nil {
			return err
		}
		remaining, err := fieldInt(obj, "remainingAmount", 1, maxInt64)
		if err != nil {
			return err
		}
		if remaining != initial {
			return fmt.Errorf("remainingAmount must equal initialAmount")
		}
		if consumed, err := fieldInt(obj, "consumedAmount", 0, maxInt64); err != nil || consumed != 0 {
			if err != nil {
				return err
			}
			return fmt.Errorf("consumedAmount must be 0")
		}
		if released, err := fieldInt(obj, "releasedAmount", 0, maxInt64); err != nil || released != 0 {
			if err != nil {
				return err
			}
			return fmt.Errorf("releasedAmount must be 0")
		}
		if status, err := fieldString(obj, "status"); err != nil || status != "ACTIVE" {
			if err != nil {
				return err
			}
			return fmt.Errorf("ReservationCreated status must be ACTIVE")
		}
		if version, err := fieldUint(obj, "version", 1, maxUint64); err != nil || version != 1 {
			if err != nil {
				return err
			}
			return fmt.Errorf("ReservationCreated version must be 1")
		}
		if _, err := fieldUint(obj, "fundingJournalId", 1, maxUint64); err != nil {
			return err
		}
		if ordinal, err := fieldUint(obj, "sourceOrdinal", 1, maxUint32); err != nil || ordinal != 1 {
			if err != nil {
				return err
			}
			return fmt.Errorf("sourceOrdinal must be 1")
		}
		return nil
	case "ReservationConsumed", "ReservationReleased":
		return validateReservationMutation(eventType, obj)
	case "TradeSettled":
		if err := exactKeys(obj, "tradeId", "settlementGroupId", "buyerAccountId", "sellerAccountId", "buyerReservationId", "sellerReservationId", "baseAssetId", "quoteAssetId", "baseAmount", "quoteAmount", "buyerConsumedQuote", "buyerReleasedQuote", "sellerConsumedBase", "sellerBaseReleased", "quoteJournalId", "baseJournalId"); err != nil {
			return err
		}
		tradeID, err := fieldUint(obj, "tradeId", 1, maxUint64)
		if err != nil {
			return err
		}
		groupID, err := fieldUint(obj, "settlementGroupId", 1, maxUint64)
		if err != nil {
			return err
		}
		if groupID != tradeID {
			return fmt.Errorf("settlementGroupId must equal tradeId in first version")
		}
		for _, key := range []string{"buyerAccountId", "sellerAccountId", "buyerReservationId", "sellerReservationId", "quoteJournalId", "baseJournalId"} {
			if _, err := fieldUint(obj, key, 1, maxUint64); err != nil {
				return err
			}
		}
		for _, key := range []string{"baseAssetId", "quoteAssetId"} {
			if assetID, err := fieldString(obj, key); err != nil || !validAssetID(assetID) {
				if err != nil {
					return err
				}
				return fmt.Errorf("invalid %s", key)
			}
		}
		for _, key := range []string{"baseAmount", "quoteAmount", "buyerConsumedQuote", "sellerConsumedBase"} {
			if _, err := fieldInt(obj, key, 1, maxInt64); err != nil {
				return err
			}
		}
		if _, err := fieldInt(obj, "buyerReleasedQuote", 0, maxInt64); err != nil {
			return err
		}
		if sellerReleased, err := fieldInt(obj, "sellerBaseReleased", 0, maxInt64); err != nil || sellerReleased != 0 {
			if err != nil {
				return err
			}
			return fmt.Errorf("sellerBaseReleased must be 0")
		}
		return nil
	default:
		return fmt.Errorf("unsupported EventType %q", eventType)
	}
}

func validateOrderBase(obj map[string]any, withSide bool) error {
	if _, err := fieldUint(obj, "orderId", 1, maxUint64); err != nil {
		return err
	}
	if _, err := fieldString(obj, "clientOrderId"); err != nil {
		return err
	}
	origin, err := fieldEnum(obj, "origin", "FUNDED")
	if err != nil {
		return err
	}
	accountID, err := fieldUint(obj, "accountId", 0, maxUint64)
	if err != nil {
		return err
	}
	reservationID, err := fieldUint(obj, "reservationId", 0, maxUint64)
	if err != nil {
		return err
	}
	if origin != "FUNDED" {
		return fmt.Errorf("V2 order requires origin FUNDED")
	}
	if accountID == 0 {
		return fmt.Errorf("FUNDED order requires accountId >= 1")
	}
	if reservationID == 0 {
		return fmt.Errorf("FUNDED order requires reservationId >= 1")
	}
	if withSide {
		if _, err := fieldEnum(obj, "side", "BID", "ASK"); err != nil {
			return err
		}
	}
	if _, err := fieldUint(obj, "orderVersion", 1, maxUint64); err != nil {
		return err
	}
	return nil
}

func validateOrderPayload(obj map[string]any, eventType string) error {
	if _, err := fieldUint(obj, "orderId", 1, maxUint64); err != nil {
		return err
	}
	if _, err := fieldString(obj, "clientOrderId"); err != nil {
		return err
	}
	if _, err := fieldString(obj, "requestId"); err != nil {
		return err
	}
	origin, err := fieldEnum(obj, "origin", "FUNDED")
	if err != nil {
		return err
	}
	accountID, err := fieldUint(obj, "accountId", 0, maxUint64)
	if err != nil {
		return err
	}
	reservationID, err := fieldUint(obj, "reservationId", 0, maxUint64)
	if err != nil {
		return err
	}
	if origin != "FUNDED" {
		return fmt.Errorf("V2 order requires origin FUNDED")
	}
	if accountID == 0 {
		return fmt.Errorf("FUNDED order requires accountId >= 1")
	}
	if eventType == "OrderRejected" {
		if reservationID != 0 {
			return fmt.Errorf("OrderRejected reservationId must be 0")
		}
	} else if reservationID == 0 {
		return fmt.Errorf("FUNDED order requires reservationId >= 1")
	}
	if _, err := fieldEnum(obj, "side", "BID", "ASK"); err != nil {
		return err
	}
	orderType, err := fieldEnum(obj, "orderType", "LIMIT", "MARKET")
	if err != nil {
		return err
	}
	price, err := fieldInt(obj, "price", minInt64, maxInt64)
	if err != nil {
		return err
	}
	if orderType == "LIMIT" && price <= 0 {
		return fmt.Errorf("LIMIT order requires price > 0")
	}
	if orderType == "MARKET" && price != 0 {
		return fmt.Errorf("MARKET order requires price == 0")
	}
	if _, err := fieldInt(obj, "originalSize", 1, maxInt64); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "orderVersion", 1, maxUint64); err != nil {
		return err
	}
	return nil
}

func validateFundsPayload(eventType string, obj map[string]any) error {
	if err := exactKeys(obj, "controlVersion", "expectedPreviousFlags", "newFlags", "configHash", "reason", "actor"); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "controlVersion", 1, maxUint64); err != nil {
		return err
	}
	prev, err := asObject(obj["expectedPreviousFlags"])
	if err != nil {
		return fmt.Errorf("expectedPreviousFlags: %v", err)
	}
	if err := exactKeys(prev, "fundsModeEnabled", "fundsTradingEnabled"); err != nil {
		return fmt.Errorf("expectedPreviousFlags: %v", err)
	}
	prevMode, err := fieldBool(prev, "fundsModeEnabled")
	if err != nil {
		return err
	}
	prevTrading, err := fieldBool(prev, "fundsTradingEnabled")
	if err != nil {
		return err
	}
	newObj, err := asObject(obj["newFlags"])
	if err != nil {
		return fmt.Errorf("newFlags: %v", err)
	}
	if err := exactKeys(newObj, "fundsModeEnabled", "fundsTradingEnabled"); err != nil {
		return fmt.Errorf("newFlags: %v", err)
	}
	newMode, err := fieldBool(newObj, "fundsModeEnabled")
	if err != nil {
		return err
	}
	newTrading, err := fieldBool(newObj, "fundsTradingEnabled")
	if err != nil {
		return err
	}
	if eventType == "FundsModePrepared" {
		if prevMode || prevTrading || !newMode || newTrading {
			return fmt.Errorf("FundsModePrepared flags transition must be false,false -> true,false")
		}
	} else if eventType == "FundsTradingActivated" {
		if !prevMode || prevTrading || !newMode || !newTrading {
			return fmt.Errorf("FundsTradingActivated flags transition must be true,false -> true,true")
		}
	}
	if _, err := fieldFixed32(obj, "configHash"); err != nil {
		return err
	}
	if _, err := fieldNonEmptyString(obj, "reason"); err != nil {
		return err
	}
	if _, err := fieldEnum(obj, "actor", "CLIENT", "SYSTEM", "MIGRATION"); err != nil {
		return err
	}
	return nil
}

func validateJournalPosted(obj map[string]any, scope, market string) error {
	if err := exactKeys(obj, "journalId", "sourceType", "sourceId", "sourceOrdinal", "assetId", "reservationId", "postings"); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "journalId", 1, maxUint64); err != nil {
		return err
	}
	sourceType, err := fieldEnum(obj, "sourceType", "ORDER_FUNDING", "TRADE_SETTLEMENT", "ORDER_CANCELLATION", "SIMULATED_CREDIT")
	if err != nil {
		return err
	}
	if _, err := fieldUint(obj, "sourceId", 1, maxUint64); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "sourceOrdinal", 1, maxUint32); err != nil {
		return err
	}
	assetID, err := fieldString(obj, "assetId")
	if err != nil {
		return err
	}
	if !validAssetID(assetID) {
		return fmt.Errorf("invalid assetId")
	}
	reservationID, err := fieldUint(obj, "reservationId", 0, maxUint64)
	if err != nil {
		return err
	}
	if sourceType == "SIMULATED_CREDIT" {
		if scope != "GLOBAL" || market != "" || reservationID != 0 {
			return fmt.Errorf("SIMULATED_CREDIT JournalPosted must be GLOBAL with reservationId=0")
		}
	} else if scope != "MARKET" || market == "" || reservationID == 0 {
		return fmt.Errorf("non-SIMULATED_CREDIT JournalPosted must be MARKET with reservationId>=1")
	}
	postingsRaw, err := asArray(obj["postings"])
	if err != nil {
		return fmt.Errorf("postings: %v", err)
	}
	if len(postingsRaw) == 0 {
		return fmt.Errorf("postings must be non-empty")
	}
	for i, raw := range postingsRaw {
		p, err := asObject(raw)
		if err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
		if err := exactKeys(p, "accountId", "ledgerAccountCode", "assetId", "direction", "amount"); err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
		if _, err := fieldUint(p, "accountId", 1, maxUint64); err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
		if _, err := fieldEnum(p, "ledgerAccountCode", "USER_AVAILABLE", "USER_RESERVED", "EXCHANGE_CUSTODY", "EXTERNAL_CLEARING", "FEE_REVENUE"); err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
		pAssetID, err := fieldString(p, "assetId")
		if err != nil || !validAssetID(pAssetID) {
			if err != nil {
				return fmt.Errorf("postings[%d]: %v", i, err)
			}
			return fmt.Errorf("postings[%d]: invalid assetId", i)
		}
		if pAssetID != assetID {
			return fmt.Errorf("postings[%d].assetId must equal journal assetId", i)
		}
		if _, err := fieldEnum(p, "direction", "DEBIT", "CREDIT"); err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
		if _, err := fieldInt(p, "amount", 1, maxInt64); err != nil {
			return fmt.Errorf("postings[%d]: %v", i, err)
		}
	}
	return nil
}

func validateReservationMutation(eventType string, obj map[string]any) error {
	keys := []string{"reservationId", "sourceType", "sourceId", "sourceOrdinal", "amount", "remainingBefore", "remainingAfter", "journalId", "reason"}
	if err := exactKeys(obj, keys...); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "reservationId", 1, maxUint64); err != nil {
		return err
	}
	sourceType, err := fieldString(obj, "sourceType")
	if err != nil {
		return err
	}
	reason, err := fieldString(obj, "reason")
	if err != nil {
		return err
	}
	if eventType == "ReservationConsumed" {
		if sourceType != "TRADE_SETTLEMENT" || reason != "TRADE_SETTLEMENT" {
			return fmt.Errorf("ReservationConsumed requires sourceType=TRADE_SETTLEMENT and reason=TRADE_SETTLEMENT")
		}
	} else {
		if sourceType != "TRADE_SETTLEMENT" && sourceType != "ORDER_CANCELLATION" {
			return fmt.Errorf("ReservationReleased has invalid sourceType")
		}
		if sourceType == "ORDER_CANCELLATION" && reason != "ORDER_CANCELLATION" {
			return fmt.Errorf("ORDER_CANCELLATION requires reason ORDER_CANCELLATION")
		}
		if sourceType == "TRADE_SETTLEMENT" && reason != "PRICE_IMPROVEMENT" {
			return fmt.Errorf("TRADE_SETTLEMENT requires reason PRICE_IMPROVEMENT")
		}
	}
	if _, err := fieldUint(obj, "sourceId", 1, maxUint64); err != nil {
		return err
	}
	if _, err := fieldUint(obj, "sourceOrdinal", 1, maxUint32); err != nil {
		return err
	}
	amount, err := fieldInt(obj, "amount", 1, maxInt64)
	if err != nil {
		return err
	}
	before, err := fieldInt(obj, "remainingBefore", 1, maxInt64)
	if err != nil {
		return err
	}
	after, err := fieldInt(obj, "remainingAfter", 0, maxInt64)
	if err != nil {
		return err
	}
	if after > before || amount > before {
		return fmt.Errorf("remainingAfter and amount must not exceed remainingBefore")
	}
	if _, err := fieldUint(obj, "journalId", 1, maxUint64); err != nil {
		return err
	}
	return nil
}
