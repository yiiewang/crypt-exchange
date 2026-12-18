package wal

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/cloakscn/crypto-exchange/domain"
)

// On-disk frame format v1:
//
//	offset  size  field
//	0       4     magic ("CXWL")
//	4       1     format version (1)
//	5       1     record type (1 = EventBatch)
//	6       2     flags (reserved, must be 0)
//	8       8     wal sequence (uint64 big-endian)
//	16      8     timestamp (int64 big-endian, Unix milliseconds)
//	24      4     payload length (uint32 big-endian)
//	28      4     crc32 (uint32 big-endian, IEEE)
//	32      N     payload (UTF-8 JSON EventBatch)
//
// All integers are encoded explicitly in big-endian byte order; the Go struct
// memory layout is never written to disk.
const (
	Magic                      = "CXWL"
	FormatVersion        uint8 = 1
	RecordTypeEventBatch uint8 = 1
	HeaderSize                 = 32
	MaxPayloadLength           = 1 << 20 // 1 MiB
)

var (
	ErrDuplicateJSONField = errors.New("wal: duplicate JSON field")
	ErrUnknownJSONField   = errors.New("wal: unknown JSON field")
	ErrInvalidJSONInteger = errors.New("wal: invalid JSON integer")
)

// frameHeader is the decoded fixed-size record header.
type frameHeader struct {
	Version       uint8
	RecordType    uint8
	Flags         uint16
	WALSequence   uint64
	Timestamp     int64
	PayloadLength uint32
	CRC32         uint32
}

// buildRecord encodes a complete record (header + payload), including the
// CRC32/IEEE computed over header bytes [0, 28) and the payload.
func buildRecord(seq uint64, timestamp int64, payload []byte) ([]byte, error) {
	if len(payload) > MaxPayloadLength {
		return nil, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, len(payload))
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("%w: empty payload", ErrInvalidPayload)
	}
	record := make([]byte, HeaderSize+len(payload))
	copy(record[0:4], Magic)
	record[4] = FormatVersion
	record[5] = RecordTypeEventBatch
	binary.BigEndian.PutUint16(record[6:8], 0)
	binary.BigEndian.PutUint64(record[8:16], seq)
	binary.BigEndian.PutUint64(record[16:24], uint64(timestamp))
	binary.BigEndian.PutUint32(record[24:28], uint32(len(payload)))
	copy(record[HeaderSize:], payload)
	crc := recordCRC(record[:HeaderSize-4], payload)
	binary.BigEndian.PutUint32(record[HeaderSize-4:HeaderSize], crc)
	return record, nil
}

func recordCRC(headerPrefix, payload []byte) uint32 {
	h := crc32.NewIEEE()
	_, _ = h.Write(headerPrefix)
	_, _ = h.Write(payload)
	return h.Sum32()
}

func decodeHeader(raw []byte) (frameHeader, error) {
	if len(raw) != HeaderSize {
		return frameHeader{}, fmt.Errorf("%w: short header %d bytes", ErrInvalidHeader, len(raw))
	}
	if string(raw[0:4]) != Magic {
		return frameHeader{}, fmt.Errorf("%w: %q", ErrInvalidMagic, raw[0:4])
	}
	if raw[4] != FormatVersion {
		return frameHeader{}, fmt.Errorf("%w: %d", ErrUnsupportedVersion, raw[4])
	}
	if raw[5] != RecordTypeEventBatch {
		return frameHeader{}, fmt.Errorf("%w: %d", ErrInvalidRecordType, raw[5])
	}
	flags := binary.BigEndian.Uint16(raw[6:8])
	if flags != 0 {
		return frameHeader{}, fmt.Errorf("%w: reserved flags 0x%04x", ErrInvalidHeader, flags)
	}
	payloadLen := binary.BigEndian.Uint32(raw[24:28])
	if payloadLen > MaxPayloadLength {
		return frameHeader{}, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, payloadLen)
	}
	return frameHeader{
		Version:       raw[4],
		RecordType:    raw[5],
		Flags:         flags,
		WALSequence:   binary.BigEndian.Uint64(raw[8:16]),
		Timestamp:     int64(binary.BigEndian.Uint64(raw[16:24])),
		PayloadLength: payloadLen,
		CRC32:         binary.BigEndian.Uint32(raw[28:32]),
	}, nil
}

// validatePartialHeader validates the bytes available at EOF before concluding
// that a short header is a torn tail write rather than corruption.
func validatePartialHeader(prefix []byte) error {
	for i := 0; i < len(prefix) && i < 4; i++ {
		if prefix[i] != Magic[i] {
			return fmt.Errorf("%w: partial header prefix %q", ErrInvalidMagic, prefix)
		}
	}
	if len(prefix) >= 5 && prefix[4] != FormatVersion {
		return fmt.Errorf("%w: %d", ErrUnsupportedVersion, prefix[4])
	}
	if len(prefix) >= 6 && prefix[5] != RecordTypeEventBatch {
		return fmt.Errorf("%w: %d", ErrInvalidRecordType, prefix[5])
	}
	if len(prefix) >= 8 {
		flags := binary.BigEndian.Uint16(prefix[6:8])
		if flags != 0 {
			return fmt.Errorf("%w: reserved flags 0x%04x", ErrInvalidHeader, flags)
		}
	}
	return nil
}

type payloadBatch struct {
	WALSequence       uint64                    `json:"walSequence"`
	CommandSequence   uint64                    `json:"commandSequence"`
	CommandType       string                    `json:"commandType"`
	RequestID         string                    `json:"requestId"`
	IdempotencyKey    string                    `json:"idempotencyKey"`
	Events            []payloadEvent            `json:"events"`
	CreatedAt         int64                     `json:"createdAt"`
	IdempotencyResult *domain.IdempotencyResult `json:"idempotencyResult"`
}

func decodeStrictObject(data []byte, allowed ...string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: object token: %v", ErrInvalidPayload, err)
	}
	if delimiter, ok := tok.(json.Delim); !ok || delimiter != '{' {
		return nil, fmt.Errorf("%w: expected object", ErrInvalidPayload)
	}
	fields := make(map[string]json.RawMessage, len(allowed))
	allowedFields := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedFields[name] = struct{}{}
	}
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: object key: %v", ErrInvalidPayload, err)
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("%w: non-string object key", ErrInvalidPayload)
		}
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateJSONField, key)
		}
		if _, ok := allowedFields[key]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownJSONField, key)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, key, err)
		}
		if err := validateStrictJSONValue(raw); err != nil {
			return nil, fmt.Errorf("field %q: %w", key, err)
		}
		fields[key] = append(json.RawMessage(nil), raw...)
	}
	if tok, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("%w: object close: %v", ErrInvalidPayload, err)
	} else if delimiter, ok := tok.(json.Delim); !ok || delimiter != '}' {
		return nil, fmt.Errorf("%w: expected object close", ErrInvalidPayload)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data after object", ErrInvalidPayload)
	}
	return fields, nil
}

func validateStrictJSONValue(raw json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return validateStrictJSONTokens(dec)
}

func validateStrictJSONTokens(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	delimiter, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for dec.More() {
			keyToken, err := dec.Token()
			if err != nil {
				return fmt.Errorf("%w: object key: %v", ErrInvalidPayload, err)
			}
			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("%w: non-string object key", ErrInvalidPayload)
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("%w: %q", ErrDuplicateJSONField, key)
			}
			seen[key] = struct{}{}
			if err := validateStrictJSONTokens(dec); err != nil {
				return err
			}
		}
		if tok, err := dec.Token(); err != nil {
			return fmt.Errorf("%w: object close: %v", ErrInvalidPayload, err)
		} else if delimiter, ok := tok.(json.Delim); !ok || delimiter != '}' {
			return fmt.Errorf("%w: expected object close", ErrInvalidPayload)
		}
	case '[':
		for dec.More() {
			if err := validateStrictObjectList(dec); err != nil {
				return err
			}
		}
		if tok, err := dec.Token(); err != nil {
			return fmt.Errorf("%w: array close: %v", ErrInvalidPayload, err)
		} else if delimiter, ok := tok.(json.Delim); !ok || delimiter != ']' {
			return fmt.Errorf("%w: expected array close", ErrInvalidPayload)
		}
	}
	return nil
}

func validateStrictObjectList(dec *json.Decoder) error {
	return validateStrictJSONTokens(dec)
}

func decodeStrictUint64(raw json.RawMessage) (uint64, error) {
	value, err := decodeStrictIntegerToken(raw)
	if err != nil {
		return 0, err
	}
	if strings.HasPrefix(value, "-") {
		return 0, fmt.Errorf("%w: negative %q", ErrInvalidJSONInteger, value)
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidJSONInteger, value)
	}
	return parsed, nil
}

func decodeStrictInt64(raw json.RawMessage) (int64, error) {
	value, err := decodeStrictIntegerToken(raw)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidJSONInteger, value)
	}
	return parsed, nil
}

func decodeStrictIntegerToken(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", fmt.Errorf("%w: empty", ErrInvalidJSONInteger)
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidJSONInteger, err)
	}
	number, ok := tok.(json.Number)
	if !ok {
		return "", fmt.Errorf("%w: expected number", ErrInvalidJSONInteger)
	}
	if strings.ContainsAny(number.String(), ".eE") {
		return "", fmt.Errorf("%w: %q", ErrInvalidJSONInteger, number.String())
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", fmt.Errorf("%w: trailing data", ErrInvalidJSONInteger)
	}
	return number.String(), nil
}

var (
	eventBatchJSONFields = []string{
		"walSequence", "commandSequence", "commandType", "requestId",
		"idempotencyKey", "events", "createdAt", "idempotencyResult",
		"accountVersionChanges",
	}
	eventEnvelopeJSONFields = []string{
		"eventSequence", "eventType", "scope", "market", "timestamp", "payload",
	}
	accountVersionChangeJSONFields = []string{
		"accountId", "expectedSequence", "newSequence",
	}
	idempotencyResultJSONFields = []string{
		"clientId", "key", "scope", "requestHash", "executionStatus",
		"originalResponseSummary", "orderId", "matchesSummary", "managementResult",
		"walSequence", "eventSequenceStart", "eventSequenceEnd", "commandSequence",
		"createdAt", "expiresAt", "retentionPolicy", "resultKind",
	}
	idempotencyResultCommonJSONFields = []string{
		"clientId", "key", "scope", "requestHash", "executionStatus",
		"originalResponseSummary", "walSequence", "eventSequenceStart",
		"eventSequenceEnd", "commandSequence", "createdAt", "expiresAt",
		"retentionPolicy", "resultKind",
	}
	responseSummaryJSONFields  = []string{"httpStatus", "outcome", "message"}
	matchSummaryJSONFields     = []string{"makerOrderId", "price", "size"}
	managementResultJSONFields = []string{
		"accountId", "accountType", "previousStatus", "newStatus", "assetId", "scale",
		"creditId", "journalId", "amount", "controlVersion", "configHash",
		"fundsModeEnabled", "fundsTradingEnabled",
	}
)

func decodeStrictArray(raw json.RawMessage) ([]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: array token: %v", ErrInvalidPayload, err)
	}
	if delimiter, ok := tok.(json.Delim); !ok || delimiter != '[' {
		return nil, fmt.Errorf("%w: expected array", ErrInvalidPayload)
	}
	items := make([]json.RawMessage, 0)
	for dec.More() {
		var item json.RawMessage
		if err := dec.Decode(&item); err != nil {
			return nil, fmt.Errorf("%w: array item: %v", ErrInvalidPayload, err)
		}
		items = append(items, append(json.RawMessage(nil), item...))
	}
	if tok, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("%w: array close: %v", ErrInvalidPayload, err)
	} else if delimiter, ok := tok.(json.Delim); !ok || delimiter != ']' {
		return nil, fmt.Errorf("%w: expected array close", ErrInvalidPayload)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data after array", ErrInvalidPayload)
	}
	return items, nil
}

func decodeStrictString(raw json.RawMessage) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return "", fmt.Errorf("%w: string token: %v", ErrInvalidPayload, err)
	}
	value, ok := tok.(string)
	if !ok {
		return "", fmt.Errorf("%w: expected string", ErrInvalidPayload)
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", fmt.Errorf("%w: trailing data after string", ErrInvalidPayload)
	}
	return value, nil
}

func decodeStrictInt32(raw json.RawMessage) (int32, error) {
	value, err := decodeStrictInt64(raw)
	if err != nil {
		return 0, err
	}
	if value < -2147483648 || value > 2147483647 {
		return 0, fmt.Errorf("%w: int32 overflow %d", ErrInvalidJSONInteger, value)
	}
	return int32(value), nil
}

