package ledger

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestRequestHashVectors(t *testing.T) {
	meta := RequestHashMeta{ClientID: "client-1", IdempotencyKey: "key-1", RequestID: "req-1"}
	got := PlaceLimitRequestHash(meta, "BTCUSDT", 1, wal.SideBid, 100000, 100, "c1")
	want := [32]byte{0x7e, 0xd0, 0x3e, 0x04, 0x00, 0x5a, 0x3d, 0x80, 0xdd, 0xa9, 0x9d, 0x61, 0x6a, 0x02, 0x05, 0xc0,
		0xfa, 0x8a, 0x0a, 0x5a, 0x9c, 0xb6, 0x4e, 0x81, 0xcd, 0x2b, 0x3d, 0x5b, 0x37, 0xc4, 0x76, 0x62}
	if got != want {
		t.Fatalf("V1 = %x, want %x", got, want)
	}
	meta2 := RequestHashMeta{ClientID: "client-2", IdempotencyKey: "key-2", RequestID: "req-2"}
	got2 := CancelRequestHash(meta2, "BTCUSDT", 1, 7)
	want2 := [32]byte{0x5e, 0xa8, 0xc3, 0x06, 0x54, 0xab, 0xa1, 0x02, 0xcd, 0xbe, 0xfc, 0xb0, 0x88, 0x00, 0x9d, 0xd1,
		0x46, 0x9f, 0x5f, 0xa0, 0x6a, 0x8e, 0xfe, 0xf9, 0x48, 0x3c, 0x87, 0x4a, 0x3d, 0x14, 0x43, 0x95}
	if got2 != want2 {
		t.Fatalf("V2 = %x, want %x", got2, want2)
	}
}

func TestMarketsConfigHashVectorsAndGenesis(t *testing.T) {
	binding := MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}
	gotBinding := binding.ConfigHash()
	wantBinding := [32]byte{0x98, 0x8e, 0xb8, 0x60, 0x60, 0x6e, 0x49, 0x92, 0xcb, 0xb9, 0x70, 0xc7, 0xf7, 0x76, 0x07, 0x62,
		0x9f, 0x15, 0x2c, 0xea, 0xeb, 0x0f, 0x47, 0xba, 0xf0, 0xd8, 0x68, 0x98, 0xec, 0x74, 0x97, 0x59}
	if gotBinding != wantBinding {
		t.Fatalf("binding hash = %x, want %x", gotBinding, wantBinding)
	}
	markets := map[string]MarketBinding{"BTCUSDT": binding}
	gotMarkets := MarketsConfigHash(markets)
	wantMarkets := [32]byte{0x69, 0x9d, 0x38, 0x32, 0xb0, 0x40, 0x89, 0xcc, 0x5d, 0x87, 0x69, 0x33, 0x64, 0x9e, 0xc2, 0x87,
		0xe7, 0xb6, 0x46, 0xa4, 0x1e, 0x1b, 0xa9, 0x9b, 0x7e, 0xb1, 0xaa, 0x59, 0x1e, 0x68, 0xe3, 0x19}
	if gotMarkets != wantMarkets {
		t.Fatalf("markets hash = %x, want %x", gotMarkets, wantMarkets)
	}
	genesis, err := NewGenesisState([]MarketBinding{binding}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if genesis.Control.ConfigHash != wantMarkets {
		t.Fatalf("genesis config hash = %x, want %x", genesis.Control.ConfigHash, wantMarkets)
	}
	if len(genesis.Accounts) != 0 || len(genesis.Assets) != 0 || len(genesis.Orderbooks) != 1 {
		t.Fatalf("genesis shape invalid")
	}
	if err := genesis.Cursors.ValidateState(genesis); err != nil {
		t.Fatalf("genesis cursors: %v", err)
	}
}

func TestCursorValidation(t *testing.T) {
	state := NewStateStore()
	state.Orders[1] = Order{OrderID: 1}
	state.Cursors.NextOrderID = 2
	if err := state.Cursors.ValidateState(state); err != nil {
		t.Fatalf("valid cursors: %v", err)
	}
	state.Cursors.NextOrderID = 3
	if err := state.Cursors.ValidateState(state); err == nil {
		t.Fatalf("expected gap rejection")
	}
}

type fz03ReferenceHasher struct {
	buf []byte
}

func newFZ03ReferenceHasher(command wal.CommandType, clientID, idempotencyKey, requestID string) *fz03ReferenceHasher {
	h := &fz03ReferenceHasher{buf: append([]byte(nil), []byte("CX3REQHASH1")...)}
	// Spec §4.2 common field order: commandType, clientId, idempotencyKey,
	// requestId, scope (scope equals commandType).
	h.str(string(command))
	h.str(clientID)
	h.str(idempotencyKey)
	h.str(requestID)
	h.str(string(command))
	return h
}

