package engine

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/cloakscn/crypto-exchange/domain"
)

// Snapshot file format v1 (all integers big-endian):
//
//	offset  size  field
//	0       4     magic ("CXSN")
//	4       1     snapshot format version (1)
//	5       1     domain schema version (1)
//	6       2     flags (reserved, must be 0)
//	8       4     payload length (uint32, <= MaxSnapshotPayloadSize)
//	12      4     crc32 (uint32, IEEE over header bytes [0,12) + payload)
//	16      N     UTF-8 JSON snapshot payload
const (
	SnapshotMagic          = "CXSN"
	SnapshotFormatVersion  = uint8(1)
	SnapshotHeaderSize     = 16
	MaxSnapshotPayloadSize = 64 << 20 // 64 MiB
	MaxSnapshotFileSize    = SnapshotHeaderSize + MaxSnapshotPayloadSize
)

var (
	ErrSnapshotInvalidMagic       = errors.New("snapshot: invalid magic")
	ErrSnapshotUnsupportedVersion = errors.New("snapshot: unsupported snapshot version")
	ErrSnapshotUnsupportedSchema  = errors.New("snapshot: unsupported schema version")
	ErrSnapshotTooLarge           = errors.New("snapshot: file or payload too large")
	ErrSnapshotInvalidLength      = errors.New("snapshot: invalid file length")
	ErrSnapshotCRCMismatch        = errors.New("snapshot: crc32 mismatch")
	ErrSnapshotInvalidPayload     = errors.New("snapshot: invalid payload")
	ErrSnapshotInvalidState       = errors.New("snapshot: invalid state")
	ErrSnapshotWALSequenceAhead   = errors.New("snapshot: WAL sequence ahead of WAL")
)

// SnapshotPathForWAL returns the canonical snapshot file path associated with
// a WAL file path.
func SnapshotPathForWAL(walPath string) string {
	return walPath + ".snapshot"
}

type snapshotPayload struct {
	SnapshotVersion            uint8                        `json:"snapshotVersion"`
	SchemaVersion              uint8                        `json:"schemaVersion"`
	LastAppliedWALSequence     uint64                       `json:"lastAppliedWALSequence"`
	LastAppliedCommandSequence uint64                       `json:"lastAppliedCommandSequence"`
	LastAppliedEventSequence   uint64                       `json:"lastAppliedEventSequence"`
	NextOrderID                uint64                       `json:"nextOrderID"`
	NextTradeID                uint64                       `json:"nextTradeID"`
	LastPlacementSeq           uint64                       `json:"lastPlacementSeq"`
	MarketSpecs                map[string]domain.MarketSpec `json:"marketSpecs"`
	Orders                     []snapshotOrder              `json:"orders"`
	Trades                     []snapshotTrade              `json:"trades"`
	Orderbooks                 []snapshotOrderbook          `json:"orderbooks"`
	IdempotencyIndex           []snapshotIdempotency        `json:"idempotencyIndex"`
}

type snapshotOrder struct {
	OrderID       uint64             `json:"orderId"`
	ClientOrderID string             `json:"clientOrderId"`
	Market        string             `json:"market"`
	Side          domain.Side        `json:"side"`
	OrderType     domain.OrderType   `json:"orderType"`
	Price         domain.PriceTicks  `json:"price"`
	OriginalSize  domain.QtyUnits    `json:"originalSize"`
	RemainingSize domain.QtyUnits    `json:"remainingSize"`
	FilledSize    domain.QtyUnits    `json:"filledSize"`
	CanceledSize  domain.QtyUnits    `json:"canceledSize"`
	Status        domain.OrderStatus `json:"status"`
	Version       uint64             `json:"version"`
	CreatedAt     int64              `json:"createdAt"`
	UpdatedAt     int64              `json:"updatedAt"`
	PlacementSeq  uint64             `json:"placementSeq"`
	LastTradeID   uint64             `json:"lastTradeId"`
	LastEventSeq  uint64             `json:"lastEventSeq"`
}