func decodeStrictHash32(raw json.RawMessage) ([32]byte, error) {
	var hash [32]byte
	items, err := decodeStrictArray(raw)
	if err != nil {
		return hash, err
	}
	if len(items) != 32 {
		return hash, fmt.Errorf("%w: hash length %d", ErrInvalidPayload, len(items))
	}
	for i, item := range items {
		value, err := decodeStrictUint64(item)
		if err != nil {
			return hash, fmt.Errorf("hash[%d]: %w", i, err)
		}
		if value > 255 {
			return hash, fmt.Errorf("%w: hash[%d] %d", ErrInvalidPayload, i, value)
		}
		hash[i] = byte(value)
	}
	return hash, nil
}

func requireStrictFields(fields map[string]json.RawMessage, names ...string) error {
	for _, name := range names {
		if _, ok := fields[name]; !ok {
			return fmt.Errorf("%w: missing field %q", ErrInvalidPayload, name)
		}
	}
	return nil
}

func requireStrictJSONObject(raw json.RawMessage, name string) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return fmt.Errorf("%w: %s must be object", ErrInvalidPayload, name)
	}
	return nil
}

func validCommandType(value CommandType) bool {
	switch value {
	case CommandPlaceLimit, CommandPlaceMarket, CommandCancel,
		CommandCreateAccount, CommandChangeAccountStatus,
		CommandCreateAsset, CommandChangeAssetStatus,
		CommandSimulatedCredit, CommandPrepareFundsMode, CommandActivateFundsTrading:
		return true
	default:
		return false
	}
}

func validEventType(value EventType) bool {
	switch value {
	case EventAccountCreated, EventAccountStatusChanged,
		EventAssetCreated, EventAssetStatusChanged,
		EventFundsModePrepared, EventFundsTradingActivated,
		EventSimulatedCreditApplied, EventJournalPosted,
		EventReservationCreated, EventReservationConsumed, EventReservationReleased,
		EventTradeSettled,
		EventOrderAccepted, EventOrderRejected, EventOrderOpened, EventTradeExecuted,
		EventOrderPartiallyFilled, EventOrderFilled, EventOrderCanceled:
		return true
	default:
		return false
	}
}

func validExecutionStatus(value ExecutionStatus) bool {
	return value == ExecutionSucceeded || value == ExecutionRejected
}

func resultKindForCommand(command CommandType) (ResultKind, bool) {
	switch command {
	case CommandPlaceLimit, CommandPlaceMarket, CommandCancel:
		return ResultOrder, true
	case CommandCreateAccount:
		return ResultAccountCreated, true
	case CommandChangeAccountStatus:
		return ResultAccountStatusChanged, true
	case CommandCreateAsset:
		return ResultAssetCreated, true
	case CommandChangeAssetStatus:
		return ResultAssetStatusChanged, true
	case CommandSimulatedCredit:
		return ResultCreditApplied, true
	case CommandPrepareFundsMode:
		return ResultFundsModePrepared, true
	case CommandActivateFundsTrading:
		return ResultFundsTradingActivated, true
	default:
		return "", false
	}
}

