package ledger

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/cloakscn/crypto-exchange/wal"
)

const (
	SnapshotMagic          = "CXS3"
	SnapshotFormatVersion  = uint8(1)
	SnapshotRecordType     = uint8(1)
	SnapshotHeaderSize     = 16
	MaxSnapshotPayloadSize = 64 << 20
	MaxSnapshotFileSize    = SnapshotHeaderSize + MaxSnapshotPayloadSize
)

var (
	ErrSnapshotInvalidMagic       = errors.New("ledger snapshot: invalid magic")
	ErrSnapshotUnsupportedVersion = errors.New("ledger snapshot: unsupported version")
	ErrSnapshotUnsupportedType    = errors.New("ledger snapshot: unsupported record type")
	ErrSnapshotInvalidFlags       = errors.New("ledger snapshot: non-zero flags")
	ErrSnapshotInvalidLength      = errors.New("ledger snapshot: invalid length")
	ErrSnapshotTooLarge           = errors.New("ledger snapshot: too large")
	ErrSnapshotCRCMismatch        = errors.New("ledger snapshot: crc32 mismatch")
	ErrSnapshotInvalidPayload     = errors.New("ledger snapshot: invalid payload")
	ErrSnapshotInvalidState       = errors.New("ledger snapshot: invalid state")
	ErrSnapshotLegacyFormat       = errors.New("ledger snapshot: legacy CXSN format is not supported")
	ErrSnapshotInvalidConfig      = errors.New("ledger snapshot: invalid or missing startup configuration")
	// ErrSnapshotDirSyncUncertain is returned when a snapshot has been renamed
	// into place but opening, syncing or closing its directory failed. The new
	// snapshot file is left in place and SaveSnapshotFile does not report
	// success; after a crash the visibility of the new or old file is UNKNOWN
	// (filesystem dependent). The underlying OS error is preserved in the error
	// chain and callers can detect this sentinel with errors.Is.
	ErrSnapshotDirSyncUncertain = errors.New("ledger snapshot: directory sync failed; persisted snapshot visibility uncertain")
)

type snapshotPayloadDTO struct {
	SnapshotWALSequence uint64     `json:"snapshotWalSequence"`
	Genesis             genesisDTO `json:"genesis"`
	State               stateDTO   `json:"state"`
}

type genesisDTO struct {
	Markets               []marketDTO `json:"markets"`
	MarketsConfigHash     [32]byte    `json:"marketsConfigHash"`
	MaxIdempotencyEntries uint64      `json:"maxIdempotencyEntries"`
}

type marketDTO struct {
	Market       string   `json:"market"`
	BaseAssetID  string   `json:"baseAssetId"`
	QuoteAssetID string   `json:"quoteAssetId"`
	PriceScale   int64    `json:"priceScale"`
	QtyScale     int64    `json:"qtyScale"`
	TickSize     int64    `json:"tickSize"`
	LotSize      int64    `json:"lotSize"`
	ConfigHash   [32]byte `json:"configHash"`
}

type stateDTO struct {
	Accounts                []accountDTO                `json:"accounts"`
	Assets                  []assetDTO                  `json:"assets"`
	Balances                []balanceDTO                `json:"balances"`
	SystemBalances          []systemBalanceDTO          `json:"systemBalances"`
	Journals                []journalDTO                `json:"journals"`
	JournalSources          []journalSourceDTO          `json:"journalSources"`
	Credits                 []creditDTO                 `json:"credits"`
	Reservations            []reservationDTO            `json:"reservations"`
	ReservationEntries      []reservationEntryDTO       `json:"reservationEntries"`
	ReservationEntrySources []reservationEntrySourceDTO `json:"reservationEntrySources"`
	Orders                  []orderDTO                  `json:"orders"`
	Trades                  []tradeDTO                  `json:"trades"`
	Orderbooks              []orderbookDTO              `json:"orderbooks"`
	LastPlacementSeq        uint64                      `json:"lastPlacementSeq"`
	IdempotencyIndex        []idempotencyEntryDTO       `json:"idempotencyIndex"`
	Control                 controlDTO                  `json:"control"`
	Cursors                 cursorsDTO                  `json:"cursors"`
}

type accountDTO struct {
	AccountID            uint64            `json:"accountId"`
	Type                 wal.AccountType   `json:"type"`
	Status               wal.AccountStatus `json:"status"`
	Sequence             uint64            `json:"sequence"`
	CreatedEventSequence uint64            `json:"createdEventSequence"`
}

type assetDTO struct {
	AssetID              string          `json:"assetId"`
	Scale                uint8           `json:"scale"`
	Status               wal.AssetStatus `json:"status"`
	CreatedEventSequence uint64          `json:"createdEventSequence"`
}

type balanceDTO struct {
	AccountID uint64 `json:"accountId"`
	AssetID   string `json:"assetId"`
	Available int64  `json:"available"`
	Reserved  int64  `json:"reserved"`
}

type systemBalanceDTO struct {
	AccountID         uint64                `json:"accountId"`
	AssetID           string                `json:"assetId"`
	LedgerAccountCode wal.LedgerAccountCode `json:"ledgerAccountCode"`
	DebitTotal        int64                 `json:"debitTotal"`
	CreditTotal       int64                 `json:"creditTotal"`
}

type postingDTO struct {
	AccountID         uint64                `json:"accountId"`
	LedgerAccountCode wal.LedgerAccountCode `json:"ledgerAccountCode"`
	AssetID           string                `json:"assetId"`
	Direction         wal.Direction         `json:"direction"`
	Amount            int64                 `json:"amount"`
}

type journalDTO struct {
	JournalID       uint64                `json:"journalId"`
	SourceType      wal.JournalSourceType `json:"sourceType"`
	SourceID        uint64                `json:"sourceId"`
	SourceOrdinal   uint32                `json:"sourceOrdinal"`
	AssetID         string                `json:"assetId"`
	ReservationID   uint64                `json:"reservationId"`
	Postings        []postingDTO          `json:"postings"`
	EventSequence   uint64                `json:"eventSequence"`
	CommandSequence uint64                `json:"commandSequence"`
}

type journalSourceDTO struct {
	SourceType    wal.JournalSourceType `json:"sourceType"`
	SourceID      uint64                `json:"sourceId"`
	SourceOrdinal uint32                `json:"sourceOrdinal"`
	JournalID     uint64                `json:"journalId"`
}

type creditDTO struct {
	CreditID      uint64                `json:"creditId"`
	AccountID     uint64                `json:"accountId"`
	AssetID       string                `json:"assetId"`
	Amount        int64                 `json:"amount"`
	JournalID     uint64                `json:"journalId"`
	SourceType    wal.JournalSourceType `json:"sourceType"`
	SourceID      uint64                `json:"sourceId"`
	SourceOrdinal uint32                `json:"sourceOrdinal"`
	RequestID     string                `json:"requestId"`
	EventSequence uint64                `json:"eventSequence"`
}

type reservationDTO struct {
	ReservationID   uint64                `json:"reservationId"`
	AccountID       uint64                `json:"accountId"`
	OrderID         uint64                `json:"orderId"`
	AssetID         string                `json:"assetId"`
	InitialAmount   int64                 `json:"initialAmount"`
	RemainingAmount int64                 `json:"remainingAmount"`
	ConsumedAmount  int64                 `json:"consumedAmount"`
	ReleasedAmount  int64                 `json:"releasedAmount"`
	Version         uint64                `json:"version"`
	Status          wal.ReservationStatus `json:"status"`
}

type reservationEntryDTO struct {
	ReservationID   uint64                    `json:"reservationId"`
	EventSequence   uint64                    `json:"eventSequence"`
	CommandSequence uint64                    `json:"commandSequence"`
	SourceType      wal.ReservationSourceType `json:"sourceType"`
	SourceID        uint64                    `json:"sourceId"`
	SourceOrdinal   uint32                    `json:"sourceOrdinal"`
	MutationType    MutationType              `json:"mutationType"`
	Reason          wal.ReservationReason     `json:"reason"`
	Amount          int64                     `json:"amount"`
	RemainingBefore int64                     `json:"remainingBefore"`
	RemainingAfter  int64                     `json:"remainingAfter"`
	JournalID       uint64                    `json:"journalId"`
}

type reservationEntrySourceDTO struct {
	ReservationID      uint64                    `json:"reservationId"`
	SourceType         wal.ReservationSourceType `json:"sourceType"`
	SourceID           uint64                    `json:"sourceId"`
	SourceOrdinal      uint32                    `json:"sourceOrdinal"`
	EntryEventSequence uint64                    `json:"entryEventSequence"`
}

type orderDTO struct {
	OrderID       uint64        `json:"orderId"`
	ClientOrderID string        `json:"clientOrderId"`
	Market        string        `json:"market"`
	AccountID     uint64        `json:"accountId"`
	ReservationID uint64        `json:"reservationId"`
	Side          wal.Side      `json:"side"`
	OrderType     wal.OrderType `json:"orderType"`
	Price         int64         `json:"price"`
	OriginalSize  int64         `json:"originalSize"`
	RemainingSize int64         `json:"remainingSize"`
	FilledSize    int64         `json:"filledSize"`
	CanceledSize  int64         `json:"canceledSize"`
	Status        OrderStatus   `json:"status"`
	Version       uint64        `json:"version"`
	PlacementSeq  uint64        `json:"placementSeq"`
	LastTradeID   uint64        `json:"lastTradeId"`
	LastEventSeq  uint64        `json:"lastEventSeq"`
}

type tradeSettlementDTO struct {
	TradeID             uint64 `json:"tradeId"`
	SettlementGroupID   uint64 `json:"settlementGroupId"`
	BuyerAccountID      uint64 `json:"buyerAccountId"`
	SellerAccountID     uint64 `json:"sellerAccountId"`
	BuyerReservationID  uint64 `json:"buyerReservationId"`
	SellerReservationID uint64 `json:"sellerReservationId"`
	BaseAssetID         string `json:"baseAssetId"`
	QuoteAssetID        string `json:"quoteAssetId"`
	BaseAmount          int64  `json:"baseAmount"`
	QuoteAmount         int64  `json:"quoteAmount"`
	BuyerConsumedQuote  int64  `json:"buyerConsumedQuote"`
	BuyerReleasedQuote  int64  `json:"buyerReleasedQuote"`
	SellerConsumedBase  int64  `json:"sellerConsumedBase"`
	SellerBaseReleased  int64  `json:"sellerBaseReleased"`
	QuoteJournalID      uint64 `json:"quoteJournalId"`
	BaseJournalID       uint64 `json:"baseJournalId"`
}

type tradeDTO struct {
	TradeID              uint64             `json:"tradeId"`
	Market               string             `json:"market"`
	TakerOrderID         uint64             `json:"takerOrderId"`
	MakerOrderID         uint64             `json:"makerOrderId"`
	Price                int64              `json:"price"`
	Quantity             int64              `json:"quantity"`
	TakerSide            wal.Side           `json:"takerSide"`
	MakerSide            wal.Side           `json:"makerSide"`
	EventSequence        uint64             `json:"eventSequence"`
	CommandSequence      uint64             `json:"commandSequence"`
	TakerRemainingBefore int64              `json:"takerRemainingBefore"`
	TakerRemainingAfter  int64              `json:"takerRemainingAfter"`
	MakerRemainingBefore int64              `json:"makerRemainingBefore"`
	MakerRemainingAfter  int64              `json:"makerRemainingAfter"`
	Settlement           tradeSettlementDTO `json:"settlement"`
}

