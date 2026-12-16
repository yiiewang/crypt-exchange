package engine_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/engine"
)

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng := engine.NewEngine()
	t.Cleanup(eng.Close)
	return eng
}

func placeLimit(t *testing.T, eng *engine.Engine, market engine.Market, bid bool, price, size float64) {
	t.Helper()
	_, err := eng.Submit(context.Background(), engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:   engine.LimitOrder,
			Bid:    bid,
			Price:  price,
			Size:   size,
			Market: market,
		},
	})
	if err != nil {
		t.Fatalf("place limit order failed: %v", err)
	}
}

func getBook(t *testing.T, eng *engine.Engine, market engine.Market) engine.BookSnapshot {
	t.Helper()
	res, err := eng.Submit(context.Background(), engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: market},
	})
	if err != nil {
		t.Fatalf("get book failed: %v", err)
	}
	if res.Book == nil {
		t.Fatal("get book returned nil snapshot")
	}
	return *res.Book
}

func TestEngineConcurrentPlaceLimitOrders(t *testing.T) {
	eng := newTestEngine(t)
	const n = 50

	var wg sync.WaitGroup
	errs := make(chan error, n)
	seqs := make(chan uint64, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := eng.Submit(context.Background(), engine.Command{
				Type: engine.CmdPlaceOrder,
				Place: &engine.PlaceOrderArgs{
					Type:   engine.LimitOrder,
					Bid:    true,
					Price:  10_000,
					Size:   1,
					Market: engine.MarketETH,
				},
			})
			if err != nil {
				errs <- err
				return
			}
			if res.Sequence == 0 {
				errs <- fmt.Errorf("expected non-zero sequence")
				return
			}
			seqs <- res.Sequence
		}()
	}
	wg.Wait()
	close(errs)
	close(seqs)

	for err := range errs {
		t.Fatalf("concurrent place failed: %v", err)
	}

	seen := make(map[uint64]bool, n)
	for seq := range seqs {
		if seen[seq] {
			t.Fatalf("duplicate sequence %d", seq)
		}
		seen[seq] = true
	}
	for i := uint64(1); i <= n; i++ {
		if !seen[i] {
			t.Fatalf("missing sequence %d", i)
		}
	}

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != n {
		t.Fatalf("bids len = %d, want %d", len(book.Bids), n)
	}
	if book.TotalBidVolume != float64(n) {
		t.Fatalf("total bid volume = %v, want %d", book.TotalBidVolume, n)
	}
	if len(book.Asks) != 0 || book.TotalAskVolume != 0 {
		t.Fatalf("unexpected asks: len=%d volume=%v", len(book.Asks), book.TotalAskVolume)
	}
}

func TestEngineConcurrentCancelOrders(t *testing.T) {
	eng := newTestEngine(t)
	const n = 20

	for i := 0; i < n; i++ {
		placeLimit(t, eng, engine.MarketETH, true, 10_000, 1)
	}
	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != n {
		t.Fatalf("bids len = %d, want %d", len(book.Bids), n)
	}
	ids := make([]int64, 0, n)
	for _, order := range book.Bids {
		ids = append(ids, order.ID)
	}

	var wg sync.WaitGroup
	errs := make(chan error, n)
	seqs := make(chan uint64, n)

	for _, id := range ids {
		id := id
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := eng.Submit(context.Background(), engine.Command{
				Type: engine.CmdCancelOrder,
				Cancel: &engine.CancelOrderArgs{
					Market:  engine.MarketETH,
					OrderID: id,
				},
			})
			if err != nil {
				errs <- fmt.Errorf("cancel %d: %w", id, err)
				return
			}
			if res.Sequence == 0 {
				errs <- fmt.Errorf("cancel %d: zero sequence", id)
				return
			}
			seqs <- res.Sequence
		}()
	}
	wg.Wait()
	close(errs)
	close(seqs)

	for err := range errs {
		t.Fatal(err)
	}
	seen := make(map[uint64]bool, n)
	for seq := range seqs {
		if seen[seq] {
			t.Fatalf("duplicate sequence %d", seq)
		}
		seen[seq] = true
	}
	if len(seen) != n {
		t.Fatalf("successful cancels = %d, want %d", len(seen), n)
	}

	book = getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 0 || book.TotalBidVolume != 0 {
		t.Fatalf("book not empty after cancels: bids=%d volume=%v", len(book.Bids), book.TotalBidVolume)
	}
}