func decodeStrictEventBatch(payload []byte) (EventBatch, error) {
	fields, err := decodeStrictObject(payload, eventBatchJSONFields...)
	if err != nil {
		return EventBatch{}, fmt.Errorf("event batch: %w", err)
	}
	if err := requireStrictFields(fields, eventBatchJSONFields...); err != nil {
		return EventBatch{}, fmt.Errorf("event batch: %w", err)
	}
	walSequence, err := decodeStrictUint64(fields["walSequence"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("walSequence: %w", err)
	}
	if walSequence == 0 {
		return EventBatch{}, fmt.Errorf("%w: walSequence must be >=1", ErrInvalidPayload)
	}
	commandSequence, err := decodeStrictUint64(fields["commandSequence"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("commandSequence: %w", err)
	}
	if commandSequence == 0 {
		return EventBatch{}, fmt.Errorf("%w: commandSequence must be >=1", ErrInvalidPayload)
	}
	commandTypeString, err := decodeStrictString(fields["commandType"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("commandType: %w", err)
	}
	commandType := CommandType(commandTypeString)
	if !validCommandType(commandType) {
		return EventBatch{}, fmt.Errorf("%w: commandType %q", ErrInvalidPayload, commandType)
	}
	requestID, err := decodeStrictString(fields["requestId"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("requestId: %w", err)
	}
	if requestID == "" {
		return EventBatch{}, fmt.Errorf("%w: requestId empty", ErrInvalidPayload)
	}
	idempotencyKey, err := decodeStrictString(fields["idempotencyKey"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("idempotencyKey: %w", err)
	}
	if idempotencyKey == "" {
		return EventBatch{}, fmt.Errorf("%w: idempotencyKey empty", ErrInvalidPayload)
	}
	idempotencyFields, err := decodeStrictObject(fields["idempotencyResult"], idempotencyResultJSONFields...)
	if err != nil {
		return EventBatch{}, fmt.Errorf("idempotencyResult: %w", err)
	}
	if err := requireStrictFields(idempotencyFields, idempotencyResultCommonJSONFields...); err != nil {
		return EventBatch{}, fmt.Errorf("idempotencyResult: %w", err)
	}
	eventsRaw, err := decodeStrictArray(fields["events"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("events: %w", err)
	}
	if len(eventsRaw) == 0 {
		return EventBatch{}, fmt.Errorf("%w: events empty", ErrInvalidPayload)
	}
	events := make([]Event, 0, len(eventsRaw))
	for i, item := range eventsRaw {
		eventFields, err := decodeStrictObject(item, "type", "data")
		if err != nil {
			return EventBatch{}, fmt.Errorf("event %d: %w", i, err)
		}
		if err := requireStrictFields(eventFields, "type", "data"); err != nil {
			return EventBatch{}, fmt.Errorf("event %d: %w", i, err)
		}
		typeString, err := decodeStrictString(eventFields["type"])
		if err != nil {
			return EventBatch{}, fmt.Errorf("event %d type: %w", i, err)
		}
		eventType := EventType(typeString)
		if !validEventType(eventType) {
			return EventBatch{}, fmt.Errorf("%w: event %d type %q", ErrInvalidPayload, i, eventType)
		}
		envelope, err := decodeStrictEventEnvelope(eventFields["data"])
		if err != nil {
			return EventBatch{}, fmt.Errorf("event %d data: %w", i, err)
		}
		if envelope.EventType != eventType {
			return EventBatch{}, fmt.Errorf("%w: event %d type %q data %q", ErrInvalidPayload, i, eventType, envelope.EventType)
		}
		events = append(events, Event{Type: eventType, Data: envelope})
	}
	createdAt, err := decodeStrictInt64(fields["createdAt"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("createdAt: %w", err)
	}
	if createdAt < 0 {
		return EventBatch{}, fmt.Errorf("%w: createdAt negative", ErrInvalidPayload)
	}
	changesRaw, err := decodeStrictArray(fields["accountVersionChanges"])
	if err != nil {
		return EventBatch{}, fmt.Errorf("accountVersionChanges: %w", err)
	}
	changes := make([]AccountVersionChange, 0, len(changesRaw))
	var previousAccountID uint64
	for i, item := range changesRaw {
		changeFields, err := decodeStrictObject(item, accountVersionChangeJSONFields...)
		if err != nil {
			return EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %w", i, err)
		}
		if err := requireStrictFields(changeFields, accountVersionChangeJSONFields...); err != nil {
			return EventBatch{}, fmt.Errorf("accountVersionChanges[%d]: %w", i, err)
		}
		accountID, err := decodeStrictUint64(changeFields["accountId"])
		if err != nil {
			return EventBatch{}, fmt.Errorf("accountVersionChanges[%d] accountId: %w", i, err)
		}
		expected, err := decodeStrictUint64(changeFields["expectedSequence"])
		if err != nil {
			return EventBatch{}, fmt.Errorf("accountVersionChanges[%d] expectedSequence: %w", i, err)
		}
		next, err := decodeStrictUint64(changeFields["newSequence"])
		if err != nil {
			return EventBatch{}, fmt.Errorf("accountVersionChanges[%d] newSequence: %w", i, err)
		}
		if accountID == 0 || expected == 0 || next == 0 {
			return EventBatch{}, fmt.Errorf("%w: accountVersionChanges[%d] zero id/sequence", ErrInvalidPayload, i)
		}
		if expected == ^uint64(0) || next != expected+1 {
			return EventBatch{}, fmt.Errorf("%w: accountVersionChanges[%d] sequence not expected+1", ErrInvalidPayload, i)
		}
		if i > 0 && accountID <= previousAccountID {
			return EventBatch{}, fmt.Errorf("%w: accountVersionChanges[%d] accountId not strictly ascending", ErrInvalidPayload, i)
		}
		previousAccountID = accountID
		changes = append(changes, AccountVersionChange{
			AccountID:        accountID,
			ExpectedSequence: expected,
			NewSequence:      next,
		})
	}
	idempotencyResult, err := decodeStrictIdempotencyResult(idempotencyFields, idempotencyKey, commandType, walSequence, commandSequence)
	if err != nil {
		return EventBatch{}, fmt.Errorf("idempotencyResult: %w", err)
	}
	return EventBatch{
		WALSequence:           walSequence,
		CommandSequence:       commandSequence,
		CommandType:           commandType,
		RequestID:             requestID,
		IdempotencyKey:        &idempotencyKey,
		Events:                events,
		CreatedAt:             createdAt,
		IdempotencyResult:     idempotencyResult,
		AccountVersionChanges: changes,
	}, nil
}

var strictPayloadJSONFields = map[EventType][]string{
	EventOrderAccepted: {
		"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
		"side", "orderType", "price", "originalSize", "orderVersion",
	},
	EventOrderRejected: {
		"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
		"side", "orderType", "price", "originalSize", "reason", "orderVersion",
	},
	EventOrderOpened: {
		"orderId", "clientOrderId", "accountId", "reservationId", "side",
		"price", "remainingSize", "orderVersion", "placementSeq",
	},
	EventTradeExecuted: {
		"tradeId", "takerOrderId", "makerOrderId", "price", "quantity",
		"takerSide", "makerSide", "expectedTakerVersion", "expectedMakerVersion",
		"commandSequence", "requestId", "takerClientOrderId", "makerClientOrderId",
	},
	EventOrderPartiallyFilled: {
		"orderId", "clientOrderId", "accountId", "reservationId", "tradeId",
		"fillSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "executedPrice",
	},
	EventOrderFilled: {
		"orderId", "clientOrderId", "accountId", "reservationId", "tradeId",
		"fillSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "executedPrice",
	},
	EventOrderCanceled: {
		"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
		"canceledSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "reason",
	},
	EventAccountCreated:       {"accountId", "accountType", "status", "createdAt"},
	EventAccountStatusChanged: {"accountId", "expectedStatus", "newStatus", "reason", "actor"},
	EventAssetCreated:         {"assetId", "scale", "status", "createdAt"},
	EventAssetStatusChanged:   {"assetId", "expectedStatus", "newStatus", "reason"},
	EventFundsModePrepared: {
		"controlVersion", "expectedPreviousFlags", "newFlags", "configHash", "reason", "actor",
	},
	EventFundsTradingActivated: {
		"controlVersion", "expectedPreviousFlags", "newFlags", "configHash", "reason", "actor",
	},
	EventSimulatedCreditApplied: {
		"creditId", "accountId", "assetId", "amount", "journalId",
		"sourceType", "sourceId", "sourceOrdinal", "requestId",
	},
	EventJournalPosted: {
		"journalId", "sourceType", "sourceId", "sourceOrdinal",
		"assetId", "reservationId", "postings",
	},
	EventReservationCreated: {
		"reservationId", "accountId", "orderId", "assetId", "initialAmount",
		"remainingAmount", "consumedAmount", "releasedAmount", "status",
		"version", "fundingJournalId", "sourceOrdinal",
	},
	EventReservationConsumed: {
		"reservationId", "sourceType", "sourceId", "sourceOrdinal",
		"amount", "remainingBefore", "remainingAfter", "journalId", "reason",
	},
	EventReservationReleased: {
		"reservationId", "sourceType", "sourceId", "sourceOrdinal",
		"amount", "remainingBefore", "remainingAfter", "journalId", "reason",
	},
	EventTradeSettled: {
		"tradeId", "settlementGroupId", "buyerAccountId", "sellerAccountId",
		"buyerReservationId", "sellerReservationId", "baseAssetId", "quoteAssetId",
		"baseAmount", "quoteAmount", "buyerConsumedQuote", "buyerReleasedQuote",
		"sellerConsumedBase", "sellerBaseReleased", "quoteJournalId", "baseJournalId",
	},
}

func decodeStrictBool(raw json.RawMessage) (bool, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return false, fmt.Errorf("%w: bool token: %v", ErrInvalidPayload, err)
	}
	value, ok := tok.(bool)
	if !ok {
		return false, fmt.Errorf("%w: expected bool", ErrInvalidPayload)
	}
	if _, err := dec.Token(); err != io.EOF {
		return false, fmt.Errorf("%w: trailing data after bool", ErrInvalidPayload)
	}
	return value, nil
}

func strictUintField(fields map[string]json.RawMessage, name string) (uint64, error) {
	value, err := decodeStrictUint64(fields[name])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func strictIntField(fields map[string]json.RawMessage, name string) (int64, error) {
	value, err := decodeStrictInt64(fields[name])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func strictUint8Field(fields map[string]json.RawMessage, name string) (uint8, error) {
	value, err := strictUintField(fields, name)
	if err != nil {
		return 0, err
	}
	if value > 255 {
		return 0, fmt.Errorf("%w: %s overflow uint8", ErrInvalidJSONInteger, name)
	}
	return uint8(value), nil
}

func strictUint32Field(fields map[string]json.RawMessage, name string) (uint32, error) {
	value, err := strictUintField(fields, name)
	if err != nil {
		return 0, err
	}
	if value > 4294967295 {
		return 0, fmt.Errorf("%w: %s overflow uint32", ErrInvalidJSONInteger, name)
	}
	return uint32(value), nil
}

func strictStringField(fields map[string]json.RawMessage, name string) (string, error) {
	value, err := decodeStrictString(fields[name])
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func strictBoolField(fields map[string]json.RawMessage, name string) (bool, error) {
	value, err := decodeStrictBool(fields[name])
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func validSide(value Side) bool {
	return value == SideBid || value == SideAsk
}

func validOrderType(value OrderType) bool {
	return value == OrderLimit || value == OrderMarket
}

func validOrderRejectedReason(value OrderRejectedReason) bool {
	return value == OrderRejectedInsufficientLiquidity
}

func validOrderCanceledReason(value OrderCanceledReason) bool {
	return value == OrderCanceledByClient
}

func validActor(value Actor) bool {
	return value == ActorClient || value == ActorSystem
}

func validJournalSourceType(value JournalSourceType) bool {
	switch value {
	case JournalOrderFunding, JournalTradeSettlement, JournalOrderCancellation, JournalSimulatedCredit:
		return true
	default:
		return false
	}
}

func validReservationSourceType(value ReservationSourceType) bool {
	switch value {
	case ReservationOrderFunding, ReservationTradeSettlement, ReservationOrderCancellation:
		return true
	default:
		return false
	}
}

func validReservationReason(value ReservationReason) bool {
	switch value {
	case ReservationReasonOrderCancellation, ReservationReasonTradeSettlement, ReservationReasonPriceImprovement:
		return true
	default:
		return false
	}
}

func validLedgerAccountCode(value LedgerAccountCode) bool {
	switch value {
	case LedgerUserAvailable, LedgerUserReserved, LedgerExchangeCustody,
		LedgerExternalClearing, LedgerFeeRevenue:
		return true
	default:
		return false
	}
}

func validateStrictOrderPrice(orderType OrderType, price int64) error {
	switch orderType {
	case OrderLimit:
		if price <= 0 {
			return fmt.Errorf("%w: LIMIT price must be >0", ErrInvalidPayload)
		}
	case OrderMarket:
		if price != 0 {
			return fmt.Errorf("%w: MARKET price must be 0", ErrInvalidPayload)
		}
	default:
		return fmt.Errorf("%w: orderType %q", ErrInvalidPayload, orderType)
	}
	return nil
}

func validateStrictFlags(raw json.RawMessage, wantFundsMode, wantTrading bool) error {
	fields, err := decodeStrictObject(raw, "fundsModeEnabled", "fundsTradingEnabled")
	if err != nil {
		return err
	}
	if err := requireStrictFields(fields, "fundsModeEnabled", "fundsTradingEnabled"); err != nil {
		return err
	}
	fundsMode, err := strictBoolField(fields, "fundsModeEnabled")
	if err != nil {
		return err
	}
	trading, err := strictBoolField(fields, "fundsTradingEnabled")
	if err != nil {
		return err
	}
	if fundsMode != wantFundsMode || trading != wantTrading {
		return fmt.Errorf("%w: flags got {%t,%t} want {%t,%t}", ErrInvalidPayload, fundsMode, trading, wantFundsMode, wantTrading)
	}
	return nil
}

func validateStrictPostings(raw json.RawMessage) error {
	items, err := decodeStrictArray(raw)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return fmt.Errorf("%w: postings empty", ErrInvalidPayload)
	}
	for i, item := range items {
		fields, err := decodeStrictObject(item, "accountId", "ledgerAccountCode", "assetId", "direction", "amount")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		if err := requireStrictFields(fields, "accountId", "ledgerAccountCode", "assetId", "direction", "amount"); err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		codeString, err := strictStringField(fields, "ledgerAccountCode")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		directionString, err := strictStringField(fields, "direction")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		amount, err := strictIntField(fields, "amount")
		if err != nil {
			return fmt.Errorf("postings[%d]: %w", i, err)
		}
		if accountID == 0 {
			return fmt.Errorf("%w: postings[%d] accountId must be >=1", ErrInvalidPayload, i)
		}
		if !validLedgerAccountCode(LedgerAccountCode(codeString)) {
			return fmt.Errorf("%w: postings[%d] ledgerAccountCode %q", ErrInvalidPayload, i, codeString)
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: postings[%d] assetId invalid", ErrInvalidPayload, i)
		}
		direction := Direction(directionString)
		if direction != DirectionDebit && direction != DirectionCredit {
			return fmt.Errorf("%w: postings[%d] direction %q", ErrInvalidPayload, i, directionString)
		}
		if amount <= 0 {
			return fmt.Errorf("%w: postings[%d] amount must be >0", ErrInvalidPayload, i)
		}
	}
	return nil
}

func validateStrictFillPayload(fields map[string]json.RawMessage, remainingZero bool) error {
	orderID, err := strictUintField(fields, "orderId")
	if err != nil {
		return err
	}
	accountID, err := strictUintField(fields, "accountId")
	if err != nil {
		return err
	}
	reservationID, err := strictUintField(fields, "reservationId")
	if err != nil {
		return err
	}
	tradeID, err := strictUintField(fields, "tradeId")
	if err != nil {
		return err
	}
	fillSize, err := strictIntField(fields, "fillSize")
	if err != nil {
		return err
	}
	cumulative, err := strictIntField(fields, "cumulativeFilledSize")
	if err != nil {
		return err
	}
	remaining, err := strictIntField(fields, "remainingSize")
	if err != nil {
		return err
	}
	version, err := strictUintField(fields, "orderVersion")
	if err != nil {
		return err
	}
	executedPrice, err := strictIntField(fields, "executedPrice")
	if err != nil {
		return err
	}
	if _, err := strictStringField(fields, "clientOrderId"); err != nil {
		return err
	}
	if orderID == 0 || accountID == 0 || reservationID == 0 || tradeID == 0 {
		return fmt.Errorf("%w: fill id must be >=1", ErrInvalidPayload)
	}
	if fillSize <= 0 || cumulative <= 0 || executedPrice <= 0 {
		return fmt.Errorf("%w: fill size/price invalid", ErrInvalidPayload)
	}
	if version < 2 {
		return fmt.Errorf("%w: orderVersion must be >=2", ErrInvalidPayload)
	}
	if remainingZero {
		if remaining != 0 {
			return fmt.Errorf("%w: remainingSize must be 0", ErrInvalidPayload)
		}
	} else if remaining <= 0 {
		return fmt.Errorf("%w: remainingSize must be >0", ErrInvalidPayload)
	}
	return nil
}

func validateStrictReservationMutation(fields map[string]json.RawMessage, released bool) error {
	reservationID, err := strictUintField(fields, "reservationId")
	if err != nil {
		return err
	}
	sourceTypeString, err := strictStringField(fields, "sourceType")
	if err != nil {
		return err
	}
	sourceID, err := strictUintField(fields, "sourceId")
	if err != nil {
		return err
	}
	sourceOrdinal, err := strictUint32Field(fields, "sourceOrdinal")
	if err != nil {
		return err
	}
	amount, err := strictIntField(fields, "amount")
	if err != nil {
		return err
	}
	remainingBefore, err := strictIntField(fields, "remainingBefore")
	if err != nil {
		return err
	}
	remainingAfter, err := strictIntField(fields, "remainingAfter")
	if err != nil {
		return err
	}
	journalID, err := strictUintField(fields, "journalId")
	if err != nil {
		return err
	}
	reasonString, err := strictStringField(fields, "reason")
	if err != nil {
		return err
	}
	sourceType := ReservationSourceType(sourceTypeString)
	reason := ReservationReason(reasonString)
	if reservationID == 0 || sourceID == 0 || sourceOrdinal == 0 || journalID == 0 {
		return fmt.Errorf("%w: reservation id/source/journal must be >=1", ErrInvalidPayload)
	}
	if amount <= 0 || remainingBefore <= 0 || remainingAfter < 0 {
		return fmt.Errorf("%w: reservation amount invalid", ErrInvalidPayload)
	}
	if amount > remainingBefore || remainingAfter > remainingBefore {
		return fmt.Errorf("%w: reservation remaining invariant broken", ErrInvalidPayload)
	}
	if released {
		if !validReservationSourceType(sourceType) || sourceType == ReservationOrderFunding {
			return fmt.Errorf("%w: reservation sourceType %q", ErrInvalidPayload, sourceType)
		}
		if !validReservationReason(reason) {
			return fmt.Errorf("%w: reservation reason %q", ErrInvalidPayload, reason)
		}
		switch sourceType {
		case ReservationOrderCancellation:
			if reason != ReservationReasonOrderCancellation {
				return fmt.Errorf("%w: ORDER_CANCELLATION reason mismatch", ErrInvalidPayload)
			}
		case ReservationTradeSettlement:
			if reason != ReservationReasonPriceImprovement {
				return fmt.Errorf("%w: TRADE_SETTLEMENT reason mismatch", ErrInvalidPayload)
			}
		}
		return nil
	}
	if sourceType != ReservationTradeSettlement || reason != ReservationReasonTradeSettlement {
		return fmt.Errorf("%w: consumed source/reason invalid", ErrInvalidPayload)
	}
	return nil
}

func validateStrictPayload(eventType EventType, raw json.RawMessage) error {
	allowed, ok := strictPayloadJSONFields[eventType]
	if !ok {
		return fmt.Errorf("%w: no payload schema for event type %q", ErrInvalidPayload, eventType)
	}
	fields, err := decodeStrictObject(raw, allowed...)
	if err != nil {
		return err
	}
	if err := requireStrictFields(fields, allowed...); err != nil {
		return err
	}
	switch eventType {
	case EventOrderAccepted, EventOrderRejected:
		orderID, err := strictUintField(fields, "orderId")
		if err != nil {
			return err
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		reservationID, err := strictUintField(fields, "reservationId")
		if err != nil {
			return err
		}
		sideString, err := strictStringField(fields, "side")
		if err != nil {
			return err
		}
		orderTypeString, err := strictStringField(fields, "orderType")
		if err != nil {
			return err
		}
		price, err := strictIntField(fields, "price")
		if err != nil {
			return err
		}
		originalSize, err := strictIntField(fields, "originalSize")
		if err != nil {
			return err
		}
		version, err := strictUintField(fields, "orderVersion")
		if err != nil {
			return err
		}
		if _, err := strictStringField(fields, "clientOrderId"); err != nil {
			return err
		}
		if _, err := strictStringField(fields, "requestId"); err != nil {
			return err
		}
		if orderID == 0 || accountID == 0 || version == 0 || originalSize <= 0 {
			return fmt.Errorf("%w: order id/version/size invalid", ErrInvalidPayload)
		}
		if !validSide(Side(sideString)) {
			return fmt.Errorf("%w: side %q", ErrInvalidPayload, sideString)
		}
		orderType := OrderType(orderTypeString)
		if err := validateStrictOrderPrice(orderType, price); err != nil {
			return err
		}
		if eventType == EventOrderRejected {
			if reservationID != 0 {
				return fmt.Errorf("%w: rejected reservationId must be 0", ErrInvalidPayload)
			}
			reasonString, err := strictStringField(fields, "reason")
			if err != nil {
				return err
			}
			if !validOrderRejectedReason(OrderRejectedReason(reasonString)) {
				return fmt.Errorf("%w: reason %q", ErrInvalidPayload, reasonString)
			}
		} else if reservationID == 0 {
			return fmt.Errorf("%w: reservationId must be >=1", ErrInvalidPayload)
		}
	case EventOrderOpened:
		orderID, err := strictUintField(fields, "orderId")
		if err != nil {
			return err
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		reservationID, err := strictUintField(fields, "reservationId")
		if err != nil {
			return err
		}
		price, err := strictIntField(fields, "price")
		if err != nil {
			return err
		}
		remaining, err := strictIntField(fields, "remainingSize")
		if err != nil {
			return err
		}
		version, err := strictUintField(fields, "orderVersion")
		if err != nil {
			return err
		}
		placementSeq, err := strictUintField(fields, "placementSeq")
		if err != nil {
			return err
		}
		sideString, err := strictStringField(fields, "side")
		if err != nil {
			return err
		}
		if _, err := strictStringField(fields, "clientOrderId"); err != nil {
			return err
		}
		if orderID == 0 || accountID == 0 || reservationID == 0 || placementSeq == 0 {
			return fmt.Errorf("%w: order id/reservation/placementSeq invalid", ErrInvalidPayload)
		}
		if price <= 0 || remaining <= 0 {
			return fmt.Errorf("%w: price/remainingSize must be >0", ErrInvalidPayload)
		}
		if version < 2 {
			return fmt.Errorf("%w: orderVersion must be >=2", ErrInvalidPayload)
		}
		if !validSide(Side(sideString)) {
			return fmt.Errorf("%w: side %q", ErrInvalidPayload, sideString)
		}
	case EventTradeExecuted:
		tradeID, err := strictUintField(fields, "tradeId")
		if err != nil {
			return err
		}
		takerOrderID, err := strictUintField(fields, "takerOrderId")
		if err != nil {
			return err
		}
		makerOrderID, err := strictUintField(fields, "makerOrderId")
		if err != nil {
			return err
		}
		price, err := strictIntField(fields, "price")
		if err != nil {
			return err
		}
		quantity, err := strictIntField(fields, "quantity")
		if err != nil {
			return err
		}
		takerSideString, err := strictStringField(fields, "takerSide")
		if err != nil {
			return err
		}
		makerSideString, err := strictStringField(fields, "makerSide")
		if err != nil {
			return err
		}
		takerVersion, err := strictUintField(fields, "expectedTakerVersion")
		if err != nil {
			return err
		}
		makerVersion, err := strictUintField(fields, "expectedMakerVersion")
		if err != nil {
			return err
		}
		commandSequence, err := strictUintField(fields, "commandSequence")
		if err != nil {
			return err
		}
		if _, err := strictStringField(fields, "requestId"); err != nil {
			return err
		}
		if _, err := strictStringField(fields, "takerClientOrderId"); err != nil {
			return err
		}
		if _, err := strictStringField(fields, "makerClientOrderId"); err != nil {
			return err
		}
		if tradeID == 0 || takerOrderID == 0 || makerOrderID == 0 ||
			takerVersion == 0 || makerVersion == 0 || commandSequence == 0 {
			return fmt.Errorf("%w: trade/order/version id must be >=1", ErrInvalidPayload)
		}
		if price <= 0 || quantity <= 0 {
			return fmt.Errorf("%w: price/quantity must be >0", ErrInvalidPayload)
		}
		takerSide := Side(takerSideString)
		makerSide := Side(makerSideString)
		if !validSide(takerSide) || !validSide(makerSide) || takerSide == makerSide {
			return fmt.Errorf("%w: taker/maker sides invalid", ErrInvalidPayload)
		}
		if takerOrderID == makerOrderID {
			return fmt.Errorf("%w: takerOrderId equals makerOrderId", ErrInvalidPayload)
		}
	case EventOrderPartiallyFilled:
		return validateStrictFillPayload(fields, false)
	case EventOrderFilled:
		return validateStrictFillPayload(fields, true)
	case EventOrderCanceled:
		orderID, err := strictUintField(fields, "orderId")
		if err != nil {
			return err
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		reservationID, err := strictUintField(fields, "reservationId")
		if err != nil {
			return err
		}
		canceledSize, err := strictIntField(fields, "canceledSize")
		if err != nil {
			return err
		}
		cumulative, err := strictIntField(fields, "cumulativeFilledSize")
		if err != nil {
			return err
		}
		remaining, err := strictIntField(fields, "remainingSize")
		if err != nil {
			return err
		}
		version, err := strictUintField(fields, "orderVersion")
		if err != nil {
			return err
		}
		reasonString, err := strictStringField(fields, "reason")
		if err != nil {
			return err
		}
		if _, err := strictStringField(fields, "clientOrderId"); err != nil {
			return err
		}
		if _, err := strictStringField(fields, "requestId"); err != nil {
			return err
		}
		if orderID == 0 || accountID == 0 || reservationID == 0 || version < 2 {
			return fmt.Errorf("%w: cancel id/version invalid", ErrInvalidPayload)
		}
		if canceledSize <= 0 || cumulative < 0 || remaining != 0 {
			return fmt.Errorf("%w: cancel size invalid", ErrInvalidPayload)
		}
		if !validOrderCanceledReason(OrderCanceledReason(reasonString)) {
			return fmt.Errorf("%w: reason %q", ErrInvalidPayload, reasonString)
		}
	case EventAccountCreated:
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		accountTypeString, err := strictStringField(fields, "accountType")
		if err != nil {
			return err
		}
		status, err := strictStringField(fields, "status")
		if err != nil {
			return err
		}
		createdAt, err := strictIntField(fields, "createdAt")
		if err != nil {
			return err
		}
		if accountID == 0 {
			return fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		if !validAccountType(AccountType(accountTypeString)) {
			return fmt.Errorf("%w: accountType %q", ErrInvalidPayload, accountTypeString)
		}
		if status != string(AccountActive) {
			return fmt.Errorf("%w: status must be ACTIVE", ErrInvalidPayload)
		}
		if createdAt < 0 {
			return fmt.Errorf("%w: createdAt negative", ErrInvalidPayload)
		}
	case EventAccountStatusChanged:
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		expected, err := strictStringField(fields, "expectedStatus")
		if err != nil {
			return err
		}
		next, err := strictStringField(fields, "newStatus")
		if err != nil {
			return err
		}
		reason, err := strictStringField(fields, "reason")
		if err != nil {
			return err
		}
		actorString, err := strictStringField(fields, "actor")
		if err != nil {
			return err
		}
		if accountID == 0 {
			return fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		if !validAccountStatus(expected) || !validAccountStatus(next) || expected == next {
			return fmt.Errorf("%w: account status transition invalid", ErrInvalidPayload)
		}
		if reason == "" {
			return fmt.Errorf("%w: reason empty", ErrInvalidPayload)
		}
		if !validActor(Actor(actorString)) {
			return fmt.Errorf("%w: actor %q", ErrInvalidPayload, actorString)
		}
	case EventAssetCreated:
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return err
		}
		scale, err := strictUint8Field(fields, "scale")
		if err != nil {
			return err
		}
		status, err := strictStringField(fields, "status")
		if err != nil {
			return err
		}
		createdAt, err := strictIntField(fields, "createdAt")
		if err != nil {
			return err
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if scale > 18 {
			return fmt.Errorf("%w: scale must be 0..18", ErrInvalidPayload)
		}
		if status != string(AssetActive) {
			return fmt.Errorf("%w: status must be ACTIVE", ErrInvalidPayload)
		}
		if createdAt < 0 {
			return fmt.Errorf("%w: createdAt negative", ErrInvalidPayload)
		}
	case EventAssetStatusChanged:
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return err
		}
		expected, err := strictStringField(fields, "expectedStatus")
		if err != nil {
			return err
		}
		next, err := strictStringField(fields, "newStatus")
		if err != nil {
			return err
		}
		reason, err := strictStringField(fields, "reason")
		if err != nil {
			return err
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if !validAssetStatus(expected) || !validAssetStatus(next) || expected == next {
			return fmt.Errorf("%w: asset status transition invalid", ErrInvalidPayload)
		}
		if reason == "" {
			return fmt.Errorf("%w: reason empty", ErrInvalidPayload)
		}
	case EventFundsModePrepared, EventFundsTradingActivated:
		controlVersion, err := strictUintField(fields, "controlVersion")
		if err != nil {
			return err
		}
		if _, err := decodeStrictHash32(fields["configHash"]); err != nil {
			return fmt.Errorf("configHash: %w", err)
		}
		reason, err := strictStringField(fields, "reason")
		if err != nil {
			return err
		}
		actorString, err := strictStringField(fields, "actor")
		if err != nil {
			return err
		}
		if controlVersion == 0 {
			return fmt.Errorf("%w: controlVersion must be >=1", ErrInvalidPayload)
		}
		if reason == "" {
			return fmt.Errorf("%w: reason empty", ErrInvalidPayload)
		}
		if !validActor(Actor(actorString)) {
			return fmt.Errorf("%w: actor %q", ErrInvalidPayload, actorString)
		}
		if eventType == EventFundsModePrepared {
			if err := validateStrictFlags(fields["expectedPreviousFlags"], false, false); err != nil {
				return fmt.Errorf("expectedPreviousFlags: %w", err)
			}
			if err := validateStrictFlags(fields["newFlags"], true, false); err != nil {
				return fmt.Errorf("newFlags: %w", err)
			}
		} else {
			if err := validateStrictFlags(fields["expectedPreviousFlags"], true, false); err != nil {
				return fmt.Errorf("expectedPreviousFlags: %w", err)
			}
			if err := validateStrictFlags(fields["newFlags"], true, true); err != nil {
				return fmt.Errorf("newFlags: %w", err)
			}
		}
	case EventSimulatedCreditApplied:
		creditID, err := strictUintField(fields, "creditId")
		if err != nil {
			return err
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return err
		}
		amount, err := strictIntField(fields, "amount")
		if err != nil {
			return err
		}
		journalID, err := strictUintField(fields, "journalId")
		if err != nil {
			return err
		}
		sourceTypeString, err := strictStringField(fields, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := strictUintField(fields, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := strictUint32Field(fields, "sourceOrdinal")
		if err != nil {
			return err
		}
		requestID, err := strictStringField(fields, "requestId")
		if err != nil {
			return err
		}
		if creditID == 0 || accountID == 0 || journalID == 0 || sourceID == 0 {
			return fmt.Errorf("%w: credit id must be >=1", ErrInvalidPayload)
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if requestID == "" {
			return fmt.Errorf("%w: requestId empty", ErrInvalidPayload)
		}
		if amount <= 0 {
			return fmt.Errorf("%w: amount must be >0", ErrInvalidPayload)
		}
		if JournalSourceType(sourceTypeString) != JournalSimulatedCredit || sourceOrdinal != 1 {
			return fmt.Errorf("%w: simulated credit source invalid", ErrInvalidPayload)
		}
	case EventJournalPosted:
		journalID, err := strictUintField(fields, "journalId")
		if err != nil {
			return err
		}
		sourceTypeString, err := strictStringField(fields, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := strictUintField(fields, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := strictUint32Field(fields, "sourceOrdinal")
		if err != nil {
			return err
		}
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return err
		}
		if _, err := strictUintField(fields, "reservationId"); err != nil {
			return err
		}
		if journalID == 0 || sourceID == 0 || sourceOrdinal == 0 {
			return fmt.Errorf("%w: journal id/source must be >=1", ErrInvalidPayload)
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if !validJournalSourceType(JournalSourceType(sourceTypeString)) {
			return fmt.Errorf("%w: sourceType %q", ErrInvalidPayload, sourceTypeString)
		}
		if err := validateStrictPostings(fields["postings"]); err != nil {
			return fmt.Errorf("postings: %w", err)
		}
	case EventReservationCreated:
		reservationID, err := strictUintField(fields, "reservationId")
		if err != nil {
			return err
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return err
		}
		orderID, err := strictUintField(fields, "orderId")
		if err != nil {
			return err
		}
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return err
		}
		initial, err := strictIntField(fields, "initialAmount")
		if err != nil {
			return err
		}
		remaining, err := strictIntField(fields, "remainingAmount")
		if err != nil {
			return err
		}
		consumed, err := strictIntField(fields, "consumedAmount")
		if err != nil {
			return err
		}
		released, err := strictIntField(fields, "releasedAmount")
		if err != nil {
			return err
		}
		status, err := strictStringField(fields, "status")
		if err != nil {
			return err
		}
		version, err := strictUintField(fields, "version")
		if err != nil {
			return err
		}
		fundingJournalID, err := strictUintField(fields, "fundingJournalId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := strictUint32Field(fields, "sourceOrdinal")
		if err != nil {
			return err
		}
		if reservationID == 0 || accountID == 0 || orderID == 0 || fundingJournalID == 0 {
			return fmt.Errorf("%w: reservation id must be >=1", ErrInvalidPayload)
		}
		if !validAssetID(assetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if initial <= 0 || remaining <= 0 || remaining != initial {
			return fmt.Errorf("%w: reservation amount invalid", ErrInvalidPayload)
		}
		if consumed != 0 || released != 0 {
			return fmt.Errorf("%w: consumed/released must be 0", ErrInvalidPayload)
		}
		if status != string(ReservationActive) || version != 1 || sourceOrdinal != 1 {
			return fmt.Errorf("%w: reservation status/version/ordinal invalid", ErrInvalidPayload)
		}
	case EventReservationConsumed:
		return validateStrictReservationMutation(fields, false)
	case EventReservationReleased:
		return validateStrictReservationMutation(fields, true)
	case EventTradeSettled:
		tradeID, err := strictUintField(fields, "tradeId")
		if err != nil {
			return err
		}
		settlementGroupID, err := strictUintField(fields, "settlementGroupId")
		if err != nil {
			return err
		}
		buyerAccountID, err := strictUintField(fields, "buyerAccountId")
		if err != nil {
			return err
		}
		sellerAccountID, err := strictUintField(fields, "sellerAccountId")
		if err != nil {
			return err
		}
		buyerReservationID, err := strictUintField(fields, "buyerReservationId")
		if err != nil {
			return err
		}
		sellerReservationID, err := strictUintField(fields, "sellerReservationId")
		if err != nil {
			return err
		}
		baseAssetID, err := strictStringField(fields, "baseAssetId")
		if err != nil {
			return err
		}
		quoteAssetID, err := strictStringField(fields, "quoteAssetId")
		if err != nil {
			return err
		}
		baseAmount, err := strictIntField(fields, "baseAmount")
		if err != nil {
			return err
		}
		quoteAmount, err := strictIntField(fields, "quoteAmount")
		if err != nil {
			return err
		}
		buyerConsumed, err := strictIntField(fields, "buyerConsumedQuote")
		if err != nil {
			return err
		}
		buyerReleased, err := strictIntField(fields, "buyerReleasedQuote")
		if err != nil {
			return err
		}
		sellerConsumed, err := strictIntField(fields, "sellerConsumedBase")
		if err != nil {
			return err
		}
		sellerReleased, err := strictIntField(fields, "sellerBaseReleased")
		if err != nil {
			return err
		}
		quoteJournalID, err := strictUintField(fields, "quoteJournalId")
		if err != nil {
			return err
		}
		baseJournalID, err := strictUintField(fields, "baseJournalId")
		if err != nil {
			return err
		}
		if tradeID == 0 || settlementGroupID != tradeID ||
			buyerAccountID == 0 || sellerAccountID == 0 ||
			buyerReservationID == 0 || sellerReservationID == 0 ||
			quoteJournalID == 0 || baseJournalID == 0 {
			return fmt.Errorf("%w: settlement id invalid", ErrInvalidPayload)
		}
		if !validAssetID(baseAssetID) || !validAssetID(quoteAssetID) {
			return fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if baseAmount <= 0 || quoteAmount <= 0 || buyerConsumed <= 0 || sellerConsumed <= 0 {
			return fmt.Errorf("%w: settlement amount must be >0", ErrInvalidPayload)
		}
		if buyerReleased < 0 || sellerReleased != 0 {
			return fmt.Errorf("%w: released amount invalid", ErrInvalidPayload)
		}
	}
	return nil
}

func decodeStrictPayload(eventType EventType, raw json.RawMessage) (EventPayload, error) {
	if err := validateStrictPayload(eventType, raw); err != nil {
		return nil, err
	}
	var payload EventPayload
	switch eventType {
	case EventOrderAccepted:
		payload = &OrderAcceptedPayload{}
	case EventOrderRejected:
		payload = &OrderRejectedPayload{}
	case EventOrderOpened:
		payload = &OrderOpenedPayload{}
	case EventTradeExecuted:
		payload = &TradeExecutedPayload{}
	case EventOrderPartiallyFilled:
		payload = &OrderPartiallyFilledPayload{}
	case EventOrderFilled:
		payload = &OrderFilledPayload{}
	case EventOrderCanceled:
		payload = &OrderCanceledPayload{}
	case EventAccountCreated:
		payload = &AccountCreatedPayload{}
	case EventAccountStatusChanged:
		payload = &AccountStatusChangedPayload{}
	case EventAssetCreated:
		payload = &AssetCreatedPayload{}
	case EventAssetStatusChanged:
		payload = &AssetStatusChangedPayload{}
	case EventFundsModePrepared:
		payload = &FundsModePreparedPayload{}
	case EventFundsTradingActivated:
		payload = &FundsTradingActivatedPayload{}
	case EventSimulatedCreditApplied:
		payload = &SimulatedCreditAppliedPayload{}
	case EventJournalPosted:
		payload = &JournalPostedPayload{}
	case EventReservationCreated:
		payload = &ReservationCreatedPayload{}
	case EventReservationConsumed:
		payload = &ReservationConsumedPayload{}
	case EventReservationReleased:
		payload = &ReservationReleasedPayload{}
	case EventTradeSettled:
		payload = &TradeSettledPayload{}
	default:
		return nil, fmt.Errorf("%w: no payload type for event %q", ErrInvalidPayload, eventType)
	}
	if err := json.Unmarshal(raw, payload); err != nil {
		return nil, fmt.Errorf("%w: decode payload: %v", ErrInvalidPayload, err)
	}
	return payload, nil
}

func encodeStrictPayload(eventType EventType, payload EventPayload) (json.RawMessage, error) {
	if payload == nil {
		return nil, fmt.Errorf("%w: nil payload", ErrInvalidPayload)
	}
	actualType, ok := strictPayloadEventType(payload)
	if !ok || actualType != eventType {
		return nil, fmt.Errorf("%w: payload type %q for event %q", ErrInvalidPayload, actualType, eventType)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal payload: %v", ErrInvalidPayload, err)
	}
	if _, err := decodeStrictPayload(eventType, raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func strictPayloadEventType(payload EventPayload) (EventType, bool) {
	switch payload.(type) {
	case *OrderAcceptedPayload:
		return EventOrderAccepted, true
	case *OrderRejectedPayload:
		return EventOrderRejected, true
	case *OrderOpenedPayload:
		return EventOrderOpened, true
	case *TradeExecutedPayload:
		return EventTradeExecuted, true
	case *OrderPartiallyFilledPayload:
		return EventOrderPartiallyFilled, true
	case *OrderFilledPayload:
		return EventOrderFilled, true
	case *OrderCanceledPayload:
		return EventOrderCanceled, true
	case *AccountCreatedPayload:
		return EventAccountCreated, true
	case *AccountStatusChangedPayload:
		return EventAccountStatusChanged, true
	case *AssetCreatedPayload:
		return EventAssetCreated, true
	case *AssetStatusChangedPayload:
		return EventAssetStatusChanged, true
	case *FundsModePreparedPayload:
		return EventFundsModePrepared, true
	case *FundsTradingActivatedPayload:
		return EventFundsTradingActivated, true
	case *SimulatedCreditAppliedPayload:
		return EventSimulatedCreditApplied, true
	case *JournalPostedPayload:
		return EventJournalPosted, true
	case *ReservationCreatedPayload:
		return EventReservationCreated, true
	case *ReservationConsumedPayload:
		return EventReservationConsumed, true
	case *ReservationReleasedPayload:
		return EventReservationReleased, true
	case *TradeSettledPayload:
		return EventTradeSettled, true
	default:
		return "", false
	}
}

func validateStrictEventScope(eventType EventType, scope EnvelopeScope, market string, payload EventPayload) error {
	actualType, ok := strictPayloadEventType(payload)
	if !ok || actualType != eventType {
		return fmt.Errorf("%w: payload type %q for event %q", ErrInvalidPayload, actualType, eventType)
	}
	switch eventType {
	case EventOrderAccepted, EventOrderRejected, EventOrderOpened, EventTradeExecuted,
		EventOrderPartiallyFilled, EventOrderFilled, EventOrderCanceled,
		EventReservationCreated, EventReservationConsumed, EventReservationReleased, EventTradeSettled:
		if scope != ScopeMarket {
			return fmt.Errorf("%w: %s scope must be MARKET", ErrInvalidPayload, eventType)
		}
	case EventAccountCreated, EventAccountStatusChanged, EventAssetCreated, EventAssetStatusChanged,
		EventFundsModePrepared, EventFundsTradingActivated, EventSimulatedCreditApplied:
		if scope != ScopeGlobal {
			return fmt.Errorf("%w: %s scope must be GLOBAL", ErrInvalidPayload, eventType)
		}
	case EventJournalPosted:
		journal, ok := payload.(*JournalPostedPayload)
		if !ok {
			return fmt.Errorf("%w: JournalPosted payload type mismatch", ErrInvalidPayload)
		}
		if journal.SourceType == JournalSimulatedCredit {
			if scope != ScopeGlobal || market != "" || journal.ReservationID != 0 {
				return fmt.Errorf("%w: SIMULATED_CREDIT journal must be GLOBAL with empty market and reservationId 0", ErrInvalidPayload)
			}
			return nil
		}
		if scope != ScopeMarket || market == "" || journal.ReservationID == 0 {
			return fmt.Errorf("%w: journal scope/reservation invalid", ErrInvalidPayload)
		}
	default:
		return fmt.Errorf("%w: event type %q", ErrInvalidPayload, eventType)
	}
	return nil
}

func decodeStrictEventEnvelope(raw json.RawMessage) (EventEnvelope, error) {
	fields, err := decodeStrictObject(raw, eventEnvelopeJSONFields...)
	if err != nil {
		return EventEnvelope{}, err
	}
	if err := requireStrictFields(fields, eventEnvelopeJSONFields...); err != nil {
		return EventEnvelope{}, err
	}
	eventSequence, err := decodeStrictUint64(fields["eventSequence"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("eventSequence: %w", err)
	}
	if eventSequence == 0 {
		return EventEnvelope{}, fmt.Errorf("%w: eventSequence must be >=1", ErrInvalidPayload)
	}
	typeString, err := decodeStrictString(fields["eventType"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("eventType: %w", err)
	}
	eventType := EventType(typeString)
	if !validEventType(eventType) {
		return EventEnvelope{}, fmt.Errorf("%w: eventType %q", ErrInvalidPayload, eventType)
	}
	scopeString, err := decodeStrictString(fields["scope"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("scope: %w", err)
	}
	scope := EnvelopeScope(scopeString)
	if scope != ScopeGlobal && scope != ScopeMarket {
		return EventEnvelope{}, fmt.Errorf("%w: scope %q", ErrInvalidPayload, scope)
	}
	market, err := decodeStrictString(fields["market"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("market: %w", err)
	}
	switch scope {
	case ScopeGlobal:
		if market != "" {
			return EventEnvelope{}, fmt.Errorf("%w: global event market must be empty", ErrInvalidPayload)
		}
	case ScopeMarket:
		if market == "" {
			return EventEnvelope{}, fmt.Errorf("%w: market event market empty", ErrInvalidPayload)
		}
	}
	timestamp, err := decodeStrictInt64(fields["timestamp"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("timestamp: %w", err)
	}
	if timestamp < 0 {
		return EventEnvelope{}, fmt.Errorf("%w: timestamp negative", ErrInvalidPayload)
	}
	payload, err := decodeStrictPayload(eventType, fields["payload"])
	if err != nil {
		return EventEnvelope{}, fmt.Errorf("payload: %w", err)
	}
	if err := validateStrictEventScope(eventType, scope, market, payload); err != nil {
		return EventEnvelope{}, err
	}
	return EventEnvelope{
		EventSequence: eventSequence,
		EventType:     eventType,
		Scope:         scope,
		Market:        market,
		Timestamp:     timestamp,
		Payload:       payload,
	}, nil
}

func decodeStrictResultUnion(fields map[string]json.RawMessage, kind ResultKind) (*uint64, *[]MatchSummary, *ManagementResult, error) {
	if kind == ResultOrder {
		if _, ok := fields["managementResult"]; ok {
			return nil, nil, nil, fmt.Errorf("%w: managementResult present for ORDER", ErrInvalidPayload)
		}
		orderID, err := strictUintField(fields, "orderId")
		if err != nil {
			return nil, nil, nil, err
		}
		if orderID == 0 {
			return nil, nil, nil, fmt.Errorf("%w: orderId must be >=1 for ORDER", ErrInvalidPayload)
		}
		matchesRaw, ok := fields["matchesSummary"]
		if !ok {
			return nil, nil, nil, fmt.Errorf("%w: matchesSummary missing for ORDER", ErrInvalidPayload)
		}
		matches, err := decodeStrictMatchesSummary(matchesRaw)
		if err != nil {
			return nil, nil, nil, err
		}
		return &orderID, matches, nil, nil
	}
	if _, ok := fields["orderId"]; ok {
		return nil, nil, nil, fmt.Errorf("%w: orderId present for %q", ErrInvalidPayload, kind)
	}
	if _, ok := fields["matchesSummary"]; ok {
		return nil, nil, nil, fmt.Errorf("%w: matchesSummary present for %q", ErrInvalidPayload, kind)
	}
	managementRaw, ok := fields["managementResult"]
	if !ok {
		return nil, nil, nil, fmt.Errorf("%w: managementResult missing for %q", ErrInvalidPayload, kind)
	}
	management, err := decodeStrictManagementResult(kind, managementRaw)
	if err != nil {
		return nil, nil, nil, err
	}
	return nil, nil, management, nil
}

func decodeStrictMatchesSummary(raw json.RawMessage) (*[]MatchSummary, error) {
	items, err := decodeStrictArray(raw)
	if err != nil {
		return nil, fmt.Errorf("matchesSummary: %w", err)
	}
	matches := make([]MatchSummary, 0, len(items))
	for i, item := range items {
		fields, err := decodeStrictObject(item, matchSummaryJSONFields...)
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %w", i, err)
		}
		if err := requireStrictFields(fields, matchSummaryJSONFields...); err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %w", i, err)
		}
		makerOrderID, err := strictUintField(fields, "makerOrderId")
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %w", i, err)
		}
		if makerOrderID == 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] makerOrderId must be >=1", ErrInvalidPayload, i)
		}
		price, err := strictIntField(fields, "price")
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %w", i, err)
		}
		if price <= 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] price must be >0", ErrInvalidPayload, i)
		}
		size, err := strictIntField(fields, "size")
		if err != nil {
			return nil, fmt.Errorf("matchesSummary[%d]: %w", i, err)
		}
		if size <= 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] size must be >0", ErrInvalidPayload, i)
		}
		matches = append(matches, MatchSummary{MakerOrderID: makerOrderID, Price: price, Size: size})
	}
	return &matches, nil
}

func decodeStrictManagementResult(kind ResultKind, raw json.RawMessage) (*ManagementResult, error) {
	fields, err := decodeStrictObject(raw, managementResultJSONFields...)
	if err != nil {
		return nil, fmt.Errorf("managementResult: %w", err)
	}
	var allowed []string
	switch kind {
	case ResultAccountCreated:
		allowed = []string{"accountId", "accountType"}
	case ResultAccountStatusChanged:
		allowed = []string{"accountId", "previousStatus", "newStatus"}
	case ResultAssetCreated:
		allowed = []string{"assetId", "scale"}
	case ResultAssetStatusChanged:
		allowed = []string{"assetId", "previousStatus", "newStatus"}
	case ResultCreditApplied:
		allowed = []string{"creditId", "journalId", "accountId", "assetId", "amount"}
	case ResultFundsModePrepared, ResultFundsTradingActivated:
		allowed = []string{"controlVersion", "configHash", "fundsModeEnabled", "fundsTradingEnabled"}
	default:
		return nil, fmt.Errorf("%w: resultKind %q", ErrInvalidPayload, kind)
	}
	if err := requireStrictFields(fields, allowed...); err != nil {
		return nil, fmt.Errorf("managementResult: %w", err)
	}
	if len(fields) != len(allowed) {
		return nil, fmt.Errorf("%w: managementResult has extra fields for %q", ErrInvalidPayload, kind)
	}
	result := &ManagementResult{}
	switch kind {
	case ResultAccountCreated:
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return nil, err
		}
		if accountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		accountTypeString, err := strictStringField(fields, "accountType")
		if err != nil {
			return nil, err
		}
		accountType := AccountType(accountTypeString)
		if !validAccountType(accountType) {
			return nil, fmt.Errorf("%w: accountType %q", ErrInvalidPayload, accountType)
		}
		result.AccountID = &accountID
		result.AccountType = &accountType
	case ResultAccountStatusChanged:
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return nil, err
		}
		if accountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		previous, err := strictStringField(fields, "previousStatus")
		if err != nil {
			return nil, err
		}
		if !validAccountStatus(previous) {
			return nil, fmt.Errorf("%w: previousStatus %q", ErrInvalidPayload, previous)
		}
		next, err := strictStringField(fields, "newStatus")
		if err != nil {
			return nil, err
		}
		if !validAccountStatus(next) {
			return nil, fmt.Errorf("%w: newStatus %q", ErrInvalidPayload, next)
		}
		result.AccountID = &accountID
		result.PreviousStatus = &previous
		result.NewStatus = &next
	case ResultAssetCreated:
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return nil, err
		}
		if !validAssetID(assetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		scale, err := strictUint8Field(fields, "scale")
		if err != nil {
			return nil, err
		}
		if scale > 18 {
			return nil, fmt.Errorf("%w: scale must be 0..18", ErrInvalidPayload)
		}
		result.AssetID = &assetID
		result.Scale = &scale
	case ResultAssetStatusChanged:
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return nil, err
		}
		if !validAssetID(assetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		previous, err := strictStringField(fields, "previousStatus")
		if err != nil {
			return nil, err
		}
		if !validAssetStatus(previous) {
			return nil, fmt.Errorf("%w: previousStatus %q", ErrInvalidPayload, previous)
		}
		next, err := strictStringField(fields, "newStatus")
		if err != nil {
			return nil, err
		}
		if !validAssetStatus(next) {
			return nil, fmt.Errorf("%w: newStatus %q", ErrInvalidPayload, next)
		}
		result.AssetID = &assetID
		result.PreviousStatus = &previous
		result.NewStatus = &next
	case ResultCreditApplied:
		creditID, err := strictUintField(fields, "creditId")
		if err != nil {
			return nil, err
		}
		if creditID == 0 {
			return nil, fmt.Errorf("%w: creditId must be >=1", ErrInvalidPayload)
		}
		journalID, err := strictUintField(fields, "journalId")
		if err != nil {
			return nil, err
		}
		if journalID == 0 {
			return nil, fmt.Errorf("%w: journalId must be >=1", ErrInvalidPayload)
		}
		accountID, err := strictUintField(fields, "accountId")
		if err != nil {
			return nil, err
		}
		if accountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		assetID, err := strictStringField(fields, "assetId")
		if err != nil {
			return nil, err
		}
		if !validAssetID(assetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		amount, err := strictIntField(fields, "amount")
		if err != nil {
			return nil, err
		}
		if amount <= 0 {
			return nil, fmt.Errorf("%w: amount must be >0", ErrInvalidPayload)
		}
		result.CreditID = &creditID
		result.JournalID = &journalID
		result.AccountID = &accountID
		result.AssetID = &assetID
		result.Amount = &amount
	case ResultFundsModePrepared, ResultFundsTradingActivated:
		controlVersion, err := strictUintField(fields, "controlVersion")
		if err != nil {
			return nil, err
		}
		if controlVersion == 0 {
			return nil, fmt.Errorf("%w: controlVersion must be >=1", ErrInvalidPayload)
		}
		configHash, err := decodeStrictHash32(fields["configHash"])
		if err != nil {
			return nil, fmt.Errorf("configHash: %w", err)
		}
		fundsModeEnabled, err := strictBoolField(fields, "fundsModeEnabled")
		if err != nil {
			return nil, err
		}
		if !fundsModeEnabled {
			return nil, fmt.Errorf("%w: fundsModeEnabled must be true", ErrInvalidPayload)
		}
		fundsTradingEnabled, err := strictBoolField(fields, "fundsTradingEnabled")
		if err != nil {
			return nil, err
		}
		wantTrading := kind == ResultFundsTradingActivated
		if fundsTradingEnabled != wantTrading {
			return nil, fmt.Errorf("%w: fundsTradingEnabled invalid", ErrInvalidPayload)
		}
		result.ControlVersion = &controlVersion
		result.ConfigHash = &configHash
		result.FundsModeEnabled = &fundsModeEnabled
		result.FundsTradingEnabled = &fundsTradingEnabled
	}
	return result, nil
}

func decodeStrictIdempotencyResult(fields map[string]json.RawMessage, key string, command CommandType, walSequence, commandSequence uint64) (*IdempotencyResult, error) {
	clientID, err := decodeStrictString(fields["clientId"])
	if err != nil {
		return nil, fmt.Errorf("clientId: %w", err)
	}
	resultKey, err := decodeStrictString(fields["key"])
	if err != nil {
		return nil, fmt.Errorf("key: %w", err)
	}
	if resultKey != key {
		return nil, fmt.Errorf("%w: idempotency key mismatch", ErrInvalidPayload)
	}
	scopeString, err := decodeStrictString(fields["scope"])
	if err != nil {
		return nil, fmt.Errorf("scope: %w", err)
	}
	scope := CommandType(scopeString)
	if scope != command {
		return nil, fmt.Errorf("%w: idempotency scope mismatch", ErrInvalidPayload)
	}
	requestHash, err := decodeStrictHash32(fields["requestHash"])
	if err != nil {
		return nil, fmt.Errorf("requestHash: %w", err)
	}
	statusString, err := decodeStrictString(fields["executionStatus"])
	if err != nil {
		return nil, fmt.Errorf("executionStatus: %w", err)
	}
	status := ExecutionStatus(statusString)
	if !validExecutionStatus(status) {
		return nil, fmt.Errorf("%w: executionStatus %q", ErrInvalidPayload, status)
	}
	summaryFields, err := decodeStrictObject(fields["originalResponseSummary"], responseSummaryJSONFields...)
	if err != nil {
		return nil, fmt.Errorf("originalResponseSummary: %w", err)
	}
	if err := requireStrictFields(summaryFields, responseSummaryJSONFields...); err != nil {
		return nil, fmt.Errorf("originalResponseSummary: %w", err)
	}
	httpStatus, err := decodeStrictInt32(summaryFields["httpStatus"])
	if err != nil {
		return nil, fmt.Errorf("originalResponseSummary.httpStatus: %w", err)
	}
	outcome, err := decodeStrictString(summaryFields["outcome"])
	if err != nil {
		return nil, fmt.Errorf("originalResponseSummary.outcome: %w", err)
	}
	if outcome == "" {
		return nil, fmt.Errorf("%w: originalResponseSummary.outcome empty", ErrInvalidPayload)
	}
	message, err := decodeStrictString(summaryFields["message"])
	if err != nil {
		return nil, fmt.Errorf("originalResponseSummary.message: %w", err)
	}
	resultWalSequence, err := decodeStrictUint64(fields["walSequence"])
	if err != nil {
		return nil, fmt.Errorf("walSequence: %w", err)
	}
	if resultWalSequence != walSequence {
		return nil, fmt.Errorf("%w: idempotency walSequence mismatch", ErrInvalidPayload)
	}
	eventStart, err := decodeStrictUint64(fields["eventSequenceStart"])
	if err != nil {
		return nil, fmt.Errorf("eventSequenceStart: %w", err)
	}
	if eventStart == 0 {
		return nil, fmt.Errorf("%w: eventSequenceStart must be >=1", ErrInvalidPayload)
	}
	eventEnd, err := decodeStrictUint64(fields["eventSequenceEnd"])
	if err != nil {
		return nil, fmt.Errorf("eventSequenceEnd: %w", err)
	}
	if eventEnd < eventStart {
		return nil, fmt.Errorf("%w: eventSequenceEnd before start", ErrInvalidPayload)
	}
	resultCommandSequence, err := decodeStrictUint64(fields["commandSequence"])
	if err != nil {
		return nil, fmt.Errorf("commandSequence: %w", err)
	}
	if resultCommandSequence != commandSequence {
		return nil, fmt.Errorf("%w: idempotency commandSequence mismatch", ErrInvalidPayload)
	}
	createdAt, err := decodeStrictInt64(fields["createdAt"])
	if err != nil {
		return nil, fmt.Errorf("createdAt: %w", err)
	}
	if createdAt < 0 {
		return nil, fmt.Errorf("%w: idempotency createdAt negative", ErrInvalidPayload)
	}
	if trimmed := bytes.TrimSpace(fields["expiresAt"]); len(trimmed) == 0 || string(trimmed) != "null" {
		return nil, fmt.Errorf("%w: expiresAt must be null", ErrInvalidPayload)
	}
	retentionPolicy, err := decodeStrictString(fields["retentionPolicy"])
	if err != nil {
		return nil, fmt.Errorf("retentionPolicy: %w", err)
	}
	if retentionPolicy != RetentionPolicyPermanent {
		return nil, fmt.Errorf("%w: retentionPolicy %q", ErrInvalidPayload, retentionPolicy)
	}
	resultKindString, err := decodeStrictString(fields["resultKind"])
	if err != nil {
		return nil, fmt.Errorf("resultKind: %w", err)
	}
	resultKind := ResultKind(resultKindString)
	wantKind, ok := resultKindForCommand(command)
	if !ok || resultKind != wantKind {
		return nil, fmt.Errorf("%w: resultKind %q for command %q", ErrInvalidPayload, resultKind, command)
	}
	orderID, matchesSummary, managementResult, err := decodeStrictResultUnion(fields, resultKind)
	if err != nil {
		return nil, err
	}
	return &IdempotencyResult{
		ClientID:                clientID,
		Key:                     resultKey,
		Scope:                   scope,
		RequestHash:             requestHash,
		ExecutionStatus:         status,
		OriginalResponseSummary: ResponseSummary{HTTPStatus: httpStatus, Outcome: outcome, Message: message},
		WALSequence:             resultWalSequence,
		EventSequenceStart:      eventStart,
		EventSequenceEnd:        eventEnd,
		CommandSequence:         resultCommandSequence,
		CreatedAt:               createdAt,
		RetentionPolicy:         retentionPolicy,
		ResultKind:              resultKind,
		OrderID:                 orderID,
		MatchesSummary:          matchesSummary,
		ManagementResult:        managementResult,
	}, nil
}

func strictJSONString(value string) json.RawMessage {
	encoded, _ := json.Marshal(value)
	return encoded
}

func strictJSONUint64(value uint64) json.RawMessage {
	return strconv.AppendUint(nil, value, 10)
}

func strictJSONInt64(value int64) json.RawMessage {
	return strconv.AppendInt(nil, value, 10)
}

func strictJSONUint8(value uint8) json.RawMessage {
	return strconv.AppendUint(nil, uint64(value), 10)
}

func strictJSONBool(value bool) json.RawMessage {
	if value {
		return json.RawMessage("true")
	}
	return json.RawMessage("false")
}

func strictJSONHash32(hash [32]byte) json.RawMessage {
	encoded := []byte{'['}
	for i, value := range hash {
		if i > 0 {
			encoded = append(encoded, ',')
		}
		encoded = strconv.AppendUint(encoded, uint64(value), 10)
	}
	return append(encoded, ']')
}

func strictJSONObject(fields map[string]json.RawMessage) json.RawMessage {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	encoded := []byte{'{'}
	for i, name := range names {
		if i > 0 {
			encoded = append(encoded, ',')
		}
		key, _ := json.Marshal(name)
		encoded = append(encoded, key...)
		encoded = append(encoded, ':')
		encoded = append(encoded, fields[name]...)
	}
	return append(encoded, '}')
}

func strictJSONArray(items []json.RawMessage) json.RawMessage {
	encoded := []byte{'['}
	for i, item := range items {
		if i > 0 {
			encoded = append(encoded, ',')
		}
		encoded = append(encoded, item...)
	}
	return append(encoded, ']')
}

func validAccountType(value AccountType) bool {
	switch value {
	case AccountUser, AccountSystem:
		return true
	default:
		return false
	}
}

func validAccountStatus(value string) bool {
	switch AccountStatus(value) {
	case AccountActive, AccountFrozen:
		return true
	default:
		return false
	}
}

func validAssetStatus(value string) bool {
	switch AssetStatus(value) {
	case AssetActive, AssetDisabled:
		return true
	default:
		return false
	}
}

func validAssetID(value string) bool {
	if len(value) == 0 || len(value) > 32 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.' {
			continue
		}
		return false
	}
	return true
}

func encodeStrictEventBatch(batch EventBatch) ([]byte, error) {
	if batch.WALSequence == 0 {
		return nil, fmt.Errorf("%w: walSequence must be >=1", ErrInvalidPayload)
	}
	if batch.CommandSequence == 0 {
		return nil, fmt.Errorf("%w: commandSequence must be >=1", ErrInvalidPayload)
	}
	if !validCommandType(batch.CommandType) {
		return nil, fmt.Errorf("%w: commandType %q", ErrInvalidPayload, batch.CommandType)
	}
	if batch.RequestID == "" {
		return nil, fmt.Errorf("%w: requestId empty", ErrInvalidPayload)
	}
	if batch.IdempotencyKey == nil || *batch.IdempotencyKey == "" {
		return nil, fmt.Errorf("%w: idempotencyKey empty or missing", ErrInvalidPayload)
	}
	if batch.IdempotencyResult == nil {
		return nil, fmt.Errorf("%w: idempotencyResult missing", ErrInvalidPayload)
	}
	if len(batch.Events) == 0 {
		return nil, fmt.Errorf("%w: events empty", ErrInvalidPayload)
	}
	if batch.AccountVersionChanges == nil {
		return nil, fmt.Errorf("%w: accountVersionChanges missing", ErrInvalidPayload)
	}
	if batch.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: createdAt negative", ErrInvalidPayload)
	}
	events := make([]json.RawMessage, 0, len(batch.Events))
	for i, event := range batch.Events {
		envelope, err := encodeStrictEventEnvelope(event)
		if err != nil {
			return nil, fmt.Errorf("event %d: %w", i, err)
		}
		events = append(events, strictJSONObject(map[string]json.RawMessage{
			"type": strictJSONString(string(event.Type)),
			"data": envelope,
		}))
	}
	changes := make([]json.RawMessage, 0, len(batch.AccountVersionChanges))
	var previousAccountID uint64
	for i, change := range batch.AccountVersionChanges {
		if change.AccountID == 0 || change.ExpectedSequence == 0 || change.NewSequence == 0 {
			return nil, fmt.Errorf("%w: accountVersionChanges[%d] zero id/sequence", ErrInvalidPayload, i)
		}
		if change.ExpectedSequence == ^uint64(0) || change.NewSequence != change.ExpectedSequence+1 {
			return nil, fmt.Errorf("%w: accountVersionChanges[%d] sequence not expected+1", ErrInvalidPayload, i)
		}
		if i > 0 && change.AccountID <= previousAccountID {
			return nil, fmt.Errorf("%w: accountVersionChanges[%d] accountId not strictly ascending", ErrInvalidPayload, i)
		}
		previousAccountID = change.AccountID
		changes = append(changes, strictJSONObject(map[string]json.RawMessage{
			"accountId":        strictJSONUint64(change.AccountID),
			"expectedSequence": strictJSONUint64(change.ExpectedSequence),
			"newSequence":      strictJSONUint64(change.NewSequence),
		}))
	}
	idempotencyResult, err := encodeStrictIdempotencyResult(batch.IdempotencyResult, *batch.IdempotencyKey,
		batch.CommandType, batch.WALSequence, batch.CommandSequence)
	if err != nil {
		return nil, fmt.Errorf("idempotencyResult: %w", err)
	}
	return strictJSONObject(map[string]json.RawMessage{
		"walSequence":           strictJSONUint64(batch.WALSequence),
		"commandSequence":       strictJSONUint64(batch.CommandSequence),
		"commandType":           strictJSONString(string(batch.CommandType)),
		"requestId":             strictJSONString(batch.RequestID),
		"idempotencyKey":        strictJSONString(*batch.IdempotencyKey),
		"events":                strictJSONArray(events),
		"createdAt":             strictJSONInt64(batch.CreatedAt),
		"idempotencyResult":     idempotencyResult,
		"accountVersionChanges": strictJSONArray(changes),
	}), nil
}

func encodeStrictEventEnvelope(event Event) (json.RawMessage, error) {
	if !validEventType(event.Type) {
		return nil, fmt.Errorf("%w: event type %q", ErrInvalidPayload, event.Type)
	}
	if !validEventType(event.Data.EventType) {
		return nil, fmt.Errorf("%w: envelope eventType %q", ErrInvalidPayload, event.Data.EventType)
	}
	if event.Type != event.Data.EventType {
		return nil, fmt.Errorf("%w: event type %q data %q", ErrInvalidPayload, event.Type, event.Data.EventType)
	}
	if event.Data.EventSequence == 0 {
		return nil, fmt.Errorf("%w: eventSequence must be >=1", ErrInvalidPayload)
	}
	if event.Data.Scope != ScopeGlobal && event.Data.Scope != ScopeMarket {
		return nil, fmt.Errorf("%w: scope %q", ErrInvalidPayload, event.Data.Scope)
	}
	if event.Data.Scope == ScopeGlobal && event.Data.Market != "" {
		return nil, fmt.Errorf("%w: global event market must be empty", ErrInvalidPayload)
	}
	if event.Data.Scope == ScopeMarket && event.Data.Market == "" {
		return nil, fmt.Errorf("%w: market event market empty", ErrInvalidPayload)
	}
	if event.Data.Timestamp < 0 {
		return nil, fmt.Errorf("%w: timestamp negative", ErrInvalidPayload)
	}
	payload, err := encodeStrictPayload(event.Data.EventType, event.Data.Payload)
	if err != nil {
		return nil, fmt.Errorf("payload: %w", err)
	}
	if err := validateStrictEventScope(event.Data.EventType, event.Data.Scope, event.Data.Market, event.Data.Payload); err != nil {
		return nil, err
	}
	return strictJSONObject(map[string]json.RawMessage{
		"eventSequence": strictJSONUint64(event.Data.EventSequence),
		"eventType":     strictJSONString(string(event.Data.EventType)),
		"scope":         strictJSONString(string(event.Data.Scope)),
		"market":        strictJSONString(event.Data.Market),
		"timestamp":     strictJSONInt64(event.Data.Timestamp),
		"payload":       payload,
	}), nil
}

func encodeStrictIdempotencyResult(result *IdempotencyResult, key string, command CommandType, walSequence, commandSequence uint64) (json.RawMessage, error) {
	if result.Key != key {
		return nil, fmt.Errorf("%w: idempotency key mismatch", ErrInvalidPayload)
	}
	if result.Scope != command {
		return nil, fmt.Errorf("%w: idempotency scope mismatch", ErrInvalidPayload)
	}
	if !validExecutionStatus(result.ExecutionStatus) {
		return nil, fmt.Errorf("%w: executionStatus %q", ErrInvalidPayload, result.ExecutionStatus)
	}
	if result.OriginalResponseSummary.Outcome == "" {
		return nil, fmt.Errorf("%w: originalResponseSummary.outcome empty", ErrInvalidPayload)
	}
	if result.WALSequence != walSequence {
		return nil, fmt.Errorf("%w: idempotency walSequence mismatch", ErrInvalidPayload)
	}
	if result.EventSequenceStart == 0 {
		return nil, fmt.Errorf("%w: eventSequenceStart must be >=1", ErrInvalidPayload)
	}
	if result.EventSequenceEnd < result.EventSequenceStart {
		return nil, fmt.Errorf("%w: eventSequenceEnd before start", ErrInvalidPayload)
	}
	if result.CommandSequence != commandSequence {
		return nil, fmt.Errorf("%w: idempotency commandSequence mismatch", ErrInvalidPayload)
	}
	if result.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: idempotency createdAt negative", ErrInvalidPayload)
	}
	if result.ExpiresAt != nil {
		return nil, fmt.Errorf("%w: expiresAt must be null", ErrInvalidPayload)
	}
	if result.RetentionPolicy != RetentionPolicyPermanent {
		return nil, fmt.Errorf("%w: retentionPolicy %q", ErrInvalidPayload, result.RetentionPolicy)
	}
	wantKind, ok := resultKindForCommand(command)
	if !ok || result.ResultKind != wantKind {
		return nil, fmt.Errorf("%w: resultKind %q for command %q", ErrInvalidPayload, result.ResultKind, command)
	}
	fields := map[string]json.RawMessage{
		"clientId":        strictJSONString(result.ClientID),
		"key":             strictJSONString(result.Key),
		"scope":           strictJSONString(string(result.Scope)),
		"requestHash":     strictJSONHash32(result.RequestHash),
		"executionStatus": strictJSONString(string(result.ExecutionStatus)),
		"originalResponseSummary": strictJSONObject(map[string]json.RawMessage{
			"httpStatus": strictJSONInt64(int64(result.OriginalResponseSummary.HTTPStatus)),
			"outcome":    strictJSONString(result.OriginalResponseSummary.Outcome),
			"message":    strictJSONString(result.OriginalResponseSummary.Message),
		}),
		"walSequence":        strictJSONUint64(result.WALSequence),
		"eventSequenceStart": strictJSONUint64(result.EventSequenceStart),
		"eventSequenceEnd":   strictJSONUint64(result.EventSequenceEnd),
		"commandSequence":    strictJSONUint64(result.CommandSequence),
		"createdAt":          strictJSONInt64(result.CreatedAt),
		"expiresAt":          json.RawMessage("null"),
		"retentionPolicy":    strictJSONString(result.RetentionPolicy),
		"resultKind":         strictJSONString(string(result.ResultKind)),
	}
	if result.ResultKind == ResultOrder {
		if result.OrderID == nil || *result.OrderID == 0 {
			return nil, fmt.Errorf("%w: orderId must be >=1 for ORDER", ErrInvalidPayload)
		}
		if result.MatchesSummary == nil {
			return nil, fmt.Errorf("%w: matchesSummary missing for ORDER", ErrInvalidPayload)
		}
		if result.ManagementResult != nil {
			return nil, fmt.Errorf("%w: managementResult must be absent for ORDER", ErrInvalidPayload)
		}
		matches, err := encodeStrictMatchesSummary(*result.MatchesSummary)
		if err != nil {
			return nil, err
		}
		fields["orderId"] = strictJSONUint64(*result.OrderID)
		fields["matchesSummary"] = matches
	} else {
		if result.OrderID != nil || result.MatchesSummary != nil {
			return nil, fmt.Errorf("%w: ORDER fields present for %q", ErrInvalidPayload, result.ResultKind)
		}
		if result.ManagementResult == nil {
			return nil, fmt.Errorf("%w: managementResult missing for %q", ErrInvalidPayload, result.ResultKind)
		}
		management, err := encodeStrictManagementResult(result.ResultKind, result.ManagementResult)
		if err != nil {
			return nil, err
		}
		fields["managementResult"] = management
	}
	return strictJSONObject(fields), nil
}

func encodeStrictMatchesSummary(matches []MatchSummary) (json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(matches))
	for i, match := range matches {
		if match.MakerOrderID == 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] makerOrderId must be >=1", ErrInvalidPayload, i)
		}
		if match.Price <= 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] price must be >0", ErrInvalidPayload, i)
		}
		if match.Size <= 0 {
			return nil, fmt.Errorf("%w: matchesSummary[%d] size must be >0", ErrInvalidPayload, i)
		}
		items = append(items, strictJSONObject(map[string]json.RawMessage{
			"makerOrderId": strictJSONUint64(match.MakerOrderID),
			"price":        strictJSONInt64(match.Price),
			"size":         strictJSONInt64(match.Size),
		}))
	}
	return strictJSONArray(items), nil
}

func rejectStrictManagementExtras(allowed map[string]bool, result *ManagementResult) error {
	fields := []struct {
		name string
		set  bool
	}{
		{"accountId", result.AccountID != nil},
		{"accountType", result.AccountType != nil},
		{"previousStatus", result.PreviousStatus != nil},
		{"newStatus", result.NewStatus != nil},
		{"assetId", result.AssetID != nil},
		{"scale", result.Scale != nil},
		{"creditId", result.CreditID != nil},
		{"journalId", result.JournalID != nil},
		{"amount", result.Amount != nil},
		{"controlVersion", result.ControlVersion != nil},
		{"configHash", result.ConfigHash != nil},
		{"fundsModeEnabled", result.FundsModeEnabled != nil},
		{"fundsTradingEnabled", result.FundsTradingEnabled != nil},
	}
	for _, field := range fields {
		if field.set && !allowed[field.name] {
			return fmt.Errorf("%w: managementResult.%s not allowed", ErrInvalidPayload, field.name)
		}
	}
	return nil
}

func encodeStrictManagementResult(kind ResultKind, result *ManagementResult) (json.RawMessage, error) {
	fields := make(map[string]json.RawMessage)
	switch kind {
	case ResultAccountCreated:
		if err := rejectStrictManagementExtras(map[string]bool{"accountId": true, "accountType": true}, result); err != nil {
			return nil, err
		}
		if result.AccountID == nil || *result.AccountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		if result.AccountType == nil || !validAccountType(*result.AccountType) {
			return nil, fmt.Errorf("%w: accountType invalid", ErrInvalidPayload)
		}
		fields["accountId"] = strictJSONUint64(*result.AccountID)
		fields["accountType"] = strictJSONString(string(*result.AccountType))
	case ResultAccountStatusChanged:
		if err := rejectStrictManagementExtras(map[string]bool{"accountId": true, "previousStatus": true, "newStatus": true}, result); err != nil {
			return nil, err
		}
		if result.AccountID == nil || *result.AccountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		if result.PreviousStatus == nil || !validAccountStatus(*result.PreviousStatus) {
			return nil, fmt.Errorf("%w: previousStatus invalid", ErrInvalidPayload)
		}
		if result.NewStatus == nil || !validAccountStatus(*result.NewStatus) {
			return nil, fmt.Errorf("%w: newStatus invalid", ErrInvalidPayload)
		}
		fields["accountId"] = strictJSONUint64(*result.AccountID)
		fields["previousStatus"] = strictJSONString(*result.PreviousStatus)
		fields["newStatus"] = strictJSONString(*result.NewStatus)
	case ResultAssetCreated:
		if err := rejectStrictManagementExtras(map[string]bool{"assetId": true, "scale": true}, result); err != nil {
			return nil, err
		}
		if result.AssetID == nil || !validAssetID(*result.AssetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if result.Scale == nil || *result.Scale > 18 {
			return nil, fmt.Errorf("%w: scale must be 0..18", ErrInvalidPayload)
		}
		fields["assetId"] = strictJSONString(*result.AssetID)
		fields["scale"] = strictJSONUint8(*result.Scale)
	case ResultAssetStatusChanged:
		if err := rejectStrictManagementExtras(map[string]bool{"assetId": true, "previousStatus": true, "newStatus": true}, result); err != nil {
			return nil, err
		}
		if result.AssetID == nil || !validAssetID(*result.AssetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if result.PreviousStatus == nil || !validAssetStatus(*result.PreviousStatus) {
			return nil, fmt.Errorf("%w: previousStatus invalid", ErrInvalidPayload)
		}
		if result.NewStatus == nil || !validAssetStatus(*result.NewStatus) {
			return nil, fmt.Errorf("%w: newStatus invalid", ErrInvalidPayload)
		}
		fields["assetId"] = strictJSONString(*result.AssetID)
		fields["previousStatus"] = strictJSONString(*result.PreviousStatus)
		fields["newStatus"] = strictJSONString(*result.NewStatus)
	case ResultCreditApplied:
		allowed := map[string]bool{
			"creditId": true, "journalId": true, "accountId": true, "assetId": true, "amount": true,
		}
		if err := rejectStrictManagementExtras(allowed, result); err != nil {
			return nil, err
		}
		if result.CreditID == nil || *result.CreditID == 0 {
			return nil, fmt.Errorf("%w: creditId must be >=1", ErrInvalidPayload)
		}
		if result.JournalID == nil || *result.JournalID == 0 {
			return nil, fmt.Errorf("%w: journalId must be >=1", ErrInvalidPayload)
		}
		if result.AccountID == nil || *result.AccountID == 0 {
			return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidPayload)
		}
		if result.AssetID == nil || !validAssetID(*result.AssetID) {
			return nil, fmt.Errorf("%w: assetId invalid", ErrInvalidPayload)
		}
		if result.Amount == nil || *result.Amount <= 0 {
			return nil, fmt.Errorf("%w: amount must be >0", ErrInvalidPayload)
		}
		fields["creditId"] = strictJSONUint64(*result.CreditID)
		fields["journalId"] = strictJSONUint64(*result.JournalID)
		fields["accountId"] = strictJSONUint64(*result.AccountID)
		fields["assetId"] = strictJSONString(*result.AssetID)
		fields["amount"] = strictJSONInt64(*result.Amount)
	case ResultFundsModePrepared, ResultFundsTradingActivated:
		allowed := map[string]bool{
			"controlVersion": true, "configHash": true,
			"fundsModeEnabled": true, "fundsTradingEnabled": true,
		}
		if err := rejectStrictManagementExtras(allowed, result); err != nil {
			return nil, err
		}
		if result.ControlVersion == nil || *result.ControlVersion == 0 {
			return nil, fmt.Errorf("%w: controlVersion must be >=1", ErrInvalidPayload)
		}
		if result.ConfigHash == nil {
			return nil, fmt.Errorf("%w: configHash missing", ErrInvalidPayload)
		}
		if result.FundsModeEnabled == nil || !*result.FundsModeEnabled {
			return nil, fmt.Errorf("%w: fundsModeEnabled must be true", ErrInvalidPayload)
		}
		wantTrading := kind == ResultFundsTradingActivated
		if result.FundsTradingEnabled == nil || *result.FundsTradingEnabled != wantTrading {
			return nil, fmt.Errorf("%w: fundsTradingEnabled invalid", ErrInvalidPayload)
		}
		fields["controlVersion"] = strictJSONUint64(*result.ControlVersion)
		fields["configHash"] = strictJSONHash32(*result.ConfigHash)
		fields["fundsModeEnabled"] = strictJSONBool(*result.FundsModeEnabled)
		fields["fundsTradingEnabled"] = strictJSONBool(*result.FundsTradingEnabled)
	default:
		return nil, fmt.Errorf("%w: resultKind %q", ErrInvalidPayload, kind)
	}
	return strictJSONObject(fields), nil
}

type payloadEvent struct {
	Type domain.EventType `json:"type"`
	Data json.RawMessage  `json:"data"`
}

func encodePayload(batch domain.EventBatch) ([]byte, error) {
	if len(batch.Events) == 0 {
		return nil, fmt.Errorf("%w: empty event batch", ErrInvalidPayload)
	}
	events := make([]payloadEvent, 0, len(batch.Events))
	for i, raw := range batch.Events {
		ev, err := encodeEvent(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: event %d: %v", ErrInvalidPayload, i, err)
		}
		events = append(events, ev)
	}
	p := payloadBatch{
		WALSequence:       batch.WALSequence,
		CommandSequence:   batch.CommandSequence,
		CommandType:       batch.CommandType,
		RequestID:         batch.RequestID,
		IdempotencyKey:    batch.IdempotencyKey,
		Events:            events,
		CreatedAt:         batch.CreatedAt,
		IdempotencyResult: batch.IdempotencyResult,
	}
	payload, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal batch: %v", ErrInvalidPayload, err)
	}
	if len(payload) > MaxPayloadLength {
		return nil, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, len(payload))
	}
	return payload, nil
}

func encodeEvent(raw domain.DomainEvent) (payloadEvent, error) {
	if raw == nil {
		return payloadEvent{}, fmt.Errorf("nil domain event")
	}
	var (
		eventType domain.EventType
		data      []byte
		err       error
	)
	switch e := raw.(type) {
	case *domain.OrderAccepted:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderAccepted")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.OrderRejected:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderRejected")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.OrderOpened:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderOpened")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.TradeExecuted:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil TradeExecuted")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.OrderPartiallyFilled:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderPartiallyFilled")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.OrderFilled:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderFilled")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	case *domain.OrderCanceled:
		if e == nil {
			return payloadEvent{}, fmt.Errorf("nil OrderCanceled")
		}
		eventType = e.EventType()
		data, err = json.Marshal(e)
	default:
		return payloadEvent{}, fmt.Errorf("unsupported domain event %T", raw)
	}
	if err != nil {
		return payloadEvent{}, fmt.Errorf("marshal %s: %w", eventType, err)
	}
	return payloadEvent{Type: eventType, Data: data}, nil
}

func decodePayload(payload []byte) (domain.EventBatch, error) {
	if len(payload) == 0 {
		return domain.EventBatch{}, fmt.Errorf("%w: empty payload", ErrInvalidPayload)
	}
	var p payloadBatch
	if err := json.Unmarshal(payload, &p); err != nil {
		return domain.EventBatch{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	if len(p.Events) == 0 {
		return domain.EventBatch{}, fmt.Errorf("%w: no events", ErrInvalidPayload)
	}
	events := make([]domain.DomainEvent, 0, len(p.Events))
	for i, pe := range p.Events {
		ev, err := decodeEvent(pe)
		if err != nil {
			return domain.EventBatch{}, fmt.Errorf("%w: event %d: %v", ErrInvalidPayload, i, err)
		}
		events = append(events, ev)
	}
	return domain.EventBatch{
		WALSequence:       p.WALSequence,
		CommandSequence:   p.CommandSequence,
		CommandType:       p.CommandType,
		RequestID:         p.RequestID,
		IdempotencyKey:    p.IdempotencyKey,
		Events:            events,
		CreatedAt:         p.CreatedAt,
		IdempotencyResult: p.IdempotencyResult,
	}, nil
}

func decodeEvent(pe payloadEvent) (domain.DomainEvent, error) {
	trimmed := bytes.TrimSpace(pe.Data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, fmt.Errorf("%s: missing event data", pe.Type)
	}
	switch pe.Type {
	case domain.EventTypeOrderAccepted:
		var e domain.OrderAccepted
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeOrderRejected:
		var e domain.OrderRejected
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeOrderOpened:
		var e domain.OrderOpened
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeTradeExecuted:
		var e domain.TradeExecuted
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeOrderPartiallyFilled:
		var e domain.OrderPartiallyFilled
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeOrderFilled:
		var e domain.OrderFilled
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case domain.EventTypeOrderCanceled:
		var e domain.OrderCanceled
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, err
		}
		return &e, nil
	default:
		return nil, fmt.Errorf("unknown event type %q", pe.Type)
	}
}
