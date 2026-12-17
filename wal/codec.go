package wal

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"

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
	SchemaVersion     uint8                     `json:"schemaVersion"`
	WALSequence       uint64                    `json:"walSequence"`
	CommandSequence   uint64                    `json:"commandSequence"`
	CommandType       string                    `json:"commandType"`
	RequestID         string                    `json:"requestId"`
	IdempotencyKey    string                    `json:"idempotencyKey"`
	Events            []payloadEvent            `json:"events"`
	CreatedAt         int64                     `json:"createdAt"`
	IdempotencyResult *domain.IdempotencyResult `json:"idempotencyResult"`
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
		SchemaVersion:     batch.SchemaVersion,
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
		SchemaVersion:     p.SchemaVersion,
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