func TestEngineDuplicateCancel(t *testing.T) {
	eng := newTestEngine(t)
	placeLimit(t, eng, engine.MarketETH, true, 10_000, 10)

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 1 {
		t.Fatalf("bids len = %d, want 1", len(book.Bids))
	}
	orderID := book.Bids[0].ID

	cancelCmd := engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:  engine.MarketETH,
			OrderID: orderID,
		},
	}

	res, err := eng.Submit(context.Background(), cancelCmd)
	if err != nil {
		t.Fatalf("first cancel failed: %v", err)
	}
	if res.Sequence == 0 {
		t.Fatal("first cancel sequence is zero")
	}

	_, err = eng.Submit(context.Background(), cancelCmd)
	if !errors.Is(err, engine.ErrOrderNotFound) {
		t.Fatalf("second cancel error = %v, want %v", err, engine.ErrOrderNotFound)
	}

	book = getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 0 || book.TotalBidVolume != 0 {
		t.Fatalf("book not empty after duplicate cancel: bids=%d volume=%v", len(book.Bids), book.TotalBidVolume)
	}
}

func TestEngineCancelAndNewOrderConcurrentOrdering(t *testing.T) {
	for iter := 0; iter < 20; iter++ {
		t.Run(fmt.Sprintf("iter-%d", iter), func(t *testing.T) {
			eng := engine.NewEngine()
			defer eng.Close()

			placeLimit(t, eng, engine.MarketETH, false, 10_000, 10)
			book := getBook(t, eng, engine.MarketETH)
			if len(book.Asks) != 1 {
				t.Fatalf("asks len = %d, want 1", len(book.Asks))
			}
			sellID := book.Asks[0].ID

			cancelCmd := engine.Command{
				Type: engine.CmdCancelOrder,
				Cancel: &engine.CancelOrderArgs{
					Market:  engine.MarketETH,
					OrderID: sellID,
				},
			}
			marketCmd := engine.Command{
				Type: engine.CmdPlaceOrder,
				Place: &engine.PlaceOrderArgs{
					Type:   engine.MarketOrder,
					Bid:    true,
					Size:   10,
					Market: engine.MarketETH,
				},
			}

			var (
				wg        sync.WaitGroup
				cancelRes engine.Reply
				cancelErr error
				marketRes engine.Reply
				marketErr error
				start     = make(chan struct{})
			)
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				cancelRes, cancelErr = eng.Submit(context.Background(), cancelCmd)
			}()
			go func() {
				defer wg.Done()
				<-start
				marketRes, marketErr = eng.Submit(context.Background(), marketCmd)
			}()
			close(start)
			wg.Wait()

			switch {
			case cancelErr == nil:
				// Cancel was processed first; the market order must find no liquidity.
				if cancelRes.Sequence == 0 {
					t.Fatal("cancel succeeded with zero sequence")
				}
				if !errors.Is(marketErr, engine.ErrInsufficientLiquidity) {
					t.Fatalf("cancel succeeded, market order err = %v, want %v", marketErr, engine.ErrInsufficientLiquidity)
				}
			case errors.Is(cancelErr, engine.ErrOrderNotFound):
				// Market order was processed first and consumed the resting ask.
				if marketErr != nil {
					t.Fatalf("cancel got ErrOrderNotFound but market order failed: %v", marketErr)
				}
				if marketRes.Sequence == 0 {
					t.Fatal("market order succeeded with zero sequence")
				}
				if len(marketRes.Matches) != 1 {
					t.Fatalf("matches len = %d, want 1", len(marketRes.Matches))
				}
				if marketRes.Matches[0].Price != 10_000 || marketRes.Matches[0].Size != 10 {
					t.Fatalf("unexpected match: %+v", marketRes.Matches[0])
				}
			default:
				t.Fatalf("unexpected cancel err = %v (market err = %v)", cancelErr, marketErr)
			}

			book = getBook(t, eng, engine.MarketETH)
			if len(book.Asks) != 0 || len(book.Bids) != 0 {
				t.Fatalf("book not empty: asks=%d bids=%d", len(book.Asks), len(book.Bids))
			}
			if book.TotalAskVolume != 0 || book.TotalBidVolume != 0 {
				t.Fatalf("book volume not zero: ask=%v bid=%v", book.TotalAskVolume, book.TotalBidVolume)
			}
		})
	}
}