type snapshotTrade struct {
	TradeID            uint64            `json:"tradeId"`
	Market             string            `json:"market"`
	TakerOrderID       uint64            `json:"takerOrderId"`
	MakerOrderID       uint64            `json:"makerOrderId"`
	Price              domain.PriceTicks `json:"price"`
	Size               domain.QtyUnits   `json:"size"`
	EventSequence      uint64            `json:"eventSequence"`
	Timestamp          int64             `json:"timestamp"`
	TakerSide          domain.Side       `json:"takerSide"`
	MakerSide          domain.Side       `json:"makerSide"`
	TakerVersionBefore uint64            `json:"takerVersionBefore"`
	MakerVersionBefore uint64            `json:"makerVersionBefore"`
	CommandSequence    uint64            `json:"commandSequence"`
}

type snapshotLevel struct {
	Price       domain.PriceTicks `json:"price"`
	TotalVolume domain.QtyUnits   `json:"totalVolume"`
	OrderIDs    []uint64          `json:"orderIds"`
}

type snapshotOrderbook struct {
	Market string          `json:"market"`
	Asks   []snapshotLevel `json:"asks"`
	Bids   []snapshotLevel `json:"bids"`
}

type snapshotIdempotency struct {
	Key    domain.IdempotencyIndexKey `json:"key"`
	Result domain.IdempotencyResult   `json:"result"`
}

type snapshotHooks struct {
	createTemp func(dir, pattern string) (*os.File, error)
	writeFile  func(f *os.File, data []byte) error
	syncFile   func(f *os.File) error
	closeFile  func(f *os.File) error
	rename     func(oldPath, newPath string) error
	syncDir    func(dir string) error
	remove     func(path string) error
}