type priceLevelDTO struct {
	Price       int64    `json:"price"`
	TotalVolume int64    `json:"totalVolume"`
	OrderIDs    []uint64 `json:"orderIds"`
}

type orderbookDTO struct {
	Market string          `json:"market"`
	Bids   []priceLevelDTO `json:"bids"`
	Asks   []priceLevelDTO `json:"asks"`
}

type idempotencyEntryDTO struct {
	ClientID    string                `json:"clientId"`
	Scope       wal.CommandType       `json:"scope"`
	Key         string                `json:"key"`
	RequestHash [32]byte              `json:"requestHash"`
	Result      wal.IdempotencyResult `json:"result"`
}

type controlDTO struct {
	ControlVersion      uint64   `json:"controlVersion"`
	FundsModeEnabled    bool     `json:"fundsModeEnabled"`
	FundsTradingEnabled bool     `json:"fundsTradingEnabled"`
	ConfigHash          [32]byte `json:"configHash"`
}

type cursorsDTO struct {
	LastAppliedWALSequence     uint64 `json:"lastAppliedWALSequence"`
	LastAppliedEventSequence   uint64 `json:"lastAppliedEventSequence"`
	LastAppliedCommandSequence uint64 `json:"lastAppliedCommandSequence"`
	NextOrderID                uint64 `json:"nextOrderId"`
	NextTradeID                uint64 `json:"nextTradeId"`
	NextReservationID          uint64 `json:"nextReservationId"`
	NextJournalID              uint64 `json:"nextJournalId"`
	NextCreditID               uint64 `json:"nextCreditId"`
}

func sortedMarketBindings(markets map[string]MarketBinding) []MarketBinding {
	names := make([]string, 0, len(markets))
	for name := range markets {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]MarketBinding, 0, len(names))
	for _, name := range names {
		out = append(out, markets[name])
	}
	return out
}

// EncodeSnapshotPayload encodes a full StateStore snapshot payload in the
// deterministic CXS3 JSON schema. It validates state invariants before encoding.
func EncodeSnapshotPayload(state *StateStore) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("%w: nil state", ErrSnapshotInvalidState)
	}
	if err := state.validateInvariants(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
	}
	if err := state.Cursors.ValidateState(state); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
	}
	if state.Cursors.LastAppliedWALSequence == 0 {
		return nil, fmt.Errorf("%w: snapshotWALSequence must be >=1", ErrSnapshotInvalidState)
	}
	if len(state.Markets) == 0 {
		return nil, fmt.Errorf("%w: snapshot requires at least one market", ErrSnapshotInvalidState)
	}
	markets := sortedMarketBindings(state.Markets)
	marketDTOs := make([]marketDTO, 0, len(markets))
	marketMap := make(map[string]MarketBinding, len(markets))
	for _, binding := range markets {
		if err := validateMarketBindingStructure(binding); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
		}
		hash := binding.ConfigHash()
		marketDTOs = append(marketDTOs, marketDTO{
			Market: binding.Market, BaseAssetID: binding.BaseAssetID, QuoteAssetID: binding.QuoteAssetID,
			PriceScale: binding.PriceScale, QtyScale: binding.QtyScale, TickSize: binding.TickSize,
			LotSize: binding.LotSize, ConfigHash: hash,
		})
		marketMap[binding.Market] = binding
	}
	marketsHash := MarketsConfigHash(marketMap)
	if marketsHash != state.Control.ConfigHash {
		return nil, fmt.Errorf("%w: control config hash mismatch", ErrSnapshotInvalidState)
	}
	if state.MaxIdempotencyEntries == 0 {
		return nil, fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrSnapshotInvalidState)
	}

	sd := stateDTO{
		Accounts:                make([]accountDTO, 0, len(state.Accounts)),
		Assets:                  make([]assetDTO, 0, len(state.Assets)),
		Balances:                make([]balanceDTO, 0, len(state.Balances)),
		SystemBalances:          make([]systemBalanceDTO, 0, len(state.SystemBalances)),
		Journals:                make([]journalDTO, 0, len(state.Journals)),
		JournalSources:          make([]journalSourceDTO, 0, len(state.JournalSources)),
		Credits:                 make([]creditDTO, 0, len(state.Credits)),
		Reservations:            make([]reservationDTO, 0, len(state.Reservations)),
		ReservationEntries:      make([]reservationEntryDTO, 0, len(state.ReservationEntries)),
		ReservationEntrySources: make([]reservationEntrySourceDTO, 0, len(state.ReservationEntrySources)),
		Orders:                  make([]orderDTO, 0, len(state.Orders)),
		Trades:                  make([]tradeDTO, 0, len(state.Trades)),
		Orderbooks:              make([]orderbookDTO, 0, len(state.Orderbooks)),
		LastPlacementSeq:        state.LastPlacementSeq,
		IdempotencyIndex:        make([]idempotencyEntryDTO, 0, len(state.IdempotencyIndex)),
		Control: controlDTO{
			ControlVersion:      state.Control.ControlVersion,
			FundsModeEnabled:    state.Control.FundsModeEnabled,
			FundsTradingEnabled: state.Control.FundsTradingEnabled,
			ConfigHash:          state.Control.ConfigHash,
		},
		Cursors: cursorsDTO{
			LastAppliedWALSequence:     state.Cursors.LastAppliedWALSequence,
			LastAppliedEventSequence:   state.Cursors.LastAppliedEventSequence,
			LastAppliedCommandSequence: state.Cursors.LastAppliedCommandSequence,
			NextOrderID:                state.Cursors.NextOrderID,
			NextTradeID:                state.Cursors.NextTradeID,
			NextReservationID:          state.Cursors.NextReservationID,
			NextJournalID:              state.Cursors.NextJournalID,
			NextCreditID:               state.Cursors.NextCreditID,
		},
	}

	accountIDs := make([]uint64, 0, len(state.Accounts))
	for id := range state.Accounts {
		accountIDs = append(accountIDs, id)
	}
	sort.Slice(accountIDs, func(i, j int) bool { return accountIDs[i] < accountIDs[j] })
	for _, id := range accountIDs {
		a := state.Accounts[id]
		sd.Accounts = append(sd.Accounts, accountDTO{
			AccountID: a.AccountID, Type: a.Type, Status: a.Status,
			Sequence: a.Sequence, CreatedEventSequence: a.CreatedEventSequence,
		})
	}

	assetIDs := make([]string, 0, len(state.Assets))
	for id := range state.Assets {
		assetIDs = append(assetIDs, id)
	}
	sort.Strings(assetIDs)
	for _, id := range assetIDs {
		a := state.Assets[id]
		sd.Assets = append(sd.Assets, assetDTO{
			AssetID: a.AssetID, Scale: a.Scale, Status: a.Status,
			CreatedEventSequence: a.CreatedEventSequence,
		})
	}

	balanceKeys := make([]BalanceKey, 0, len(state.Balances))
	for key := range state.Balances {
		balanceKeys = append(balanceKeys, key)
	}
	sort.Slice(balanceKeys, func(i, j int) bool {
		if balanceKeys[i].AccountID != balanceKeys[j].AccountID {
			return balanceKeys[i].AccountID < balanceKeys[j].AccountID
		}
		return balanceKeys[i].AssetID < balanceKeys[j].AssetID
	})
	for _, key := range balanceKeys {
		b := state.Balances[key]
		sd.Balances = append(sd.Balances, balanceDTO{
			AccountID: key.AccountID, AssetID: key.AssetID, Available: b.Available, Reserved: b.Reserved,
		})
	}

	systemKeys := make([]SystemBalanceKey, 0, len(state.SystemBalances))
	for key := range state.SystemBalances {
		systemKeys = append(systemKeys, key)
	}
	sort.Slice(systemKeys, func(i, j int) bool {
		if systemKeys[i].AccountID != systemKeys[j].AccountID {
			return systemKeys[i].AccountID < systemKeys[j].AccountID
		}
		if systemKeys[i].AssetID != systemKeys[j].AssetID {
			return systemKeys[i].AssetID < systemKeys[j].AssetID
		}
		return systemKeys[i].LedgerAccountCode < systemKeys[j].LedgerAccountCode
	})
	for _, key := range systemKeys {
		b := state.SystemBalances[key]
		sd.SystemBalances = append(sd.SystemBalances, systemBalanceDTO{
			AccountID: key.AccountID, AssetID: key.AssetID, LedgerAccountCode: key.LedgerAccountCode,
			DebitTotal: b.DebitTotal, CreditTotal: b.CreditTotal,
		})
	}

	journalIDs := make([]uint64, 0, len(state.Journals))
	for id := range state.Journals {
		journalIDs = append(journalIDs, id)
	}
	sort.Slice(journalIDs, func(i, j int) bool { return journalIDs[i] < journalIDs[j] })
	for _, id := range journalIDs {
		j := state.Journals[id]
		postings := make([]postingDTO, 0, len(j.Postings))
		for _, p := range j.Postings {
			postings = append(postings, postingDTO{
				AccountID: p.AccountID, LedgerAccountCode: p.LedgerAccountCode,
				AssetID: p.AssetID, Direction: p.Direction, Amount: p.Amount,
			})
		}
		sd.Journals = append(sd.Journals, journalDTO{
			JournalID: j.JournalID, SourceType: j.SourceType, SourceID: j.SourceID,
			SourceOrdinal: j.SourceOrdinal, AssetID: j.AssetID, ReservationID: j.ReservationID,
			Postings: postings, EventSequence: j.EventSequence, CommandSequence: j.CommandSequence,
		})
	}

	sourceKeys := make([]JournalSourceKey, 0, len(state.JournalSources))
	for key := range state.JournalSources {
		sourceKeys = append(sourceKeys, key)
	}
	sort.Slice(sourceKeys, func(i, j int) bool {
		if sourceKeys[i].SourceType != sourceKeys[j].SourceType {
			return sourceKeys[i].SourceType < sourceKeys[j].SourceType
		}
		if sourceKeys[i].SourceID != sourceKeys[j].SourceID {
			return sourceKeys[i].SourceID < sourceKeys[j].SourceID
		}
		return sourceKeys[i].SourceOrdinal < sourceKeys[j].SourceOrdinal
	})
	for _, key := range sourceKeys {
		sd.JournalSources = append(sd.JournalSources, journalSourceDTO{
			SourceType: key.SourceType, SourceID: key.SourceID,
			SourceOrdinal: key.SourceOrdinal, JournalID: state.JournalSources[key],
		})
	}

	creditIDs := make([]uint64, 0, len(state.Credits))
	for id := range state.Credits {
		creditIDs = append(creditIDs, id)
	}
	sort.Slice(creditIDs, func(i, j int) bool { return creditIDs[i] < creditIDs[j] })
	for _, id := range creditIDs {
		c := state.Credits[id]
		sd.Credits = append(sd.Credits, creditDTO{
			CreditID: c.CreditID, AccountID: c.AccountID, AssetID: c.AssetID, Amount: c.Amount,
			JournalID: c.JournalID, SourceType: c.SourceType, SourceID: c.SourceID,
			SourceOrdinal: c.SourceOrdinal, RequestID: c.RequestID, EventSequence: c.EventSequence,
		})
	}

	reservationIDs := make([]uint64, 0, len(state.Reservations))
	for id := range state.Reservations {
		reservationIDs = append(reservationIDs, id)
	}
	sort.Slice(reservationIDs, func(i, j int) bool { return reservationIDs[i] < reservationIDs[j] })
	for _, id := range reservationIDs {
		r := state.Reservations[id]
		sd.Reservations = append(sd.Reservations, reservationDTO{
			ReservationID: r.ReservationID, AccountID: r.AccountID, OrderID: r.OrderID,
			AssetID: r.AssetID, InitialAmount: r.InitialAmount, RemainingAmount: r.RemainingAmount,
			ConsumedAmount: r.ConsumedAmount, ReleasedAmount: r.ReleasedAmount,
			Version: r.Version, Status: r.Status,
		})
	}

	entryKeys := make([]ReservationEntryKey, 0, len(state.ReservationEntries))
	for key := range state.ReservationEntries {
		entryKeys = append(entryKeys, key)
	}
	sort.Slice(entryKeys, func(i, j int) bool {
		if entryKeys[i].ReservationID != entryKeys[j].ReservationID {
			return entryKeys[i].ReservationID < entryKeys[j].ReservationID
		}
		return entryKeys[i].EventSequence < entryKeys[j].EventSequence
	})
	for _, key := range entryKeys {
		e := state.ReservationEntries[key]
		sd.ReservationEntries = append(sd.ReservationEntries, reservationEntryDTO{
			ReservationID: e.ReservationID, EventSequence: e.EventSequence,
			CommandSequence: e.CommandSequence, SourceType: e.SourceType, SourceID: e.SourceID,
			SourceOrdinal: e.SourceOrdinal, MutationType: e.MutationType, Reason: e.Reason,
			Amount: e.Amount, RemainingBefore: e.RemainingBefore, RemainingAfter: e.RemainingAfter,
			JournalID: e.JournalID,
		})
	}

	entrySourceKeys := make([]ReservationEntrySourceKey, 0, len(state.ReservationEntrySources))
	for key := range state.ReservationEntrySources {
		entrySourceKeys = append(entrySourceKeys, key)
	}
	sort.Slice(entrySourceKeys, func(i, j int) bool {
		a, b := entrySourceKeys[i], entrySourceKeys[j]
		if a.ReservationID != b.ReservationID {
			return a.ReservationID < b.ReservationID
		}
		if a.SourceType != b.SourceType {
			return a.SourceType < b.SourceType
		}
		if a.SourceID != b.SourceID {
			return a.SourceID < b.SourceID
		}
		return a.SourceOrdinal < b.SourceOrdinal
	})
	for _, key := range entrySourceKeys {
		entryKey := state.ReservationEntrySources[key]
		sd.ReservationEntrySources = append(sd.ReservationEntrySources, reservationEntrySourceDTO{
			ReservationID: key.ReservationID, SourceType: key.SourceType, SourceID: key.SourceID,
			SourceOrdinal: key.SourceOrdinal, EntryEventSequence: entryKey.EventSequence,
		})
	}

	orderIDs := make([]uint64, 0, len(state.Orders))
	for id := range state.Orders {
		orderIDs = append(orderIDs, id)
	}
	sort.Slice(orderIDs, func(i, j int) bool { return orderIDs[i] < orderIDs[j] })
	for _, id := range orderIDs {
		o := state.Orders[id]
		sd.Orders = append(sd.Orders, orderDTO{
			OrderID: o.OrderID, ClientOrderID: o.ClientOrderID, Market: o.Market,
			AccountID: o.AccountID, ReservationID: o.ReservationID, Side: o.Side,
			OrderType: o.OrderType, Price: o.Price, OriginalSize: o.OriginalSize,
			RemainingSize: o.RemainingSize, FilledSize: o.FilledSize, CanceledSize: o.CanceledSize,
			Status: o.Status, Version: o.Version, PlacementSeq: o.PlacementSeq,
			LastTradeID: o.LastTradeID, LastEventSeq: o.LastEventSeq,
		})
	}

	tradeIDs := make([]uint64, 0, len(state.Trades))
	for id := range state.Trades {
		tradeIDs = append(tradeIDs, id)
	}
	sort.Slice(tradeIDs, func(i, j int) bool { return tradeIDs[i] < tradeIDs[j] })
	for _, id := range tradeIDs {
		t := state.Trades[id]
		if t.Settlement == nil {
			return nil, fmt.Errorf("%w: trade %d settlement missing", ErrSnapshotInvalidState, id)
		}
		s := t.Settlement
		sd.Trades = append(sd.Trades, tradeDTO{
			TradeID: t.TradeID, Market: t.Market, TakerOrderID: t.TakerOrderID,
			MakerOrderID: t.MakerOrderID, Price: t.Price, Quantity: t.Quantity,
			TakerSide: t.TakerSide, MakerSide: t.MakerSide, EventSequence: t.EventSequence,
			CommandSequence: t.CommandSequence, TakerRemainingBefore: t.TakerRemainingBefore,
			TakerRemainingAfter: t.TakerRemainingAfter, MakerRemainingBefore: t.MakerRemainingBefore,
			MakerRemainingAfter: t.MakerRemainingAfter,
			Settlement: tradeSettlementDTO{
				TradeID: s.TradeID, SettlementGroupID: s.SettlementGroupID,
				BuyerAccountID: s.BuyerAccountID, SellerAccountID: s.SellerAccountID,
				BuyerReservationID: s.BuyerReservationID, SellerReservationID: s.SellerReservationID,
				BaseAssetID: s.BaseAssetID, QuoteAssetID: s.QuoteAssetID,
				BaseAmount: s.BaseAmount, QuoteAmount: s.QuoteAmount,
				BuyerConsumedQuote: s.BuyerConsumedQuote, BuyerReleasedQuote: s.BuyerReleasedQuote,
				SellerConsumedBase: s.SellerConsumedBase, SellerBaseReleased: s.SellerBaseReleased,
				QuoteJournalID: s.QuoteJournalID, BaseJournalID: s.BaseJournalID,
			},
		})
	}

	bookMarkets := make([]string, 0, len(state.Orderbooks))
	for market := range state.Orderbooks {
		bookMarkets = append(bookMarkets, market)
	}
	sort.Strings(bookMarkets)
	for _, market := range bookMarkets {
		book := state.Orderbooks[market]
		if book == nil {
			return nil, fmt.Errorf("%w: nil orderbook %q", ErrSnapshotInvalidState, market)
		}
		convert := func(levels []PriceLevel) []priceLevelDTO {
			out := make([]priceLevelDTO, 0, len(levels))
			for _, level := range levels {
				out = append(out, priceLevelDTO{
					Price: level.Price, TotalVolume: level.TotalVolume,
					OrderIDs: append([]uint64(nil), level.OrderIDs...),
				})
			}
			return out
		}
		sd.Orderbooks = append(sd.Orderbooks, orderbookDTO{
			Market: book.Market, Bids: convert(book.Bids), Asks: convert(book.Asks),
		})
	}

	idemKeys := make([]IdempotencyKey, 0, len(state.IdempotencyIndex))
	for key := range state.IdempotencyIndex {
		idemKeys = append(idemKeys, key)
	}
	sort.Slice(idemKeys, func(i, j int) bool {
		if idemKeys[i].ClientID != idemKeys[j].ClientID {
			return idemKeys[i].ClientID < idemKeys[j].ClientID
		}
		if idemKeys[i].Scope != idemKeys[j].Scope {
			return idemKeys[i].Scope < idemKeys[j].Scope
		}
		return idemKeys[i].Key < idemKeys[j].Key
	})
	for _, key := range idemKeys {
		record := state.IdempotencyIndex[key]
		if record.Result.MatchesSummary != nil && *record.Result.MatchesSummary == nil {
			return nil, fmt.Errorf("%w: nil matchesSummary slice", ErrSnapshotInvalidState)
		}
		sd.IdempotencyIndex = append(sd.IdempotencyIndex, idempotencyEntryDTO{
			ClientID: key.ClientID, Scope: key.Scope, Key: key.Key,
			RequestHash: record.RequestHash, Result: cloneIdempotencyResult(record.Result),
		})
	}

	payload := snapshotPayloadDTO{
		SnapshotWALSequence: state.Cursors.LastAppliedWALSequence,
		Genesis: genesisDTO{
			Markets:               marketDTOs,
			MarketsConfigHash:     marketsHash,
			MaxIdempotencyEntries: state.MaxIdempotencyEntries,
		},
		State: sd,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal: %v", ErrSnapshotInvalidPayload, err)
	}
	if len(data) > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload %d bytes", ErrSnapshotTooLarge, len(data))
	}
	return data, nil
}