func TestEnginePlaceAndGetBookConcurrent(t *testing.T) {
	eng := newTestEngine(t)
	const writers = 30
	const readers = 30
	const queriesPerReader = 10

	var wg sync.WaitGroup
	errs := make(chan error, writers+readers)

	for i := 0; i < writers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := eng.Submit(context.Background(), engine.Command{
				Type: engine.CmdPlaceOrder,
				Place: &engine.PlaceOrderArgs{
					Type:   engine.LimitOrder,
					Bid:    true,
					Price:  float64(10_000 + i),
					Size:   1,
					Market: engine.MarketETH,
				},
			})
			if err != nil {
				errs <- fmt.Errorf("place: %w", err)
			}
		}()
	}

	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < queriesPerReader; j++ {
				res, err := eng.Submit(context.Background(), engine.Command{
					Type:    engine.CmdGetBook,
					GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
				})
				if err != nil {
					errs <- fmt.Errorf("get book: %w", err)
					return
				}
				book := res.Book
				if book == nil {
					errs <- fmt.Errorf("nil book snapshot")
					return
				}

				var askSum, bidSum float64
				for _, order := range book.Asks {
					if order.Size <= 0 {
						errs <- fmt.Errorf("non-positive ask size: %v", order.Size)
						return
					}
					askSum += order.Size
				}
				for _, order := range book.Bids {
					if order.Size <= 0 {
						errs <- fmt.Errorf("non-positive bid size: %v", order.Size)
						return
					}
					bidSum += order.Size
				}
				if askSum != book.TotalAskVolume || bidSum != book.TotalBidVolume {
					errs <- fmt.Errorf("inconsistent snapshot: askSum=%v totalAsk=%v bidSum=%v totalBid=%v",
						askSum, book.TotalAskVolume, bidSum, book.TotalBidVolume)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != writers {
		t.Fatalf("bids len = %d, want %d", len(book.Bids), writers)
	}
	if book.TotalBidVolume != float64(writers) {
		t.Fatalf("total bid volume = %v, want %d", book.TotalBidVolume, writers)
	}
}

func TestEngineSubmitAfterClose(t *testing.T) {
	eng := engine.NewEngine()
	eng.Close()
	eng.Close()

	cmds := []engine.Command{
		{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type:   engine.LimitOrder,
				Bid:    true,
				Price:  10_000,
				Size:   1,
				Market: engine.MarketETH,
			},
		},
		{
			Type: engine.CmdCancelOrder,
			Cancel: &engine.CancelOrderArgs{
				Market:  engine.MarketETH,
				OrderID: 1,
			},
		},
		{
			Type:    engine.CmdGetBook,
			GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
		},
	}

	for _, cmd := range cmds {
		if _, err := eng.Submit(context.Background(), cmd); !errors.Is(err, engine.ErrEngineClosed) {
			t.Fatalf("Submit after close error = %v, want %v", err, engine.ErrEngineClosed)
		}
	}

	reply := make(chan engine.Reply, 1)
	err := eng.Enqueue(engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
		Reply:   reply,
	})
	if !errors.Is(err, engine.ErrEngineClosed) {
		t.Fatalf("Enqueue after close error = %v, want %v", err, engine.ErrEngineClosed)
	}
}

func TestEngineSnapshotIsolation(t *testing.T) {
	eng := newTestEngine(t)
	placeLimit(t, eng, engine.MarketETH, true, 10_000, 10)

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 1 || book.Bids[0].Size != 10 {
		t.Fatalf("unexpected initial book: %+v", book)
	}

	book.Bids[0].Size = 999
	book.Bids[0].ID = 0
	book.TotalBidVolume = 999

	fresh := getBook(t, eng, engine.MarketETH)
	if len(fresh.Bids) != 1 {
		t.Fatalf("bids len = %d, want 1", len(fresh.Bids))
	}
	if fresh.Bids[0].Size != 10 || fresh.Bids[0].ID == 0 || fresh.TotalBidVolume != 10 {
		t.Fatalf("snapshot mutation leaked into engine: %+v", fresh)
	}
}

func TestEngineConcurrentSubmitAndClose(t *testing.T) {
	eng := engine.NewEngine()
	const workers = 20
	const perWorker = 50

	start := make(chan struct{})
	errs := make(chan error, workers*perWorker)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < perWorker; j++ {
				_, err := eng.Submit(context.Background(), engine.Command{
					Type:    engine.CmdGetBook,
					GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
				})
				if err != nil && !errors.Is(err, engine.ErrEngineClosed) {
					select {
					case errs <- err:
					default:
					}
					return
				}
			}
		}()
	}

	closed := make(chan struct{})
	go func() {
		<-start
		eng.Close()
		close(closed)
	}()
	close(start)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for submitters during Close")
	}
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Close to return")
	}

	close(errs)
	for err := range errs {
		t.Fatalf("unexpected submit error during close: %v", err)
	}

	if _, err := eng.Submit(context.Background(), engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
	}); !errors.Is(err, engine.ErrEngineClosed) {
		t.Fatalf("Submit after Close error = %v, want %v", err, engine.ErrEngineClosed)
	}
}