func writeFull(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if n > 0 {
			data = data[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func defaultSnapshotHooks() snapshotHooks {
	return snapshotHooks{
		createTemp: os.CreateTemp,
		writeFile:  func(f *os.File, data []byte) error { return writeFull(f, data) },
		syncFile:   func(f *os.File) error { return f.Sync() },
		closeFile:  func(f *os.File) error { return f.Close() },
		rename:     os.Rename,
		syncDir: func(dir string) error {
			d, err := os.Open(dir)
			if err != nil {
				return err
			}
			syncErr := d.Sync()
			closeErr := d.Close()
			return errors.Join(syncErr, closeErr)
		},
		remove: os.Remove,
	}
}

// SaveSnapshot atomically saves the currently published StateStore. It does
// not block Engine command processing; it captures the immutable published
// state pointer and writes the snapshot outside the Engine goroutine.
func (e *Engine) SaveSnapshot() error {
	// Serialize the entire capture-and-write operation so two concurrent saves
	// cannot have an older captured state overwrite a newer snapshot.
	e.snapshotMu.Lock()
	defer e.snapshotMu.Unlock()
	e.mu.RLock()
	closed := e.closed
	e.mu.RUnlock()
	if closed {
		return ErrEngineClosed
	}
	state := e.state.Load()
	if state == nil {
		return fmt.Errorf("%w: nil published state", ErrInternalState)
	}
	hooks := e.snapshotHooks
	if err := saveSnapshotFile(e.snapshotPath, state, hooks); err != nil {
		return fmt.Errorf("engine: save snapshot: %w", err)
	}
	return nil
}

// SnapshotPath returns the snapshot file path used by this Engine.
func (e *Engine) SnapshotPath() string {
	return e.snapshotPath
}

func encodeSnapshotPayload(state *domain.StateStore) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("%w: nil state", ErrSnapshotInvalidState)
	}
	if err := state.ValidateInvariants(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSnapshotInvalidState, err)
	}

	p := snapshotPayload{
		SnapshotVersion:            SnapshotFormatVersion,
		SchemaVersion:              domain.SchemaVersionV1,
		LastAppliedWALSequence:     state.LastAppliedWALSequence,
		LastAppliedCommandSequence: state.LastAppliedCommandSequence,
		LastAppliedEventSequence:   state.LastAppliedEventSeq,
		NextOrderID:                state.NextOrderID,
		NextTradeID:                state.NextTradeID,
		LastPlacementSeq:           state.LastPlacementSeq,
		MarketSpecs:                make(map[string]domain.MarketSpec, len(state.MarketSpecs)),
	}
	for market, spec := range state.MarketSpecs {
		p.MarketSpecs[market] = spec
	}

	orderIDs := make([]uint64, 0, len(state.Orders))
	for id := range state.Orders {
		orderIDs = append(orderIDs, id)
	}
	sort.Slice(orderIDs, func(i, j int) bool { return orderIDs[i] < orderIDs[j] })
	p.Orders = make([]snapshotOrder, 0, len(orderIDs))
	for _, id := range orderIDs {
		order := state.Orders[id]
		if order == nil {
			return nil, fmt.Errorf("%w: nil order %d", ErrSnapshotInvalidState, id)
		}
		p.Orders = append(p.Orders, snapshotOrder{
			OrderID:       order.OrderID,
			ClientOrderID: order.ClientOrderID,
			Market:        order.Market,
			Side:          order.Side,
			OrderType:     order.OrderType,
			Price:         order.Price,
			OriginalSize:  order.OriginalSize,
			RemainingSize: order.RemainingSize,
			FilledSize:    order.FilledSize,
			CanceledSize:  order.CanceledSize,
			Status:        order.Status,
			Version:       order.Version,
			CreatedAt:     order.CreatedAt,
			UpdatedAt:     order.UpdatedAt,
			PlacementSeq:  order.PlacementSeq,
			LastTradeID:   order.LastTradeID,
			LastEventSeq:  order.LastEventSeq,
		})
	}

	tradeIDs := make([]uint64, 0, len(state.Trades))
	for id := range state.Trades {
		tradeIDs = append(tradeIDs, id)
	}
	sort.Slice(tradeIDs, func(i, j int) bool { return tradeIDs[i] < tradeIDs[j] })
	p.Trades = make([]snapshotTrade, 0, len(tradeIDs))
	for _, id := range tradeIDs {
		trade := state.Trades[id]
		if trade == nil {
			return nil, fmt.Errorf("%w: nil trade %d", ErrSnapshotInvalidState, id)
		}
		p.Trades = append(p.Trades, snapshotTrade{
			TradeID:            trade.TradeID,
			Market:             trade.Market,
			TakerOrderID:       trade.TakerOrderID,
			MakerOrderID:       trade.MakerOrderID,
			Price:              trade.Price,
			Size:               trade.Size,
			EventSequence:      trade.EventSequence,
			Timestamp:          trade.Timestamp,
			TakerSide:          trade.TakerSide,
			MakerSide:          trade.MakerSide,
			TakerVersionBefore: trade.TakerVersionBefore,
			MakerVersionBefore: trade.MakerVersionBefore,
			CommandSequence:    trade.CommandSequence,
		})
	}

	markets := make([]string, 0, len(state.Orderbooks))
	for market := range state.Orderbooks {
		markets = append(markets, market)
	}
	sort.Strings(markets)
	p.Orderbooks = make([]snapshotOrderbook, 0, len(markets))
	for _, market := range markets {
		book := state.Orderbooks[market]
		if book == nil {
			return nil, fmt.Errorf("%w: nil orderbook %s", ErrSnapshotInvalidState, market)
		}
		sb := snapshotOrderbook{
			Market: market,
			Asks:   make([]snapshotLevel, 0, len(book.Asks)),
			Bids:   make([]snapshotLevel, 0, len(book.Bids)),
		}
		for _, sideLevels := range []struct {
			side   domain.Side
			limits []*domain.Limit
			dst    *[]snapshotLevel
		}{
			{domain.SideAsk, book.Asks, &sb.Asks},
			{domain.SideBid, book.Bids, &sb.Bids},
		} {
			for _, limit := range sideLevels.limits {
				if limit == nil {
					return nil, fmt.Errorf("%w: nil limit in %s", ErrSnapshotInvalidState, market)
				}
				level := snapshotLevel{
					Price:       limit.Price,
					TotalVolume: limit.TotalVolume,
					OrderIDs:    make([]uint64, 0, len(limit.Orders)),
				}
				for _, order := range limit.Orders {
					if order == nil {
						return nil, fmt.Errorf("%w: nil order pointer in %s limit", ErrSnapshotInvalidState, market)
					}
					level.OrderIDs = append(level.OrderIDs, order.OrderID)
				}
				*sideLevels.dst = append(*sideLevels.dst, level)
			}
		}
		p.Orderbooks = append(p.Orderbooks, sb)
	}

	type idemKey struct {
		clientID string
		scope    domain.IdempotencyScope
		key      string
	}
	keys := make([]idemKey, 0, len(state.IdempotencyIndex))
	for key := range state.IdempotencyIndex {
		keys = append(keys, idemKey{key.ClientID, key.Scope, key.Key})
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].clientID != keys[j].clientID {
			return keys[i].clientID < keys[j].clientID
		}
		if keys[i].scope != keys[j].scope {
			return keys[i].scope < keys[j].scope
		}
		return keys[i].key < keys[j].key
	})
	p.IdempotencyIndex = make([]snapshotIdempotency, 0, len(keys))
	for _, k := range keys {
		key := domain.IdempotencyIndexKey{ClientID: k.clientID, Scope: k.scope, Key: k.key}
		res, ok := state.IdempotencyIndex[key]
		if !ok {
			return nil, fmt.Errorf("%w: missing idempotency entry", ErrSnapshotInvalidState)
		}
		p.IdempotencyIndex = append(p.IdempotencyIndex, snapshotIdempotency{Key: key, Result: res})
	}

	payload, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal: %v", ErrSnapshotInvalidPayload, err)
	}
	if len(payload) > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload %d bytes", ErrSnapshotTooLarge, len(payload))
	}
	return payload, nil
}