func (h *fz03ReferenceHasher) str(value string) *fz03ReferenceHasher {
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	h.buf = append(h.buf, length[:]...)
	h.buf = append(h.buf, []byte(value)...)
	return h
}

func (h *fz03ReferenceHasher) u64(value uint64) *fz03ReferenceHasher {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], value)
	h.buf = append(h.buf, encoded[:]...)
	return h
}

func (h *fz03ReferenceHasher) i64(value int64) *fz03ReferenceHasher {
	return h.u64(uint64(value))
}

func (h *fz03ReferenceHasher) sum() [32]byte {
	return sha256.Sum256(h.buf)
}

// TestStage36FZ03RequestHashVectors verifies the FZ-03 RequestHash canonical
// encoding independently: the fixed V1/V2 vectors match byte-for-byte, all 10
// command types match an independent SHA-256 encoder without reusing
// production hash helpers, and changing any metadata/business field changes the
// hash. It prevents map/JSON-order dependence or silent field omission.
func TestStage36FZ03RequestHashVectors(t *testing.T) {
	t.Run("fixed_spec_vectors", func(t *testing.T) {
		metaV1 := RequestHashMeta{ClientID: "client-1", IdempotencyKey: "key-1", RequestID: "req-1"}
		v1 := PlaceLimitRequestHash(metaV1, "BTCUSDT", 1, wal.SideBid, 100000, 100, "c1")
		if got := hex.EncodeToString(v1[:]); got != "7ed03e04005a3d80dda99d616a0205c0fa8a0a5a9cb64e81cd2b3d5b37c47662" {
			t.Fatalf("V1 hash = %s", got)
		}
		refV1 := newFZ03ReferenceHasher(wal.CommandPlaceLimit, "client-1", "key-1", "req-1")
		refV1.str("BTCUSDT").u64(1).str(string(wal.SideBid)).i64(100000).i64(100).str("c1")
		if refV1.sum() != v1 {
			t.Fatalf("independent V1 = %x, production = %x", refV1.sum(), v1)
		}

		metaV2 := RequestHashMeta{ClientID: "client-2", IdempotencyKey: "key-2", RequestID: "req-2"}
		v2 := CancelRequestHash(metaV2, "BTCUSDT", 1, 7)
		if got := hex.EncodeToString(v2[:]); got != "5ea8c30654aba102cdbefcb088009dd1469f5fa06a8efef9483c874a3d144395" {
			t.Fatalf("V2 hash = %s", got)
		}
		refV2 := newFZ03ReferenceHasher(wal.CommandCancel, "client-2", "key-2", "req-2")
		refV2.str("BTCUSDT").u64(1).u64(7)
		if refV2.sum() != v2 {
			t.Fatalf("independent V2 = %x, production = %x", refV2.sum(), v2)
		}
	})

	meta := RequestHashMeta{ClientID: "client-a", IdempotencyKey: "key-a", RequestID: "req-a"}
	type hashCase struct {
		name    string
		prod    [32]byte
		ref     [32]byte
		mutated [32]byte
	}
	makeCase := func(name string, prod, ref, mutated [32]byte) hashCase {
		return hashCase{name: name, prod: prod, ref: ref, mutated: mutated}
	}

	ref := newFZ03ReferenceHasher(wal.CommandPlaceLimit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("BTCUSDT").u64(1).str(string(wal.SideBid)).i64(100000).i64(100).str("c1")
	refMut := newFZ03ReferenceHasher(wal.CommandPlaceLimit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("BTCUSDT").u64(1).str(string(wal.SideBid)).i64(100001).i64(100).str("c1")
	placeLimitProd := PlaceLimitRequestHash(meta, "BTCUSDT", 1, wal.SideBid, 100000, 100, "c1")
	placeLimitMut := PlaceLimitRequestHash(meta, "BTCUSDT", 1, wal.SideBid, 100001, 100, "c1")
	if placeLimitProd == placeLimitMut {
		t.Fatal("PlaceLimit price change did not change hash")
	}

	ref = newFZ03ReferenceHasher(wal.CommandPlaceMarket, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("BTCUSDT").u64(1).str(string(wal.SideAsk)).i64(100).str("c2")
	refMut = newFZ03ReferenceHasher(wal.CommandPlaceMarket, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("BTCUSDT").u64(1).str(string(wal.SideAsk)).i64(101).str("c2")
	placeMarket := PlaceMarketRequestHash(meta, "BTCUSDT", 1, wal.SideAsk, 100, "c2")
	placeMarketMut := PlaceMarketRequestHash(meta, "BTCUSDT", 1, wal.SideAsk, 101, "c2")

	ref = newFZ03ReferenceHasher(wal.CommandCancel, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("BTCUSDT").u64(1).u64(7)
	refMut = newFZ03ReferenceHasher(wal.CommandCancel, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("BTCUSDT").u64(1).u64(8)
	cancel := CancelRequestHash(meta, "BTCUSDT", 1, 7)
	cancelMut := CancelRequestHash(meta, "BTCUSDT", 1, 8)

	ref = newFZ03ReferenceHasher(wal.CommandCreateAccount, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.u64(10).str(string(wal.AccountUser))
	refMut = newFZ03ReferenceHasher(wal.CommandCreateAccount, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.u64(10).str(string(wal.AccountSystem))
	createAccount := CreateAccountRequestHash(meta, 10, wal.AccountUser)
	createAccountMut := CreateAccountRequestHash(meta, 10, wal.AccountSystem)

	ref = newFZ03ReferenceHasher(wal.CommandChangeAccountStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.u64(10).str("ACTIVE").str("FROZEN").str("risk").str(string(wal.ActorSystem))
	refMut = newFZ03ReferenceHasher(wal.CommandChangeAccountStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.u64(10).str("ACTIVE").str("FROZEN").str("risk2").str(string(wal.ActorSystem))
	changeAccount := ChangeAccountStatusRequestHash(meta, 10, "ACTIVE", "FROZEN", "risk", wal.ActorSystem)
	changeAccountMut := ChangeAccountStatusRequestHash(meta, 10, "ACTIVE", "FROZEN", "risk2", wal.ActorSystem)

	ref = newFZ03ReferenceHasher(wal.CommandCreateAsset, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("BTC").u64(8)
	refMut = newFZ03ReferenceHasher(wal.CommandCreateAsset, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("BTC").u64(9)
	createAsset := CreateAssetRequestHash(meta, "BTC", 8)
	createAssetMut := CreateAssetRequestHash(meta, "BTC", 9)

	ref = newFZ03ReferenceHasher(wal.CommandChangeAssetStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("BTC").str("ACTIVE").str("DISABLED").str("maint")
	refMut = newFZ03ReferenceHasher(wal.CommandChangeAssetStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("BTC").str("ACTIVE").str("DISABLED").str("maint2")
	changeAsset := ChangeAssetStatusRequestHash(meta, "BTC", "ACTIVE", "DISABLED", "maint")
	changeAssetMut := ChangeAssetStatusRequestHash(meta, "BTC", "ACTIVE", "DISABLED", "maint2")

	ref = newFZ03ReferenceHasher(wal.CommandSimulatedCredit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.u64(1).str("BTC").i64(1000)
	refMut = newFZ03ReferenceHasher(wal.CommandSimulatedCredit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.u64(1).str("BTC").i64(1001)
	credit := SimulatedCreditRequestHash(meta, 1, "BTC", 1000)
	creditMut := SimulatedCreditRequestHash(meta, 1, "BTC", 1001)

	ref = newFZ03ReferenceHasher(wal.CommandPrepareFundsMode, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("prepare").str(string(wal.ActorSystem))
	refMut = newFZ03ReferenceHasher(wal.CommandPrepareFundsMode, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("prepare2").str(string(wal.ActorSystem))
	prepare := PrepareFundsModeRequestHash(meta, "prepare", wal.ActorSystem)
	prepareMut := PrepareFundsModeRequestHash(meta, "prepare2", wal.ActorSystem)

	ref = newFZ03ReferenceHasher(wal.CommandActivateFundsTrading, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	ref.str("activate").str(string(wal.ActorSystem))
	refMut = newFZ03ReferenceHasher(wal.CommandActivateFundsTrading, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	refMut.str("activate2").str(string(wal.ActorSystem))
	activate := ActivateFundsTradingRequestHash(meta, "activate", wal.ActorSystem)
	activateMut := ActivateFundsTradingRequestHash(meta, "activate2", wal.ActorSystem)

	metaRef := newFZ03ReferenceHasher(wal.CommandPlaceLimit, "client-b", meta.IdempotencyKey, meta.RequestID)
	metaRef.str("BTCUSDT").u64(1).str(string(wal.SideBid)).i64(100000).i64(100).str("c1")
	metaProd := PlaceLimitRequestHash(RequestHashMeta{ClientID: "client-b", IdempotencyKey: meta.IdempotencyKey, RequestID: meta.RequestID},
		"BTCUSDT", 1, wal.SideBid, 100000, 100, "c1")

	// Each reference value is fully expressed inline here to avoid reusing
	// production helpers for the canonical byte layout.
	refCases := []hashCase{
		makeCase("PLACE_LIMIT", placeLimitProd, newFZ03RefPlaceLimit(meta, "BTCUSDT", 1, wal.SideBid, 100000, 100, "c1"), placeLimitMut),
		makeCase("PLACE_MARKET", placeMarket, newFZ03RefPlaceMarket(meta, "BTCUSDT", 1, wal.SideAsk, 100, "c2"), placeMarketMut),
		makeCase("CANCEL", cancel, newFZ03RefCancel(meta, "BTCUSDT", 1, 7), cancelMut),
		makeCase("CREATE_ACCOUNT", createAccount, newFZ03RefCreateAccount(meta, 10, wal.AccountUser), createAccountMut),
		makeCase("CHANGE_ACCOUNT_STATUS", changeAccount, newFZ03RefChangeAccountStatus(meta, 10, "ACTIVE", "FROZEN", "risk", wal.ActorSystem), changeAccountMut),
		makeCase("CREATE_ASSET", createAsset, newFZ03RefCreateAsset(meta, "BTC", 8), createAssetMut),
		makeCase("CHANGE_ASSET_STATUS", changeAsset, newFZ03RefChangeAssetStatus(meta, "BTC", "ACTIVE", "DISABLED", "maint"), changeAssetMut),
		makeCase("SIMULATED_CREDIT", credit, newFZ03RefSimulatedCredit(meta, 1, "BTC", 1000), creditMut),
		makeCase("PREPARE_FUNDS_MODE", prepare, newFZ03RefPrepareFundsMode(meta, "prepare", wal.ActorSystem), prepareMut),
		makeCase("ACTIVATE_FUNDS_TRADING", activate, newFZ03RefActivateFundsTrading(meta, "activate", wal.ActorSystem), activateMut),
	}
	if len(refCases) != 10 {
		t.Fatalf("hash cases = %d, want 10", len(refCases))
	}
	for _, tc := range refCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.prod == ([32]byte{}) {
				t.Fatal("production hash is zero")
			}
			if tc.prod != tc.ref {
				t.Fatalf("production hash %x != independent %x", tc.prod, tc.ref)
			}
			if tc.prod == tc.mutated {
				t.Fatal("mutating a business field did not change the hash")
			}
		})
	}
	if metaProd != metaRef.sum() {
		t.Fatalf("clientId-sensitive hash = %x, independent = %x", metaProd, metaRef.sum())
	}

	if err := ValidateIdempotencyKey(IdempotencyKey{ClientID: "!", Scope: wal.CommandCreateAccount, Key: "~"}); err != nil {
		t.Fatalf("boundary key rejected: %v", err)
	}
}

func newFZ03RefPlaceLimit(meta RequestHashMeta, market string, accountID uint64, side wal.Side, price, qty int64, clientOrderID string) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandPlaceLimit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(market).u64(accountID).str(string(side)).i64(price).i64(qty).str(clientOrderID)
	return h.sum()
}

func newFZ03RefPlaceMarket(meta RequestHashMeta, market string, accountID uint64, side wal.Side, qty int64, clientOrderID string) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandPlaceMarket, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(market).u64(accountID).str(string(side)).i64(qty).str(clientOrderID)
	return h.sum()
}

func newFZ03RefCancel(meta RequestHashMeta, market string, accountID, orderID uint64) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandCancel, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(market).u64(accountID).u64(orderID)
	return h.sum()
}

func newFZ03RefCreateAccount(meta RequestHashMeta, accountID uint64, accountType wal.AccountType) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandCreateAccount, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.u64(accountID).str(string(accountType))
	return h.sum()
}

func newFZ03RefChangeAccountStatus(meta RequestHashMeta, accountID uint64, expectedStatus, newStatus, reason string, actor wal.Actor) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandChangeAccountStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.u64(accountID).str(expectedStatus).str(newStatus).str(reason).str(string(actor))
	return h.sum()
}

func newFZ03RefCreateAsset(meta RequestHashMeta, assetID string, scale uint8) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandCreateAsset, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(assetID).u64(uint64(scale))
	return h.sum()
}

func newFZ03RefChangeAssetStatus(meta RequestHashMeta, assetID, expectedStatus, newStatus, reason string) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandChangeAssetStatus, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(assetID).str(expectedStatus).str(newStatus).str(reason)
	return h.sum()
}

func newFZ03RefSimulatedCredit(meta RequestHashMeta, accountID uint64, assetID string, amount int64) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandSimulatedCredit, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.u64(accountID).str(assetID).i64(amount)
	return h.sum()
}

func newFZ03RefPrepareFundsMode(meta RequestHashMeta, reason string, actor wal.Actor) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandPrepareFundsMode, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(reason).str(string(actor))
	return h.sum()
}

func newFZ03RefActivateFundsTrading(meta RequestHashMeta, reason string, actor wal.Actor) [32]byte {
	h := newFZ03ReferenceHasher(wal.CommandActivateFundsTrading, meta.ClientID, meta.IdempotencyKey, meta.RequestID)
	h.str(reason).str(string(actor))
	return h.sum()
}