func TestEngineCloseDrainsQueuedCommands(t *testing.T) {
	eng := engine.NewEngine()
	const n = 50

	replies := make([]chan engine.Reply, n)
	for i := 0; i < n; i++ {
		replies[i] = make(chan engine.Reply, 1)
		err := eng.Enqueue(engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type:   engine.LimitOrder,
				Bid:    true,
				Price:  10_000,
				Size:   1,
				Market: engine.MarketETH,
			},
			Reply: replies[i],
		})
		if err != nil {
			t.Fatalf("enqueue %d: %v", i, err)
		}
	}

	eng.Close()

	for i, ch := range replies {
		select {
		case res := <-ch:
			if res.Err != nil {
				t.Fatalf("command %d failed: %v", i, res.Err)
			}
			if res.Sequence == 0 {
				t.Fatalf("command %d has zero sequence", i)
			}
		default:
			t.Fatalf("command %d was not processed before Close returned", i)
		}
	}
}

func TestEngineClientCancelDoesNotAbortEnqueuedCommand(t *testing.T) {
	eng := newTestEngine(t)

	ctx, cancel := context.WithCancel(context.Background())
	reply := make(chan engine.Reply, 1)

	err := eng.Enqueue(engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:   engine.LimitOrder,
			Bid:    true,
			Price:  10_000,
			Size:   5,
			Market: engine.MarketETH,
		},
		Reply: reply,
	})
	if err != nil {
		t.Fatalf("enqueue failed: %v", err)
	}

	// Simulate the client disconnecting after the command was enqueued.
	cancel()

	res, waitErr := eng.Wait(ctx, reply)
	switch {
	case waitErr == nil:
		if res.Err != nil {
			t.Fatalf("enqueued command failed: %v", res.Err)
		}
		if res.Sequence == 0 {
			t.Fatal("expected non-zero sequence")
		}
	case errors.Is(waitErr, context.Canceled):
		select {
		case res = <-reply:
			if res.Err != nil {
				t.Fatalf("enqueued command failed: %v", res.Err)
			}
			if res.Sequence == 0 {
				t.Fatal("expected non-zero sequence")
			}
		case <-time.After(time.Second):
			t.Fatal("engine did not complete enqueued command after waiter cancelled")
		}
	default:
		t.Fatalf("Wait error = %v, want context.Canceled or reply", waitErr)
	}

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 1 || book.TotalBidVolume != 5 {
		t.Fatalf("command was not applied: bids=%d volume=%v", len(book.Bids), book.TotalBidVolume)
	}
}

func TestEngineMarketOrderMultiLevel(t *testing.T) {
	eng := newTestEngine(t)

	placeLimit(t, eng, engine.MarketETH, false, 10_000, 10)
	placeLimit(t, eng, engine.MarketETH, false, 11_000, 5)

	res, err := eng.Submit(context.Background(), engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:   engine.MarketOrder,
			Bid:    true,
			Size:   12,
			Market: engine.MarketETH,
		},
	})
	if err != nil {
		t.Fatalf("market order failed: %v", err)
	}
	if res.Sequence == 0 {
		t.Fatal("expected non-zero sequence")
	}
	if len(res.Matches) != 2 {
		t.Fatalf("matches len = %d, want 2", len(res.Matches))
	}
	if res.Matches[0].Price != 10_000 || res.Matches[0].Size != 10 {
		t.Fatalf("first match = %+v, want price=10000 size=10", res.Matches[0])
	}
	if res.Matches[1].Price != 11_000 || res.Matches[1].Size != 2 {
		t.Fatalf("second match = %+v, want price=11000 size=2", res.Matches[1])
	}

	book := getBook(t, eng, engine.MarketETH)
	if len(book.Bids) != 0 || book.TotalBidVolume != 0 {
		t.Fatalf("unexpected bids: len=%d volume=%v", len(book.Bids), book.TotalBidVolume)
	}
	if len(book.Asks) != 1 {
		t.Fatalf("asks len = %d, want 1", len(book.Asks))
	}
	if book.Asks[0].Price != 11_000 || book.Asks[0].Size != 3 {
		t.Fatalf("remaining ask = %+v, want price=11000 size=3", book.Asks[0])
	}
	if book.TotalAskVolume != 3 {
		t.Fatalf("total ask volume = %v, want 3", book.TotalAskVolume)
	}
}