func buildSnapshotRecord(payload []byte) ([]byte, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("%w: empty payload", ErrSnapshotInvalidPayload)
	}
	if len(payload) > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload %d bytes", ErrSnapshotTooLarge, len(payload))
	}
	record := make([]byte, SnapshotHeaderSize+len(payload))
	copy(record[0:4], SnapshotMagic)
	record[4] = SnapshotFormatVersion
	record[5] = domain.SchemaVersionV1
	binary.BigEndian.PutUint16(record[6:8], 0)
	binary.BigEndian.PutUint32(record[8:12], uint32(len(payload)))
	copy(record[SnapshotHeaderSize:], payload)
	h := crc32.NewIEEE()
	_, _ = h.Write(record[:12])
	_, _ = h.Write(payload)
	binary.BigEndian.PutUint32(record[12:16], h.Sum32())
	return record, nil
}

func saveSnapshotFile(path string, state *domain.StateStore, hooks snapshotHooks) error {
	if path == "" {
		return errors.New("snapshot path is empty")
	}
	payload, err := encodeSnapshotPayload(state)
	if err != nil {
		return err
	}
	record, err := buildSnapshotRecord(payload)
	if err != nil {
		return err
	}
	if hooks.createTemp == nil || hooks.writeFile == nil || hooks.syncFile == nil ||
		hooks.closeFile == nil || hooks.rename == nil || hooks.syncDir == nil {
		return errors.New("snapshot hooks incomplete")
	}
	dir := filepath.Dir(path)
	tmpFile, err := hooks.createTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary snapshot: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTemp := func() {
		if hooks.remove != nil {
			_ = hooks.remove(tmpPath)
		}
	}
	if err := hooks.writeFile(tmpFile, record); err != nil {
		_ = hooks.closeFile(tmpFile)
		cleanupTemp()
		return fmt.Errorf("write temporary snapshot: %w", err)
	}
	if err := hooks.syncFile(tmpFile); err != nil {
		_ = hooks.closeFile(tmpFile)
		cleanupTemp()
		return fmt.Errorf("fsync temporary snapshot: %w", err)
	}
	if err := hooks.closeFile(tmpFile); err != nil {
		cleanupTemp()
		return fmt.Errorf("close temporary snapshot: %w", err)
	}
	if err := hooks.rename(tmpPath, path); err != nil {
		cleanupTemp()
		return fmt.Errorf("rename temporary snapshot: %w", err)
	}
	if err := hooks.syncDir(dir); err != nil {
		return fmt.Errorf("fsync snapshot directory: %w", err)
	}
	return nil
}

