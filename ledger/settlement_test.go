package ledger

import (
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestCalcFPrecisionAndFloor(t *testing.T) {
	value, err := calcF(100, 5, 100000000, 100, 100)
	if err != nil || value != 5000000 {
		t.Fatalf("calcF = %d, %v", value, err)
	}
	value, err = calcF(3, 1, 1, 2, 2)
	if err != nil || value != 0 {
		t.Fatalf("floor calcF = %d, %v", value, err)
	}
	value, err = calcF(10, 0, 1, 1, 1)
	if err != nil || value != 0 {
		t.Fatalf("zero qty calcF = %d, %v", value, err)
	}
	if _, err := calcF(-1, 1, 1, 1, 1); err == nil {
		t.Fatal("expected negative price error")
	}
}

func TestJournalPostingsMatch(t *testing.T) {
	postings := []Posting{
		{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "USDT", Direction: wal.DirectionDebit, Amount: 100},
		{AccountID: 2, LedgerAccountCode: wal.LedgerUserReserved, AssetID: "USDT", Direction: wal.DirectionCredit, Amount: 100},
	}
	journal := Journal{Postings: postings}
	if !journalPostingsMatch(journal, postings) {
		t.Fatal("expected postings match")
	}
	bad := append([]Posting(nil), postings...)
	bad[1].AccountID = 3
	if journalPostingsMatch(journal, bad) {
		t.Fatal("expected postings mismatch")
	}
}