// EncodeSnapshotRecord builds a complete CXS3 snapshot record.
func EncodeSnapshotRecord(state *StateStore) ([]byte, error) {
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		return nil, err
	}
	return buildSnapshotRecord(payload)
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
	record[5] = SnapshotRecordType
	binary.BigEndian.PutUint16(record[6:8], 0)
	binary.BigEndian.PutUint32(record[8:12], uint32(len(payload)))
	copy(record[SnapshotHeaderSize:], payload)
	h := crc32.NewIEEE()
	_, _ = h.Write(record[:12])
	_, _ = h.Write(payload)
	binary.BigEndian.PutUint32(record[12:16], h.Sum32())
	return record, nil
}

type jnode struct {
	kind byte // 'o','a','s','n','b','z'
	obj  map[string]*jnode
	arr  []*jnode
	str  string
	num  string
	b    bool
}

// strictDecodeJSON parses a snapshot payload strictly: duplicate keys, unknown
// or missing fields, wrong types, non-integer numbers, unsorted arrays and
// trailing tokens are rejected. JSON object key order is not semantically
// significant and is accepted in any order; determinism is enforced on
// encoding (fixed DTO field order and sorted collections), so re-encoding a
// decoded state always reproduces the canonical deterministic bytes.
func strictDecodeJSON(data []byte) (*jnode, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	node, err := parseStrictNode(dec)
	if err != nil {
		return nil, err
	}
	if tok, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("%w: unexpected trailing token %v", ErrSnapshotInvalidPayload, tok)
		}
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
	}
	return node, nil
}