func loadSnapshot(path string) (*domain.StateStore, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("snapshot: stat: %w", err)
	}
	if info.Size() > MaxSnapshotFileSize {
		return nil, fmt.Errorf("%w: file size %d exceeds max %d", ErrSnapshotTooLarge, info.Size(), MaxSnapshotFileSize)
	}
	if info.Size() < SnapshotHeaderSize {
		return nil, fmt.Errorf("%w: file size %d < header %d", ErrSnapshotInvalidLength, info.Size(), SnapshotHeaderSize)
	}
	header := make([]byte, SnapshotHeaderSize)
	if _, err := io.ReadFull(f, header); err != nil {
		return nil, fmt.Errorf("snapshot: read header: %w", err)
	}
	if string(header[0:4]) != SnapshotMagic {
		return nil, fmt.Errorf("%w: %q", ErrSnapshotInvalidMagic, header[0:4])
	}
	if header[4] != SnapshotFormatVersion {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedVersion, header[4])
	}
	if header[5] != domain.SchemaVersionV1 {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedSchema, header[5])
	}
	if flags := binary.BigEndian.Uint16(header[6:8]); flags != 0 {
		return nil, fmt.Errorf("%w: reserved flags 0x%04x", ErrSnapshotInvalidLength, flags)
	}
	payloadLen := binary.BigEndian.Uint32(header[8:12])
	if payloadLen > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload length %d exceeds max %d", ErrSnapshotTooLarge, payloadLen, MaxSnapshotPayloadSize)
	}
	expectedSize := int64(SnapshotHeaderSize) + int64(payloadLen)
	if info.Size() != expectedSize {
		return nil, fmt.Errorf("%w: file size %d != expected %d", ErrSnapshotInvalidLength, info.Size(), expectedSize)
	}
	payload := make([]byte, payloadLen)
	if _, err := io.ReadFull(f, payload); err != nil {
		return nil, fmt.Errorf("snapshot: read payload: %w", err)
	}
	h := crc32.NewIEEE()
	_, _ = h.Write(header[:12])
	_, _ = h.Write(payload)
	if got, want := binary.BigEndian.Uint32(header[12:16]), h.Sum32(); got != want {
		return nil, fmt.Errorf("%w: got 0x%08x want 0x%08x", ErrSnapshotCRCMismatch, got, want)
	}
	return decodeSnapshotPayload(payload)
}

func decodeSnapshotPayload(payload []byte) (*domain.StateStore, error) {
	var p snapshotPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
	}
	if p.SnapshotVersion != SnapshotFormatVersion {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedVersion, p.SnapshotVersion)
	}
	if p.SchemaVersion != domain.SchemaVersionV1 {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedSchema, p.SchemaVersion)
	}
	if p.MarketSpecs == nil {
		return nil, fmt.Errorf("%w: missing market specs", ErrSnapshotInvalidPayload)
	}

	orders := make(map[uint64]*domain.Order, len(p.Orders))
	for _, so := range p.Orders {
		if so.OrderID == 0 {
			return nil, fmt.Errorf("%w: zero order id", ErrSnapshotInvalidPayload)
		}
		if _, exists := orders[so.OrderID]; exists {
			return nil, fmt.Errorf("%w: duplicate order id %d", ErrSnapshotInvalidPayload, so.OrderID)
		}
		orders[so.OrderID] = &domain.Order{
			OrderID:       so.OrderID,
			ClientOrderID: so.ClientOrderID,
			Market:        so.Market,
			Side:          so.Side,
			OrderType:     so.OrderType,
			Price:         so.Price,
			OriginalSize:  so.OriginalSize,
			RemainingSize: so.RemainingSize,
			FilledSize:    so.FilledSize,
			CanceledSize:  so.CanceledSize,
			Status:        so.Status,
			Version:       so.Version,
			CreatedAt:     so.CreatedAt,
			UpdatedAt:     so.UpdatedAt,
			PlacementSeq:  so.PlacementSeq,
			LastTradeID:   so.LastTradeID,
			LastEventSeq:  so.LastEventSeq,
		}
	}

	trades := make(map[uint64]*domain.Trade, len(p.Trades))
	for _, st := range p.Trades {
		if st.TradeID == 0 {
			return nil, fmt.Errorf("%w: zero trade id", ErrSnapshotInvalidPayload)
		}
		if _, exists := trades[st.TradeID]; exists {
			return nil, fmt.Errorf("%w: duplicate trade id %d", ErrSnapshotInvalidPayload, st.TradeID)
		}
		trades[st.TradeID] = &domain.Trade{
			TradeID:            st.TradeID,
			Market:             st.Market,
			TakerOrderID:       st.TakerOrderID,
			MakerOrderID:       st.MakerOrderID,
			Price:              st.Price,
			Size:               st.Size,
			EventSequence:      st.EventSequence,
			Timestamp:          st.Timestamp,
			TakerSide:          st.TakerSide,
			MakerSide:          st.MakerSide,
			TakerVersionBefore: st.TakerVersionBefore,
			MakerVersionBefore: st.MakerVersionBefore,
			CommandSequence:    st.CommandSequence,
		}
	}

	books := make(map[string]*domain.Orderbook, len(p.Orderbooks))
	for _, sb := range p.Orderbooks {
		if sb.Market == "" {
			return nil, fmt.Errorf("%w: empty orderbook market", ErrSnapshotInvalidPayload)
		}
		if _, exists := books[sb.Market]; exists {
			return nil, fmt.Errorf("%w: duplicate orderbook %q", ErrSnapshotInvalidPayload, sb.Market)
		}
		book := &domain.Orderbook{
			Market:    sb.Market,
			Asks:      make([]*domain.Limit, 0, len(sb.Asks)),
			Bids:      make([]*domain.Limit, 0, len(sb.Bids)),
			AskLimits: make(map[domain.PriceTicks]*domain.Limit, len(sb.Asks)),
			BidLimits: make(map[domain.PriceTicks]*domain.Limit, len(sb.Bids)),
		}
		for _, sideLevels := range []struct {
			side   domain.Side
			levels []snapshotLevel
			dst    *[]*domain.Limit
			index  map[domain.PriceTicks]*domain.Limit
		}{
			{domain.SideAsk, sb.Asks, &book.Asks, book.AskLimits},
			{domain.SideBid, sb.Bids, &book.Bids, book.BidLimits},
		} {
			for _, sl := range sideLevels.levels {
				if _, exists := sideLevels.index[sl.Price]; exists {
					return nil, fmt.Errorf("%w: duplicate price level %d in %s", ErrSnapshotInvalidPayload, sl.Price, sb.Market)
				}
				limit := &domain.Limit{
					Price:       sl.Price,
					Side:        sideLevels.side,
					Orders:      make([]*domain.Order, 0, len(sl.OrderIDs)),
					TotalVolume: sl.TotalVolume,
				}
				for _, orderID := range sl.OrderIDs {
					order, ok := orders[orderID]
					if !ok {
						return nil, fmt.Errorf("%w: book %s references missing order %d",
							ErrSnapshotInvalidPayload, sb.Market, orderID)
					}
					if order.Limit != nil {
						return nil, fmt.Errorf("%w: order %d referenced by multiple levels", ErrSnapshotInvalidPayload, orderID)
					}
					order.Limit = limit
					limit.Orders = append(limit.Orders, order)
				}
				*sideLevels.dst = append(*sideLevels.dst, limit)
				sideLevels.index[sl.Price] = limit
			}
		}
		books[sb.Market] = book
	}

	idempotency := make(map[domain.IdempotencyIndexKey]domain.IdempotencyResult, len(p.IdempotencyIndex))
	for _, entry := range p.IdempotencyIndex {
		if entry.Key.Key == "" {
			return nil, fmt.Errorf("%w: empty idempotency key", ErrSnapshotInvalidPayload)
		}
		if _, exists := idempotency[entry.Key]; exists {
			return nil, fmt.Errorf("%w: duplicate idempotency key %+v", ErrSnapshotInvalidPayload, entry.Key)
		}
		idempotency[entry.Key] = entry.Result
	}

	state := &domain.StateStore{
		MarketSpecs:                p.MarketSpecs,
		Orderbooks:                 books,
		Orders:                     orders,
		Trades:                     trades,
		IdempotencyIndex:           idempotency,
		LastAppliedEventSeq:        p.LastAppliedEventSequence,
		LastAppliedWALSequence:     p.LastAppliedWALSequence,
		LastAppliedCommandSequence: p.LastAppliedCommandSequence,
		NextOrderID:                p.NextOrderID,
		NextTradeID:                p.NextTradeID,
		LastPlacementSeq:           p.LastPlacementSeq,
	}
	if err := state.ValidateInvariants(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSnapshotInvalidState, err)
	}
	return state, nil
}