func parseStrictNode(dec *json.Decoder) (*jnode, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			obj := make(map[string]*jnode)
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("%w: object key is not a string", ErrSnapshotInvalidPayload)
				}
				if _, exists := obj[key]; exists {
					return nil, fmt.Errorf("%w: duplicate key %q", ErrSnapshotInvalidPayload, key)
				}
				val, err := parseStrictNode(dec)
				if err != nil {
					return nil, err
				}
				obj[key] = val
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim('}') {
				return nil, fmt.Errorf("%w: unterminated object", ErrSnapshotInvalidPayload)
			}
			return &jnode{kind: 'o', obj: obj}, nil
		case '[':
			var arr []*jnode
			for dec.More() {
				val, err := parseStrictNode(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim(']') {
				return nil, fmt.Errorf("%w: unterminated array", ErrSnapshotInvalidPayload)
			}
			return &jnode{kind: 'a', arr: arr}, nil
		default:
			return nil, fmt.Errorf("%w: unexpected delimiter %q", ErrSnapshotInvalidPayload, v)
		}
	case string:
		return &jnode{kind: 's', str: v}, nil
	case json.Number:
		text := v.String()
		if !validStrictIntToken(text) {
			return nil, fmt.Errorf("%w: non-integer number %q", ErrSnapshotInvalidPayload, text)
		}
		return &jnode{kind: 'n', num: text}, nil
	case bool:
		return &jnode{kind: 'b', b: v}, nil
	case nil:
		return &jnode{kind: 'z'}, nil
	default:
		return nil, fmt.Errorf("%w: unexpected token %v", ErrSnapshotInvalidPayload, tok)
	}
}

func validStrictIntToken(text string) bool {
	if text == "" {
		return false
	}
	s := text
	if s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	if s == "0" {
		return true
	}
	if s[0] < '1' || s[0] > '9' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (n *jnode) object(required ...string) (map[string]*jnode, error) {
	if n == nil || n.kind != 'o' {
		return nil, fmt.Errorf("%w: expected object", ErrSnapshotInvalidPayload)
	}
	if len(required) == 0 {
		return n.obj, nil
	}
	if len(n.obj) != len(required) {
		for key := range n.obj {
			known := false
			for _, req := range required {
				if key == req {
					known = true
					break
				}
			}
			if !known {
				return nil, fmt.Errorf("%w: unknown field %q", ErrSnapshotInvalidPayload, key)
			}
		}
		for _, field := range required {
			if _, ok := n.obj[field]; !ok {
				return nil, fmt.Errorf("%w: missing field %q", ErrSnapshotInvalidPayload, field)
			}
		}
	}
	for _, field := range required {
		if _, ok := n.obj[field]; !ok {
			return nil, fmt.Errorf("%w: missing field %q", ErrSnapshotInvalidPayload, field)
		}
	}
	return n.obj, nil
}

func (n *jnode) array() ([]*jnode, error) {
	if n == nil || n.kind != 'a' {
		return nil, fmt.Errorf("%w: expected array", ErrSnapshotInvalidPayload)
	}
	return n.arr, nil
}

func (n *jnode) string() (string, error) {
	if n == nil || n.kind != 's' {
		return "", fmt.Errorf("%w: expected string", ErrSnapshotInvalidPayload)
	}
	return n.str, nil
}

func (n *jnode) boolean() (bool, error) {
	if n == nil || n.kind != 'b' {
		return false, fmt.Errorf("%w: expected bool", ErrSnapshotInvalidPayload)
	}
	return n.b, nil
}

func (n *jnode) uint64() (uint64, error) {
	if n == nil || n.kind != 'n' {
		return 0, fmt.Errorf("%w: expected integer", ErrSnapshotInvalidPayload)
	}
	if strings.HasPrefix(n.num, "-") {
		return 0, fmt.Errorf("%w: negative uint64 %q", ErrSnapshotInvalidPayload, n.num)
	}
	value, err := strconv.ParseUint(n.num, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: uint64 %q", ErrSnapshotInvalidPayload, n.num)
	}
	return value, nil
}

func (n *jnode) int64() (int64, error) {
	if n == nil || n.kind != 'n' {
		return 0, fmt.Errorf("%w: expected integer", ErrSnapshotInvalidPayload)
	}
	value, err := strconv.ParseInt(n.num, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: int64 %q", ErrSnapshotInvalidPayload, n.num)
	}
	return value, nil
}

func (n *jnode) uint8() (uint8, error) {
	value, err := n.uint64()
	if err != nil {
		return 0, err
	}
	if value > 255 {
		return 0, fmt.Errorf("%w: uint8 %d", ErrSnapshotInvalidPayload, value)
	}
	return uint8(value), nil
}

func (n *jnode) hash32() ([32]byte, error) {
	var out [32]byte
	arr, err := n.array()
	if err != nil {
		return out, err
	}
	if len(arr) != 32 {
		return out, fmt.Errorf("%w: hash length %d", ErrSnapshotInvalidPayload, len(arr))
	}
	for i, item := range arr {
		value, err := item.uint8()
		if err != nil {
			return out, err
		}
		out[i] = value
	}
	return out, nil
}

func fieldString(fields map[string]*jnode, name string) (string, error) {
	value, err := fields[name].string()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func fieldUint64(fields map[string]*jnode, name string) (uint64, error) {
	value, err := fields[name].uint64()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func fieldInt64(fields map[string]*jnode, name string) (int64, error) {
	value, err := fields[name].int64()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func fieldUint8(fields map[string]*jnode, name string) (uint8, error) {
	value, err := fields[name].uint8()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func fieldBool(fields map[string]*jnode, name string) (bool, error) {
	value, err := fields[name].boolean()
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func fieldHash(fields map[string]*jnode, name string) ([32]byte, error) {
	value, err := fields[name].hash32()
	if err != nil {
		return [32]byte{}, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

// validateExpectedSnapshotConfig enforces fail-closed startup configuration:
// expected markets must be non-empty, structurally valid and unique, and the
// expected maxIdempotencyEntries must be >=1. Missing/empty/invalid config is
// always rejected before any snapshot payload is parsed.
func validateExpectedSnapshotConfig(expectedMarkets []MarketBinding, expectedMax uint64) (map[string]MarketBinding, error) {
	if expectedMax == 0 {
		return nil, fmt.Errorf("%w: expected maxIdempotencyEntries must be >=1", ErrSnapshotInvalidConfig)
	}
	expectedMap, err := buildMarketBindings(expectedMarkets)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidConfig, err)
	}
	return expectedMap, nil
}

// DecodeSnapshotPayload strictly decodes and validates a CXS3 payload.
func DecodeSnapshotPayload(payload []byte, expectedMarkets []MarketBinding, expectedMaxIdempotencyEntries uint64) (*StateStore, error) {
	expectedMap, err := validateExpectedSnapshotConfig(expectedMarkets, expectedMaxIdempotencyEntries)
	if err != nil {
		return nil, err
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("%w: empty payload", ErrSnapshotInvalidPayload)
	}
	if len(payload) > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload %d bytes", ErrSnapshotTooLarge, len(payload))
	}
	root, err := strictDecodeJSON(payload)
	if err != nil {
		return nil, err
	}
	top, err := root.object("snapshotWalSequence", "genesis", "state")
	if err != nil {
		return nil, err
	}
	seq, err := fieldUint64(top, "snapshotWalSequence")
	if err != nil {
		return nil, err
	}
	if seq == 0 {
		return nil, fmt.Errorf("%w: snapshotWalSequence must be >=1", ErrSnapshotInvalidPayload)
	}

	genesisFields, err := top["genesis"].object("markets", "marketsConfigHash", "maxIdempotencyEntries")
	if err != nil {
		return nil, err
	}
	marketsHash, err := fieldHash(genesisFields, "marketsConfigHash")
	if err != nil {
		return nil, err
	}
	maxEntries, err := fieldUint64(genesisFields, "maxIdempotencyEntries")
	if err != nil {
		return nil, err
	}
	if maxEntries == 0 {
		return nil, fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrSnapshotInvalidPayload)
	}
	marketNodes, err := genesisFields["markets"].array()
	if err != nil {
		return nil, err
	}
	if len(marketNodes) == 0 {
		return nil, fmt.Errorf("%w: markets must be non-empty", ErrSnapshotInvalidPayload)
	}
	state := NewStateStore()
	state.MaxIdempotencyEntries = maxEntries
	state.Markets = make(map[string]MarketBinding, len(marketNodes))
	state.Orderbooks = make(map[string]*Orderbook, len(marketNodes))
	prevMarket := ""
	for i, node := range marketNodes {
		mf, err := node.object("market", "baseAssetId", "quoteAssetId", "priceScale", "qtyScale", "tickSize", "lotSize", "configHash")
		if err != nil {
			return nil, err
		}
		name, err := fieldString(mf, "market")
		if err != nil {
			return nil, err
		}
		if i > 0 && name <= prevMarket {
			return nil, fmt.Errorf("%w: markets not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prevMarket = name
		base, err := fieldString(mf, "baseAssetId")
		if err != nil {
			return nil, err
		}
		quote, err := fieldString(mf, "quoteAssetId")
		if err != nil {
			return nil, err
		}
		priceScale, err := fieldInt64(mf, "priceScale")
		if err != nil {
			return nil, err
		}
		qtyScale, err := fieldInt64(mf, "qtyScale")
		if err != nil {
			return nil, err
		}
		tickSize, err := fieldInt64(mf, "tickSize")
		if err != nil {
			return nil, err
		}
		lotSize, err := fieldInt64(mf, "lotSize")
		if err != nil {
			return nil, err
		}
		configHash, err := fieldHash(mf, "configHash")
		if err != nil {
			return nil, err
		}
		binding := MarketBinding{
			Market: name, BaseAssetID: base, QuoteAssetID: quote,
			PriceScale: priceScale, QtyScale: qtyScale, TickSize: tickSize, LotSize: lotSize,
		}
		if err := validateMarketBindingStructure(binding); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
		}
		if binding.ConfigHash() != configHash {
			return nil, fmt.Errorf("%w: market %q configHash mismatch", ErrSnapshotInvalidPayload, name)
		}
		state.Markets[name] = binding
	}
	if MarketsConfigHash(state.Markets) != marketsHash {
		return nil, fmt.Errorf("%w: marketsConfigHash mismatch", ErrSnapshotInvalidPayload)
	}

	stateFields, err := top["state"].object(
		"accounts", "assets", "balances", "systemBalances", "journals", "journalSources",
		"credits", "reservations", "reservationEntries", "reservationEntrySources",
		"orders", "trades", "orderbooks", "lastPlacementSeq", "idempotencyIndex", "control", "cursors",
	)
	if err != nil {
		return nil, err
	}

	if err := decodeAccounts(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeAssets(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeBalances(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeSystemBalances(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeJournals(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeJournalSources(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeCredits(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeReservations(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeReservationEntries(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeReservationEntrySources(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeOrders(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeTrades(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeOrderbooks(stateFields, state); err != nil {
		return nil, err
	}
	lastPlacement, err := fieldUint64(stateFields, "lastPlacementSeq")
	if err != nil {
		return nil, err
	}
	state.LastPlacementSeq = lastPlacement
	if err := decodeIdempotencyIndex(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeControl(stateFields, state); err != nil {
		return nil, err
	}
	if err := decodeCursors(stateFields, state); err != nil {
		return nil, err
	}

	if state.Cursors.LastAppliedWALSequence != seq {
		return nil, fmt.Errorf("%w: snapshotWalSequence %d != cursors.lastAppliedWALSequence %d",
			ErrSnapshotInvalidPayload, seq, state.Cursors.LastAppliedWALSequence)
	}
	if err := state.validateInvariants(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
	}
	if err := state.Cursors.ValidateState(state); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
	}
	if state.Control.ConfigHash != marketsHash {
		return nil, fmt.Errorf("%w: control configHash does not match genesis", ErrSnapshotInvalidPayload)
	}
	if err := ValidateMarketsConfig(state.Markets, expectedMap); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidState, err)
	}
	if state.MaxIdempotencyEntries != expectedMaxIdempotencyEntries {
		return nil, fmt.Errorf("%w: maxIdempotencyEntries %d != expected %d",
			ErrSnapshotInvalidPayload, state.MaxIdempotencyEntries, expectedMaxIdempotencyEntries)
	}
	return state, nil
}

func decodeAccounts(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["accounts"].array()
	if err != nil {
		return err
	}
	state.Accounts = make(map[uint64]Account, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("accountId", "type", "status", "sequence", "createdEventSequence")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: accounts not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		accountType, err := fieldString(f, "type")
		if err != nil {
			return err
		}
		status, err := fieldString(f, "status")
		if err != nil {
			return err
		}
		sequence, err := fieldUint64(f, "sequence")
		if err != nil {
			return err
		}
		createdSeq, err := fieldUint64(f, "createdEventSequence")
		if err != nil {
			return err
		}
		state.Accounts[id] = Account{
			AccountID: id, Type: wal.AccountType(accountType), Status: wal.AccountStatus(status),
			Sequence: sequence, CreatedEventSequence: createdSeq,
		}
	}
	return nil
}

func decodeAssets(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["assets"].array()
	if err != nil {
		return err
	}
	state.Assets = make(map[string]Asset, len(nodes))
	var prev string
	for i, node := range nodes {
		f, err := node.object("assetId", "scale", "status", "createdEventSequence")
		if err != nil {
			return err
		}
		id, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: assets not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		scale, err := fieldUint8(f, "scale")
		if err != nil {
			return err
		}
		status, err := fieldString(f, "status")
		if err != nil {
			return err
		}
		createdSeq, err := fieldUint64(f, "createdEventSequence")
		if err != nil {
			return err
		}
		state.Assets[id] = Asset{
			AssetID: id, Scale: scale, Status: wal.AssetStatus(status), CreatedEventSequence: createdSeq,
		}
	}
	return nil
}

func decodeBalances(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["balances"].array()
	if err != nil {
		return err
	}
	state.Balances = make(map[BalanceKey]Balance, len(nodes))
	var prev BalanceKey
	for i, node := range nodes {
		f, err := node.object("accountId", "assetId", "available", "reserved")
		if err != nil {
			return err
		}
		accountID, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		assetID, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		key := BalanceKey{AccountID: accountID, AssetID: assetID}
		if i > 0 && !(key.AccountID > prev.AccountID || (key.AccountID == prev.AccountID && key.AssetID > prev.AssetID)) {
			return fmt.Errorf("%w: balances not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = key
		available, err := fieldInt64(f, "available")
		if err != nil {
			return err
		}
		reserved, err := fieldInt64(f, "reserved")
		if err != nil {
			return err
		}
		state.Balances[key] = Balance{Available: available, Reserved: reserved}
	}
	return nil
}

func decodeSystemBalances(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["systemBalances"].array()
	if err != nil {
		return err
	}
	state.SystemBalances = make(map[SystemBalanceKey]SystemBalance, len(nodes))
	var prev SystemBalanceKey
	for i, node := range nodes {
		f, err := node.object("accountId", "assetId", "ledgerAccountCode", "debitTotal", "creditTotal")
		if err != nil {
			return err
		}
		accountID, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		assetID, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		code, err := fieldString(f, "ledgerAccountCode")
		if err != nil {
			return err
		}
		key := SystemBalanceKey{AccountID: accountID, AssetID: assetID, LedgerAccountCode: wal.LedgerAccountCode(code)}
		if i > 0 {
			less := key.AccountID < prev.AccountID ||
				(key.AccountID == prev.AccountID && key.AssetID < prev.AssetID) ||
				(key.AccountID == prev.AccountID && key.AssetID == prev.AssetID && key.LedgerAccountCode < prev.LedgerAccountCode)
			equal := key == prev
			if less || equal {
				return fmt.Errorf("%w: systemBalances not strictly ascending", ErrSnapshotInvalidPayload)
			}
		}
		prev = key
		debit, err := fieldInt64(f, "debitTotal")
		if err != nil {
			return err
		}
		credit, err := fieldInt64(f, "creditTotal")
		if err != nil {
			return err
		}
		state.SystemBalances[key] = SystemBalance{DebitTotal: debit, CreditTotal: credit}
	}
	return nil
}

func decodeJournals(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["journals"].array()
	if err != nil {
		return err
	}
	state.Journals = make(map[uint64]Journal, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("journalId", "sourceType", "sourceId", "sourceOrdinal", "assetId",
			"reservationId", "postings", "eventSequence", "commandSequence")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "journalId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: journals not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		sourceType, err := fieldString(f, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := fieldUint64(f, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := fieldUint64(f, "sourceOrdinal")
		if err != nil {
			return err
		}
		if sourceOrdinal > 0xffffffff {
			return fmt.Errorf("%w: sourceOrdinal overflow", ErrSnapshotInvalidPayload)
		}
		assetID, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		reservationID, err := fieldUint64(f, "reservationId")
		if err != nil {
			return err
		}
		postingNodes, err := f["postings"].array()
		if err != nil {
			return err
		}
		if len(postingNodes) == 0 {
			return fmt.Errorf("%w: journal %d postings empty", ErrSnapshotInvalidPayload, id)
		}
		postings := make([]Posting, 0, len(postingNodes))
		for _, pn := range postingNodes {
			pf, err := pn.object("accountId", "ledgerAccountCode", "assetId", "direction", "amount")
			if err != nil {
				return err
			}
			accountID, err := fieldUint64(pf, "accountId")
			if err != nil {
				return err
			}
			code, err := fieldString(pf, "ledgerAccountCode")
			if err != nil {
				return err
			}
			pAsset, err := fieldString(pf, "assetId")
			if err != nil {
				return err
			}
			direction, err := fieldString(pf, "direction")
			if err != nil {
				return err
			}
			amount, err := fieldInt64(pf, "amount")
			if err != nil {
				return err
			}
			postings = append(postings, Posting{
				AccountID: accountID, LedgerAccountCode: wal.LedgerAccountCode(code),
				AssetID: pAsset, Direction: wal.Direction(direction), Amount: amount,
			})
		}
		eventSeq, err := fieldUint64(f, "eventSequence")
		if err != nil {
			return err
		}
		cmdSeq, err := fieldUint64(f, "commandSequence")
		if err != nil {
			return err
		}
		state.Journals[id] = Journal{
			JournalID: id, SourceType: wal.JournalSourceType(sourceType), SourceID: sourceID,
			SourceOrdinal: uint32(sourceOrdinal), AssetID: assetID, ReservationID: reservationID,
			Postings: postings, EventSequence: eventSeq, CommandSequence: cmdSeq,
		}
	}
	return nil
}

func decodeJournalSources(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["journalSources"].array()
	if err != nil {
		return err
	}
	state.JournalSources = make(map[JournalSourceKey]uint64, len(nodes))
	var prev JournalSourceKey
	for i, node := range nodes {
		f, err := node.object("sourceType", "sourceId", "sourceOrdinal", "journalId")
		if err != nil {
			return err
		}
		sourceType, err := fieldString(f, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := fieldUint64(f, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := fieldUint64(f, "sourceOrdinal")
		if err != nil {
			return err
		}
		if sourceOrdinal > 0xffffffff {
			return fmt.Errorf("%w: sourceOrdinal overflow", ErrSnapshotInvalidPayload)
		}
		journalID, err := fieldUint64(f, "journalId")
		if err != nil {
			return err
		}
		key := JournalSourceKey{
			SourceType: wal.JournalSourceType(sourceType), SourceID: sourceID, SourceOrdinal: uint32(sourceOrdinal),
		}
		if i > 0 {
			less := key.SourceType < prev.SourceType ||
				(key.SourceType == prev.SourceType && key.SourceID < prev.SourceID) ||
				(key.SourceType == prev.SourceType && key.SourceID == prev.SourceID && key.SourceOrdinal < prev.SourceOrdinal)
			if less || key == prev {
				return fmt.Errorf("%w: journalSources not strictly ascending", ErrSnapshotInvalidPayload)
			}
		}
		prev = key
		state.JournalSources[key] = journalID
	}
	return nil
}

func decodeCredits(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["credits"].array()
	if err != nil {
		return err
	}
	state.Credits = make(map[uint64]Credit, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("creditId", "accountId", "assetId", "amount", "journalId",
			"sourceType", "sourceId", "sourceOrdinal", "requestId", "eventSequence")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "creditId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: credits not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		accountID, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		assetID, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		amount, err := fieldInt64(f, "amount")
		if err != nil {
			return err
		}
		journalID, err := fieldUint64(f, "journalId")
		if err != nil {
			return err
		}
		sourceType, err := fieldString(f, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := fieldUint64(f, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := fieldUint64(f, "sourceOrdinal")
		if err != nil {
			return err
		}
		if sourceOrdinal > 0xffffffff {
			return fmt.Errorf("%w: sourceOrdinal overflow", ErrSnapshotInvalidPayload)
		}
		requestID, err := fieldString(f, "requestId")
		if err != nil {
			return err
		}
		eventSeq, err := fieldUint64(f, "eventSequence")
		if err != nil {
			return err
		}
		state.Credits[id] = Credit{
			CreditID: id, AccountID: accountID, AssetID: assetID, Amount: amount,
			JournalID: journalID, SourceType: wal.JournalSourceType(sourceType),
			SourceID: sourceID, SourceOrdinal: uint32(sourceOrdinal),
			RequestID: requestID, EventSequence: eventSeq,
		}
	}
	return nil
}

func decodeReservations(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["reservations"].array()
	if err != nil {
		return err
	}
	state.Reservations = make(map[uint64]Reservation, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("reservationId", "accountId", "orderId", "assetId", "initialAmount",
			"remainingAmount", "consumedAmount", "releasedAmount", "version", "status")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "reservationId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: reservations not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		accountID, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		orderID, err := fieldUint64(f, "orderId")
		if err != nil {
			return err
		}
		assetID, err := fieldString(f, "assetId")
		if err != nil {
			return err
		}
		initial, err := fieldInt64(f, "initialAmount")
		if err != nil {
			return err
		}
		remaining, err := fieldInt64(f, "remainingAmount")
		if err != nil {
			return err
		}
		consumed, err := fieldInt64(f, "consumedAmount")
		if err != nil {
			return err
		}
		released, err := fieldInt64(f, "releasedAmount")
		if err != nil {
			return err
		}
		version, err := fieldUint64(f, "version")
		if err != nil {
			return err
		}
		status, err := fieldString(f, "status")
		if err != nil {
			return err
		}
		state.Reservations[id] = Reservation{
			ReservationID: id, AccountID: accountID, OrderID: orderID, AssetID: assetID,
			InitialAmount: initial, RemainingAmount: remaining, ConsumedAmount: consumed,
			ReleasedAmount: released, Version: version, Status: wal.ReservationStatus(status),
		}
	}
	return nil
}

func decodeReservationEntries(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["reservationEntries"].array()
	if err != nil {
		return err
	}
	state.ReservationEntries = make(map[ReservationEntryKey]ReservationEntry, len(nodes))
	var prev ReservationEntryKey
	for i, node := range nodes {
		f, err := node.object("reservationId", "eventSequence", "commandSequence", "sourceType",
			"sourceId", "sourceOrdinal", "mutationType", "reason", "amount",
			"remainingBefore", "remainingAfter", "journalId")
		if err != nil {
			return err
		}
		reservationID, err := fieldUint64(f, "reservationId")
		if err != nil {
			return err
		}
		eventSeq, err := fieldUint64(f, "eventSequence")
		if err != nil {
			return err
		}
		key := ReservationEntryKey{ReservationID: reservationID, EventSequence: eventSeq}
		if i > 0 {
			less := key.ReservationID < prev.ReservationID ||
				(key.ReservationID == prev.ReservationID && key.EventSequence < prev.EventSequence)
			if less || key == prev {
				return fmt.Errorf("%w: reservationEntries not strictly ascending", ErrSnapshotInvalidPayload)
			}
		}
		prev = key
		cmdSeq, err := fieldUint64(f, "commandSequence")
		if err != nil {
			return err
		}
		sourceType, err := fieldString(f, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := fieldUint64(f, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := fieldUint64(f, "sourceOrdinal")
		if err != nil {
			return err
		}
		if sourceOrdinal > 0xffffffff {
			return fmt.Errorf("%w: sourceOrdinal overflow", ErrSnapshotInvalidPayload)
		}
		mutationType, err := fieldString(f, "mutationType")
		if err != nil {
			return err
		}
		reason, err := fieldString(f, "reason")
		if err != nil {
			return err
		}
		amount, err := fieldInt64(f, "amount")
		if err != nil {
			return err
		}
		before, err := fieldInt64(f, "remainingBefore")
		if err != nil {
			return err
		}
		after, err := fieldInt64(f, "remainingAfter")
		if err != nil {
			return err
		}
		journalID, err := fieldUint64(f, "journalId")
		if err != nil {
			return err
		}
		entry := ReservationEntry{
			ReservationID: reservationID, EventSequence: eventSeq, CommandSequence: cmdSeq,
			SourceType: wal.ReservationSourceType(sourceType), SourceID: sourceID,
			SourceOrdinal: uint32(sourceOrdinal), MutationType: MutationType(mutationType),
			Reason: wal.ReservationReason(reason), Amount: amount, RemainingBefore: before,
			RemainingAfter: after, JournalID: journalID,
		}
		state.ReservationEntries[key] = entry
	}
	return nil
}

func decodeReservationEntrySources(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["reservationEntrySources"].array()
	if err != nil {
		return err
	}
	state.ReservationEntrySources = make(map[ReservationEntrySourceKey]ReservationEntryKey, len(nodes))
	var prev ReservationEntrySourceKey
	for i, node := range nodes {
		f, err := node.object("reservationId", "sourceType", "sourceId", "sourceOrdinal", "entryEventSequence")
		if err != nil {
			return err
		}
		reservationID, err := fieldUint64(f, "reservationId")
		if err != nil {
			return err
		}
		sourceType, err := fieldString(f, "sourceType")
		if err != nil {
			return err
		}
		sourceID, err := fieldUint64(f, "sourceId")
		if err != nil {
			return err
		}
		sourceOrdinal, err := fieldUint64(f, "sourceOrdinal")
		if err != nil {
			return err
		}
		if sourceOrdinal > 0xffffffff {
			return fmt.Errorf("%w: sourceOrdinal overflow", ErrSnapshotInvalidPayload)
		}
		entryEventSeq, err := fieldUint64(f, "entryEventSequence")
		if err != nil {
			return err
		}
		key := ReservationEntrySourceKey{
			ReservationID: reservationID, SourceType: wal.ReservationSourceType(sourceType),
			SourceID: sourceID, SourceOrdinal: uint32(sourceOrdinal),
		}
		if i > 0 {
			if key.ReservationID < prev.ReservationID ||
				(key.ReservationID == prev.ReservationID && key.SourceType < prev.SourceType) ||
				(key.ReservationID == prev.ReservationID && key.SourceType == prev.SourceType && key.SourceID < prev.SourceID) ||
				(key.ReservationID == prev.ReservationID && key.SourceType == prev.SourceType && key.SourceID == prev.SourceID && key.SourceOrdinal <= prev.SourceOrdinal) {
				return fmt.Errorf("%w: reservationEntrySources not strictly ascending", ErrSnapshotInvalidPayload)
			}
		}
		prev = key
		state.ReservationEntrySources[key] = ReservationEntryKey{
			ReservationID: reservationID, EventSequence: entryEventSeq,
		}
	}
	return nil
}

func decodeOrders(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["orders"].array()
	if err != nil {
		return err
	}
	state.Orders = make(map[uint64]Order, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("orderId", "clientOrderId", "market", "accountId", "reservationId",
			"side", "orderType", "price", "originalSize", "remainingSize", "filledSize",
			"canceledSize", "status", "version", "placementSeq", "lastTradeId", "lastEventSeq")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "orderId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: orders not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		clientOrderID, err := fieldString(f, "clientOrderId")
		if err != nil {
			return err
		}
		market, err := fieldString(f, "market")
		if err != nil {
			return err
		}
		accountID, err := fieldUint64(f, "accountId")
		if err != nil {
			return err
		}
		reservationID, err := fieldUint64(f, "reservationId")
		if err != nil {
			return err
		}
		side, err := fieldString(f, "side")
		if err != nil {
			return err
		}
		orderType, err := fieldString(f, "orderType")
		if err != nil {
			return err
		}
		price, err := fieldInt64(f, "price")
		if err != nil {
			return err
		}
		original, err := fieldInt64(f, "originalSize")
		if err != nil {
			return err
		}
		remaining, err := fieldInt64(f, "remainingSize")
		if err != nil {
			return err
		}
		filled, err := fieldInt64(f, "filledSize")
		if err != nil {
			return err
		}
		canceled, err := fieldInt64(f, "canceledSize")
		if err != nil {
			return err
		}
		status, err := fieldString(f, "status")
		if err != nil {
			return err
		}
		version, err := fieldUint64(f, "version")
		if err != nil {
			return err
		}
		placementSeq, err := fieldUint64(f, "placementSeq")
		if err != nil {
			return err
		}
		lastTradeID, err := fieldUint64(f, "lastTradeId")
		if err != nil {
			return err
		}
		lastEventSeq, err := fieldUint64(f, "lastEventSeq")
		if err != nil {
			return err
		}
		state.Orders[id] = Order{
			OrderID: id, ClientOrderID: clientOrderID, Market: market, AccountID: accountID,
			ReservationID: reservationID, Side: wal.Side(side), OrderType: wal.OrderType(orderType),
			Price: price, OriginalSize: original, RemainingSize: remaining, FilledSize: filled,
			CanceledSize: canceled, Status: OrderStatus(status), Version: version,
			PlacementSeq: placementSeq, LastTradeID: lastTradeID, LastEventSeq: lastEventSeq,
		}
	}
	return nil
}

func decodeTrades(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["trades"].array()
	if err != nil {
		return err
	}
	state.Trades = make(map[uint64]Trade, len(nodes))
	var prev uint64
	for i, node := range nodes {
		f, err := node.object("tradeId", "market", "takerOrderId", "makerOrderId", "price", "quantity",
			"takerSide", "makerSide", "eventSequence", "commandSequence", "takerRemainingBefore",
			"takerRemainingAfter", "makerRemainingBefore", "makerRemainingAfter", "settlement")
		if err != nil {
			return err
		}
		id, err := fieldUint64(f, "tradeId")
		if err != nil {
			return err
		}
		if i > 0 && id <= prev {
			return fmt.Errorf("%w: trades not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = id
		market, err := fieldString(f, "market")
		if err != nil {
			return err
		}
		takerOrderID, err := fieldUint64(f, "takerOrderId")
		if err != nil {
			return err
		}
		makerOrderID, err := fieldUint64(f, "makerOrderId")
		if err != nil {
			return err
		}
		price, err := fieldInt64(f, "price")
		if err != nil {
			return err
		}
		quantity, err := fieldInt64(f, "quantity")
		if err != nil {
			return err
		}
		takerSide, err := fieldString(f, "takerSide")
		if err != nil {
			return err
		}
		makerSide, err := fieldString(f, "makerSide")
		if err != nil {
			return err
		}
		eventSeq, err := fieldUint64(f, "eventSequence")
		if err != nil {
			return err
		}
		commandSeq, err := fieldUint64(f, "commandSequence")
		if err != nil {
			return err
		}
		takerBefore, err := fieldInt64(f, "takerRemainingBefore")
		if err != nil {
			return err
		}
		takerAfter, err := fieldInt64(f, "takerRemainingAfter")
		if err != nil {
			return err
		}
		makerBefore, err := fieldInt64(f, "makerRemainingBefore")
		if err != nil {
			return err
		}
		makerAfter, err := fieldInt64(f, "makerRemainingAfter")
		if err != nil {
			return err
		}
		sf, err := f["settlement"].object("tradeId", "settlementGroupId", "buyerAccountId", "sellerAccountId",
			"buyerReservationId", "sellerReservationId", "baseAssetId", "quoteAssetId", "baseAmount",
			"quoteAmount", "buyerConsumedQuote", "buyerReleasedQuote", "sellerConsumedBase",
			"sellerBaseReleased", "quoteJournalId", "baseJournalId")
		if err != nil {
			return err
		}
		st := TradeSettlement{}
		if st.TradeID, err = fieldUint64(sf, "tradeId"); err != nil {
			return err
		}
		if st.SettlementGroupID, err = fieldUint64(sf, "settlementGroupId"); err != nil {
			return err
		}
		if st.BuyerAccountID, err = fieldUint64(sf, "buyerAccountId"); err != nil {
			return err
		}
		if st.SellerAccountID, err = fieldUint64(sf, "sellerAccountId"); err != nil {
			return err
		}
		if st.BuyerReservationID, err = fieldUint64(sf, "buyerReservationId"); err != nil {
			return err
		}
		if st.SellerReservationID, err = fieldUint64(sf, "sellerReservationId"); err != nil {
			return err
		}
		if st.BaseAssetID, err = fieldString(sf, "baseAssetId"); err != nil {
			return err
		}
		if st.QuoteAssetID, err = fieldString(sf, "quoteAssetId"); err != nil {
			return err
		}
		if st.BaseAmount, err = fieldInt64(sf, "baseAmount"); err != nil {
			return err
		}
		if st.QuoteAmount, err = fieldInt64(sf, "quoteAmount"); err != nil {
			return err
		}
		if st.BuyerConsumedQuote, err = fieldInt64(sf, "buyerConsumedQuote"); err != nil {
			return err
		}
		if st.BuyerReleasedQuote, err = fieldInt64(sf, "buyerReleasedQuote"); err != nil {
			return err
		}
		if st.SellerConsumedBase, err = fieldInt64(sf, "sellerConsumedBase"); err != nil {
			return err
		}
		if st.SellerBaseReleased, err = fieldInt64(sf, "sellerBaseReleased"); err != nil {
			return err
		}
		if st.QuoteJournalID, err = fieldUint64(sf, "quoteJournalId"); err != nil {
			return err
		}
		if st.BaseJournalID, err = fieldUint64(sf, "baseJournalId"); err != nil {
			return err
		}
		state.Trades[id] = Trade{
			TradeID: id, Market: market, TakerOrderID: takerOrderID, MakerOrderID: makerOrderID,
			Price: price, Quantity: quantity, TakerSide: wal.Side(takerSide), MakerSide: wal.Side(makerSide),
			EventSequence: eventSeq, CommandSequence: commandSeq, TakerRemainingBefore: takerBefore,
			TakerRemainingAfter: takerAfter, MakerRemainingBefore: makerBefore,
			MakerRemainingAfter: makerAfter, Settlement: &st,
		}
	}
	return nil
}

func decodeOrderbooks(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["orderbooks"].array()
	if err != nil {
		return err
	}
	state.Orderbooks = make(map[string]*Orderbook, len(nodes))
	var prev string
	for i, node := range nodes {
		f, err := node.object("market", "bids", "asks")
		if err != nil {
			return err
		}
		market, err := fieldString(f, "market")
		if err != nil {
			return err
		}
		if i > 0 && market <= prev {
			return fmt.Errorf("%w: orderbooks not strictly ascending", ErrSnapshotInvalidPayload)
		}
		prev = market
		convert := func(levelsNode *jnode, descending bool) ([]PriceLevel, error) {
			levelNodes, err := levelsNode.array()
			if err != nil {
				return nil, err
			}
			out := make([]PriceLevel, 0, len(levelNodes))
			var prevPrice int64
			for j, ln := range levelNodes {
				lf, err := ln.object("price", "totalVolume", "orderIds")
				if err != nil {
					return nil, err
				}
				price, err := fieldInt64(lf, "price")
				if err != nil {
					return nil, err
				}
				if j > 0 {
					if descending && price >= prevPrice {
						return nil, fmt.Errorf("%w: bids not strictly descending", ErrSnapshotInvalidPayload)
					}
					if !descending && price <= prevPrice {
						return nil, fmt.Errorf("%w: asks not strictly ascending", ErrSnapshotInvalidPayload)
					}
				}
				prevPrice = price
				total, err := fieldInt64(lf, "totalVolume")
				if err != nil {
					return nil, err
				}
				orderIDNodes, err := lf["orderIds"].array()
				if err != nil {
					return nil, err
				}
				orderIDs := make([]uint64, 0, len(orderIDNodes))
				for _, orderIDNode := range orderIDNodes {
					orderID, err := orderIDNode.uint64()
					if err != nil {
						return nil, err
					}
					orderIDs = append(orderIDs, orderID)
				}
				out = append(out, PriceLevel{Price: price, TotalVolume: total, OrderIDs: orderIDs})
			}
			return out, nil
		}
		bids, err := convert(f["bids"], true)
		if err != nil {
			return err
		}
		asks, err := convert(f["asks"], false)
		if err != nil {
			return err
		}
		state.Orderbooks[market] = &Orderbook{Market: market, Bids: bids, Asks: asks}
	}
	return nil
}

func decodeControl(stateFields map[string]*jnode, state *StateStore) error {
	f, err := stateFields["control"].object("controlVersion", "fundsModeEnabled", "fundsTradingEnabled", "configHash")
	if err != nil {
		return err
	}
	version, err := fieldUint64(f, "controlVersion")
	if err != nil {
		return err
	}
	mode, err := fieldBool(f, "fundsModeEnabled")
	if err != nil {
		return err
	}
	trading, err := fieldBool(f, "fundsTradingEnabled")
	if err != nil {
		return err
	}
	configHash, err := fieldHash(f, "configHash")
	if err != nil {
		return err
	}
	state.Control = SystemControl{
		ControlVersion: version, FundsModeEnabled: mode, FundsTradingEnabled: trading, ConfigHash: configHash,
	}
	return nil
}

func decodeCursors(stateFields map[string]*jnode, state *StateStore) error {
	f, err := stateFields["cursors"].object("lastAppliedWALSequence", "lastAppliedEventSequence",
		"lastAppliedCommandSequence", "nextOrderId", "nextTradeId", "nextReservationId",
		"nextJournalId", "nextCreditId")
	if err != nil {
		return err
	}
	var c Cursors
	if c.LastAppliedWALSequence, err = fieldUint64(f, "lastAppliedWALSequence"); err != nil {
		return err
	}
	if c.LastAppliedEventSequence, err = fieldUint64(f, "lastAppliedEventSequence"); err != nil {
		return err
	}
	if c.LastAppliedCommandSequence, err = fieldUint64(f, "lastAppliedCommandSequence"); err != nil {
		return err
	}
	if c.NextOrderID, err = fieldUint64(f, "nextOrderId"); err != nil {
		return err
	}
	if c.NextTradeID, err = fieldUint64(f, "nextTradeId"); err != nil {
		return err
	}
	if c.NextReservationID, err = fieldUint64(f, "nextReservationId"); err != nil {
		return err
	}
	if c.NextJournalID, err = fieldUint64(f, "nextJournalId"); err != nil {
		return err
	}
	if c.NextCreditID, err = fieldUint64(f, "nextCreditId"); err != nil {
		return err
	}
	state.Cursors = c
	return nil
}

func decodeIdempotencyIndex(stateFields map[string]*jnode, state *StateStore) error {
	nodes, err := stateFields["idempotencyIndex"].array()
	if err != nil {
		return err
	}
	state.IdempotencyIndex = make(map[IdempotencyKey]IdempotencyRecord, len(nodes))
	var prev IdempotencyKey
	for i, node := range nodes {
		f, err := node.object("clientId", "scope", "key", "requestHash", "result")
		if err != nil {
			return err
		}
		clientID, err := fieldString(f, "clientId")
		if err != nil {
			return err
		}
		scope, err := fieldString(f, "scope")
		if err != nil {
			return err
		}
		keyStr, err := fieldString(f, "key")
		if err != nil {
			return err
		}
		requestHash, err := fieldHash(f, "requestHash")
		if err != nil {
			return err
		}
		key := IdempotencyKey{ClientID: clientID, Scope: wal.CommandType(scope), Key: keyStr}
		if i > 0 {
			less := key.ClientID < prev.ClientID ||
				(key.ClientID == prev.ClientID && key.Scope < prev.Scope) ||
				(key.ClientID == prev.ClientID && key.Scope == prev.Scope && key.Key < prev.Key)
			if less || key == prev {
				return fmt.Errorf("%w: idempotencyIndex not strictly ascending", ErrSnapshotInvalidPayload)
			}
		}
		prev = key
		result, err := decodeIdempotencyResultNode(f["result"], key)
		if err != nil {
			return err
		}
		if requestHash != result.RequestHash {
			return fmt.Errorf("%w: idempotency requestHash mismatch", ErrSnapshotInvalidPayload)
		}
		record := IdempotencyRecord{RequestHash: requestHash, Result: result}
		if err := validateIdempotencyRecordRecord(key, record); err != nil {
			return fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
		}
		state.IdempotencyIndex[key] = record
	}
	return nil
}

func decodeIdempotencyResultNode(node *jnode, key IdempotencyKey) (wal.IdempotencyResult, error) {
	var out wal.IdempotencyResult
	// Common object first with minimal required validation; branch fields are
	// validated strictly by building the exact field set after reading resultKind.
	root, err := node.object()
	if err != nil {
		return out, err
	}
	kindNode, ok := root["resultKind"]
	if !ok {
		return out, fmt.Errorf("%w: idempotency result missing resultKind", ErrSnapshotInvalidPayload)
	}
	kindStr, err := kindNode.string()
	if err != nil {
		return out, err
	}
	kind := wal.ResultKind(kindStr)
	common := []string{
		"clientId", "key", "scope", "requestHash", "executionStatus", "originalResponseSummary",
		"walSequence", "eventSequenceStart", "eventSequenceEnd", "commandSequence", "createdAt",
		"expiresAt", "retentionPolicy", "resultKind",
	}
	required := append([]string(nil), common...)
	switch kind {
	case wal.ResultOrder:
		required = append(required, "orderId", "matchesSummary")
	default:
		required = append(required, "managementResult")
	}
	fields, err := node.object(required...)
	if err != nil {
		return out, err
	}
	if out.ClientID, err = fieldString(fields, "clientId"); err != nil {
		return out, err
	}
	if out.Key, err = fieldString(fields, "key"); err != nil {
		return out, err
	}
	scope, err := fieldString(fields, "scope")
	if err != nil {
		return out, err
	}
	out.Scope = wal.CommandType(scope)
	if out.RequestHash, err = fieldHash(fields, "requestHash"); err != nil {
		return out, err
	}
	execStatus, err := fieldString(fields, "executionStatus")
	if err != nil {
		return out, err
	}
	out.ExecutionStatus = wal.ExecutionStatus(execStatus)
	summaryFields, err := fields["originalResponseSummary"].object("httpStatus", "outcome", "message")
	if err != nil {
		return out, err
	}
	httpStatus, err := fieldInt64(summaryFields, "httpStatus")
	if err != nil {
		return out, err
	}
	if httpStatus < mathMinInt32 || httpStatus > mathMaxInt32 {
		return out, fmt.Errorf("%w: httpStatus overflow", ErrSnapshotInvalidPayload)
	}
	outcome, err := fieldString(summaryFields, "outcome")
	if err != nil {
		return out, err
	}
	message, err := fieldString(summaryFields, "message")
	if err != nil {
		return out, err
	}
	out.OriginalResponseSummary = wal.ResponseSummary{HTTPStatus: int32(httpStatus), Outcome: outcome, Message: message}
	if out.WALSequence, err = fieldUint64(fields, "walSequence"); err != nil {
		return out, err
	}
	if out.EventSequenceStart, err = fieldUint64(fields, "eventSequenceStart"); err != nil {
		return out, err
	}
	if out.EventSequenceEnd, err = fieldUint64(fields, "eventSequenceEnd"); err != nil {
		return out, err
	}
	if out.CommandSequence, err = fieldUint64(fields, "commandSequence"); err != nil {
		return out, err
	}
	if out.CreatedAt, err = fieldInt64(fields, "createdAt"); err != nil {
		return out, err
	}
	if fields["expiresAt"].kind != 'z' {
		return out, fmt.Errorf("%w: expiresAt must be null", ErrSnapshotInvalidPayload)
	}
	out.ExpiresAt = nil
	if out.RetentionPolicy, err = fieldString(fields, "retentionPolicy"); err != nil {
		return out, err
	}
	out.ResultKind = kind
	if kind == wal.ResultOrder {
		orderID, err := fieldUint64(fields, "orderId")
		if err != nil {
			return out, err
		}
		out.OrderID = &orderID
		matchNodes, err := fields["matchesSummary"].array()
		if err != nil {
			return out, err
		}
		matches := make([]wal.MatchSummary, 0, len(matchNodes))
		for _, mn := range matchNodes {
			mf, err := mn.object("makerOrderId", "price", "size")
			if err != nil {
				return out, err
			}
			makerID, err := fieldUint64(mf, "makerOrderId")
			if err != nil {
				return out, err
			}
			price, err := fieldInt64(mf, "price")
			if err != nil {
				return out, err
			}
			size, err := fieldInt64(mf, "size")
			if err != nil {
				return out, err
			}
			matches = append(matches, wal.MatchSummary{MakerOrderID: makerID, Price: price, Size: size})
		}
		out.MatchesSummary = &matches
	} else {
		management, err := decodeManagementResultNode(fields["managementResult"], kind)
		if err != nil {
			return out, err
		}
		out.ManagementResult = management
	}
	if out.Key != key.Key || out.ClientID != key.ClientID || out.Scope != key.Scope {
		return out, fmt.Errorf("%w: idempotency result key mismatch", ErrSnapshotInvalidPayload)
	}
	if err := validateIdempotencyResultFields(out, key.Scope, out.WALSequence, out.CommandSequence); err != nil {
		return out, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
	}
	return out, nil
}

func decodeManagementResultNode(node *jnode, kind wal.ResultKind) (*wal.ManagementResult, error) {
	var fields map[string]*jnode
	var err error
	switch kind {
	case wal.ResultAccountCreated:
		fields, err = node.object("accountId", "accountType")
	case wal.ResultAccountStatusChanged:
		fields, err = node.object("accountId", "previousStatus", "newStatus")
	case wal.ResultAssetCreated:
		fields, err = node.object("assetId", "scale")
	case wal.ResultAssetStatusChanged:
		fields, err = node.object("assetId", "previousStatus", "newStatus")
	case wal.ResultCreditApplied:
		fields, err = node.object("creditId", "journalId", "accountId", "assetId", "amount")
	case wal.ResultFundsModePrepared, wal.ResultFundsTradingActivated:
		fields, err = node.object("controlVersion", "configHash", "fundsModeEnabled", "fundsTradingEnabled")
	default:
		return nil, fmt.Errorf("%w: unknown resultKind %q", ErrSnapshotInvalidPayload, kind)
	}
	if err != nil {
		return nil, err
	}
	out := &wal.ManagementResult{}
	switch kind {
	case wal.ResultAccountCreated:
		v, err := fieldUint64(fields, "accountId")
		if err != nil {
			return nil, err
		}
		out.AccountID = &v
		accountType, err := fieldString(fields, "accountType")
		if err != nil {
			return nil, err
		}
		at := wal.AccountType(accountType)
		out.AccountType = &at
	case wal.ResultAccountStatusChanged:
		v, err := fieldUint64(fields, "accountId")
		if err != nil {
			return nil, err
		}
		out.AccountID = &v
		prev, err := fieldString(fields, "previousStatus")
		if err != nil {
			return nil, err
		}
		next, err := fieldString(fields, "newStatus")
		if err != nil {
			return nil, err
		}
		out.PreviousStatus = &prev
		out.NewStatus = &next
	case wal.ResultAssetCreated:
		assetID, err := fieldString(fields, "assetId")
		if err != nil {
			return nil, err
		}
		scale, err := fieldUint8(fields, "scale")
		if err != nil {
			return nil, err
		}
		out.AssetID = &assetID
		out.Scale = &scale
	case wal.ResultAssetStatusChanged:
		assetID, err := fieldString(fields, "assetId")
		if err != nil {
			return nil, err
		}
		prev, err := fieldString(fields, "previousStatus")
		if err != nil {
			return nil, err
		}
		next, err := fieldString(fields, "newStatus")
		if err != nil {
			return nil, err
		}
		out.AssetID = &assetID
		out.PreviousStatus = &prev
		out.NewStatus = &next
	case wal.ResultCreditApplied:
		creditID, err := fieldUint64(fields, "creditId")
		if err != nil {
			return nil, err
		}
		journalID, err := fieldUint64(fields, "journalId")
		if err != nil {
			return nil, err
		}
		accountID, err := fieldUint64(fields, "accountId")
		if err != nil {
			return nil, err
		}
		assetID, err := fieldString(fields, "assetId")
		if err != nil {
			return nil, err
		}
		amount, err := fieldInt64(fields, "amount")
		if err != nil {
			return nil, err
		}
		out.CreditID = &creditID
		out.JournalID = &journalID
		out.AccountID = &accountID
		out.AssetID = &assetID
		out.Amount = &amount
	case wal.ResultFundsModePrepared, wal.ResultFundsTradingActivated:
		version, err := fieldUint64(fields, "controlVersion")
		if err != nil {
			return nil, err
		}
		configHash, err := fieldHash(fields, "configHash")
		if err != nil {
			return nil, err
		}
		mode, err := fieldBool(fields, "fundsModeEnabled")
		if err != nil {
			return nil, err
		}
		trading, err := fieldBool(fields, "fundsTradingEnabled")
		if err != nil {
			return nil, err
		}
		out.ControlVersion = &version
		out.ConfigHash = &configHash
		out.FundsModeEnabled = &mode
		out.FundsTradingEnabled = &trading
	}
	if err := validateManagementResultFields(kind, out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidPayload, err)
	}
	return out, nil
}

const (
	mathMinInt32 = -1 << 31
	mathMaxInt32 = 1<<31 - 1
)

// DecodeSnapshotRecord verifies the CXS3 header, length and CRC and decodes the
// strict payload. Legacy CXSN snapshots are rejected with a dedicated error.
func DecodeSnapshotRecord(record []byte, expectedMarkets []MarketBinding, expectedMaxIdempotencyEntries uint64) (*StateStore, error) {
	if _, err := validateExpectedSnapshotConfig(expectedMarkets, expectedMaxIdempotencyEntries); err != nil {
		return nil, err
	}
	if len(record) < 4 {
		return nil, fmt.Errorf("%w: record shorter than magic", ErrSnapshotInvalidLength)
	}
	if string(record[:4]) == "CXSN" {
		return nil, ErrSnapshotLegacyFormat
	}
	if string(record[:4]) != SnapshotMagic {
		return nil, fmt.Errorf("%w: %q", ErrSnapshotInvalidMagic, record[:4])
	}
	if len(record) < SnapshotHeaderSize {
		return nil, fmt.Errorf("%w: record shorter than header", ErrSnapshotInvalidLength)
	}
	if record[4] != SnapshotFormatVersion {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedVersion, record[4])
	}
	if record[5] != SnapshotRecordType {
		return nil, fmt.Errorf("%w: %d", ErrSnapshotUnsupportedType, record[5])
	}
	if flags := binary.BigEndian.Uint16(record[6:8]); flags != 0 {
		return nil, fmt.Errorf("%w: 0x%04x", ErrSnapshotInvalidFlags, flags)
	}
	payloadLen := binary.BigEndian.Uint32(record[8:12])
	if payloadLen == 0 || payloadLen > MaxSnapshotPayloadSize {
		return nil, fmt.Errorf("%w: payload length %d", ErrSnapshotInvalidLength, payloadLen)
	}
	expectedLen := SnapshotHeaderSize + int(payloadLen)
	if len(record) != expectedLen {
		return nil, fmt.Errorf("%w: record length %d != expected %d", ErrSnapshotInvalidLength, len(record), expectedLen)
	}
	payload := record[SnapshotHeaderSize:]
	h := crc32.NewIEEE()
	_, _ = h.Write(record[:12])
	_, _ = h.Write(payload)
	if got, want := binary.BigEndian.Uint32(record[12:16]), h.Sum32(); got != want {
		return nil, fmt.Errorf("%w: got 0x%08x want 0x%08x", ErrSnapshotCRCMismatch, got, want)
	}
	return DecodeSnapshotPayload(payload, expectedMarkets, expectedMaxIdempotencyEntries)
}

// Snapshot file-stage fault injection points (package-internal, tests only).
// They default to the real os operations and must be restored with defer by
// tests that override them; tests using them must not run in parallel.
var (
	snapshotCreateTemp = os.CreateTemp
	snapshotWrite      = func(f *os.File, data []byte) (int, error) { return f.Write(data) }
	snapshotSyncFile   = func(f *os.File) error { return f.Sync() }
	snapshotCloseFile  = func(f *os.File) error { return f.Close() }
	snapshotRename     = os.Rename
	snapshotOpenDir    = os.Open
	snapshotSyncDir    = func(f *os.File) error { return f.Sync() }
	snapshotCloseDir   = func(f *os.File) error { return f.Close() }
	snapshotRemove     = os.Remove
)

// SaveSnapshotFile writes a full CXS3 snapshot atomically: temporary file in
// the same directory, fsync, close, rename, then fsync the directory.
//
// Failures before the rename remove the temporary file and leave any existing
// snapshot untouched. Once the rename succeeds a directory open/sync/close
// failure returns an error wrapping ErrSnapshotDirSyncUncertain without
// deleting the renamed file (visibility after a crash is UNKNOWN).
func SaveSnapshotFile(path string, state *StateStore) error {
	if path == "" {
		return errors.New("ledger snapshot: empty path")
	}
	record, err := EncodeSnapshotRecord(state)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmpFile, err := snapshotCreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("ledger snapshot: create temp: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := func() { _ = snapshotRemove(tmpPath) }
	if _, err := snapshotWrite(tmpFile, record); err != nil {
		_ = snapshotCloseFile(tmpFile)
		cleanup()
		return fmt.Errorf("ledger snapshot: write temp: %w", err)
	}
	if err := snapshotSyncFile(tmpFile); err != nil {
		_ = snapshotCloseFile(tmpFile)
		cleanup()
		return fmt.Errorf("ledger snapshot: sync temp: %w", err)
	}
	if err := snapshotCloseFile(tmpFile); err != nil {
		cleanup()
		return fmt.Errorf("ledger snapshot: close temp: %w", err)
	}
	if err := snapshotRename(tmpPath, path); err != nil {
		cleanup()
		return fmt.Errorf("ledger snapshot: rename: %w", err)
	}
	d, err := snapshotOpenDir(dir)
	if err != nil {
		return fmt.Errorf("%w: open dir: %w", ErrSnapshotDirSyncUncertain, err)
	}
	syncErr := snapshotSyncDir(d)
	closeErr := snapshotCloseDir(d)
	joined := errors.Join(
		wrapIfErr(syncErr, "ledger snapshot: fsync dir"),
		wrapIfErr(closeErr, "ledger snapshot: close dir"),
	)
	if joined != nil {
		return fmt.Errorf("%w: %w", ErrSnapshotDirSyncUncertain, joined)
	}
	return nil
}

func wrapIfErr(err error, prefix string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// LoadSnapshotFile reads and strictly validates a CXS3 snapshot file.
func LoadSnapshotFile(path string, expectedMarkets []MarketBinding, expectedMaxIdempotencyEntries uint64) (*StateStore, error) {
	if _, err := validateExpectedSnapshotConfig(expectedMarkets, expectedMaxIdempotencyEntries); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > int64(MaxSnapshotFileSize) {
		return nil, fmt.Errorf("%w: file size %d", ErrSnapshotTooLarge, info.Size())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSnapshotFileSize {
		return nil, fmt.Errorf("%w: file size %d", ErrSnapshotTooLarge, len(data))
	}
	return DecodeSnapshotRecord(data, expectedMarkets, expectedMaxIdempotencyEntries)
}
