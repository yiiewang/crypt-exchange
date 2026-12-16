// Package orderbook 提供订单簿数据结构及限价单、市价单的基础撮合操作。
package orderbook

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// Match 表示一笔成交记录，包含买卖双方订单、成交数量及成交价格。
type Match struct {
	Ask        *Order  // 卖方订单
	Bid        *Order  // 买方订单
	SizeFilled float64 // 本次成交数量
	Price      float64 // 成交价格（取当前撮合档位的价格）
}

// Order 表示一笔订单。Size 为剩余未成交数量，撮合或撤单时会被原地修改。
type Order struct {
	Id        int64   // 订单标识（当前由随机数生成）
	Size      float64 // 剩余未成交数量
	Bid       bool    // 是否为买单
	Limit     *Limit  // 所属价格档位，移出档位后为 nil
	Timestamp int64   // 创建时间（Unix 毫秒），用于同档挂单排序
}

// String 返回订单剩余数量的字符串表示。
func (o *Order) String() string {
	return fmt.Sprintf("size: %.2f", o.Size)
}

// IsFilled 判断订单是否已完全成交（剩余数量为 0）。
func (o *Order) IsFilled() bool {
	return o.Size == 0
}

// NewOrder 创建一笔订单；Size 为初始数量，ID 当前随机生成，时间戳取当前 Unix 毫秒。
func NewOrder(bid bool, size float64) *Order {
	return &Order{
		// fixme: rand is not good enough
		Id:        int64(rand.Intn(1000000)),
		Size:      size,
		Bid:       bid,
		Limit:     &Limit{},
		Timestamp: time.Now().UnixMilli(),
	}
}

// Orders 为同档挂单切片，实现 sort.Interface 以便按时间排序。
type Orders []*Order

// Len 返回订单数量。
func (o Orders) Len() int {
	return len(o)
}

// Swap 交换两个位置的订单。
func (o Orders) Swap(i, j int) {
	o[i], o[j] = o[j], o[i]
}

// Less 按订单创建时间升序比较，用于优先撮合更早的挂单。
func (o Orders) Less(i, j int) bool {
	return o[i].Timestamp < o[j].Timestamp
}

type (
	// Limit 表示某个价格档位及其挂单列表与总挂单数量。
	Limit struct {
		Price       float64 // 档位价格
		Orders      Orders  // 该档位下的挂单列表
		TotalVolume float64 // 该档位所有挂单剩余数量之和
	}
	// limits 为价格档位切片，供 ByBestAsk / ByBestBid 排序使用。
	limits []*Limit
)

//func (l *Limit) String() string {
//	return fmt.Sprintf("[price: %.2f | volume: %.2f]", l.Price, l.TotalVolume)
//}

// AddOrder 将订单挂入当前档位，并累加档位总数量。
func (l *Limit) AddOrder(order *Order) {
	order.Limit = l
	l.Orders = append(l.Orders, order)
	l.TotalVolume += order.Size
}

// DeleteOrder 从当前档位删除指定订单：采用末位替换法移除元素并重新排序，
// 同时将订单的 Limit 置为 nil 并扣减档位 TotalVolume。
// 注意：即使档位中未找到该订单，也会执行 Limit 置 nil 与 TotalVolume 扣减。
func (l *Limit) DeleteOrder(order *Order) {
	for i := 0; i < len(l.Orders); i++ {
		if l.Orders[i] == order {
			// 方法 1: 使用 append 删除元素
			// l.Orders = append(l.Orders[:i], l.Orders[i+1:]...)

			// 方法 2: 替换删除法
			l.Orders[i] = l.Orders[len(l.Orders)-1]
			l.Orders = l.Orders[:len(l.Orders)-1]
			break
		}
	}

	order.Limit = nil
	l.TotalVolume -= order.Size

	// resort the whole resting orders
	sort.Sort(l.Orders)
}

// Fill 使用 taker 订单 o 依次撮合当前档位内的挂单（按 Orders 顺序）。
// 撮合过程中原地扣减双方剩余数量、更新档位 TotalVolume，并移除已完全成交的挂单；
// taker 完全成交时提前结束。返回当前档位内产生的成交记录。
func (l *Limit) Fill(o *Order) []Match {
	var (
		matches        []Match
		ordersToDelete []*Order
	)

	for _, order := range l.Orders {
		match := l.fillOrder(order, o)
		matches = append(matches, match)

		l.TotalVolume -= match.SizeFilled

		if order.IsFilled() {
			ordersToDelete = append(ordersToDelete, order)
		}

		if o.IsFilled() {
			break
		}
	}

	for _, order := range ordersToDelete {
		l.DeleteOrder(order)
	}

	return matches
}

// fillOrder 对两笔订单执行一次撮合：按双方剩余数量的较小值成交，
// 原地更新两笔订单的 Size，并返回带买卖方向与当前档位价格的 Match。
func (l *Limit) fillOrder(a, b *Order) Match {
	var (
		bid        *Order
		ask        *Order
		sizeFilled float64
	)

	if a.Bid {
		bid = a
		ask = b
	} else {
		bid = b
		ask = a
	}

	if a.Size > b.Size {
		a.Size -= b.Size
		sizeFilled = b.Size
		b.Size = 0.0
	} else {
		b.Size -= a.Size
		sizeFilled = a.Size
		a.Size = 0.0
	}

	return Match{
		Ask:        ask,
		Bid:        bid,
		SizeFilled: sizeFilled,
		Price:      l.Price,
	}
}

// NewLimit 创建指定价格的空档位。
func NewLimit(price float64) *Limit {
	return &Limit{
		Price:  price,
		Orders: []*Order{},
	}
}

// ByBestAsk 实现 sort.Interface，使卖盘档位按价格从低到高排序（最优卖价在前）。
type ByBestAsk struct {
	limits
}

// Len 返回卖盘档位数量。
func (a ByBestAsk) Len() int {
	return len(a.limits)
}

// Swap 交换两个卖盘档位。
func (a ByBestAsk) Swap(i, j int) {
	a.limits[i], a.limits[j] = a.limits[j], a.limits[i]
}

// Less 按档位价格升序比较。
func (a ByBestAsk) Less(i, j int) bool {
	return a.limits[i].Price < a.limits[j].Price
}

// ByBestBid 实现 sort.Interface，使买盘档位按价格从高到低排序（最优买价在前）。
type ByBestBid struct {
	limits
}

// Len 返回买盘档位数量。
func (b ByBestBid) Len() int {
	return len(b.limits)
}

// Swap 交换两个买盘档位。
func (b ByBestBid) Swap(i, j int) {
	b.limits[i], b.limits[j] = b.limits[j], b.limits[i]
}

// Less 按档位价格降序比较。
func (b ByBestBid) Less(i, j int) bool {
	return b.limits[i].Price > b.limits[j].Price
}

// Orderbook 维护买卖两侧价格档位与订单索引。
// 当前实现未内置锁，外部需保证串行访问（如由单写者 Engine 独占）。
type Orderbook struct {
	asks []*Limit // 卖单档位
	bids []*Limit // 买单档位

	AskLimits map[float64]*Limit // 价格 -> 卖单档位索引
	BidLimits map[float64]*Limit // 价格 -> 买单档位索引

	Orders map[int64]*Order // 订单 ID -> 订单索引
}

// CancelOrder 从订单所属档位移除该订单，并从 Orders 索引中删除。
// 调用方需保证 o 非空且 o.Limit 非 nil。
func (ob *Orderbook) CancelOrder(o *Order) error {
	limit := o.Limit
	limit.DeleteOrder(o)
	delete(ob.Orders, o.Id)
	return nil
}

// PlaceMarketOrder 使用市价单 o 逐档撮合对手盘：买单消耗卖盘，卖单消耗买盘。
// 撮合前检查对手盘总量是否足够，不足时 panic；每档成交会立即修改订单簿并清理空档位；
// taker 完全成交后立即停止遍历后续档位。返回按价格优先级产生的成交记录。
func (ob *Orderbook) PlaceMarketOrder(o *Order) []Match {
	var matches []Match

	if o.Bid {
		// 买单：消耗卖盘档位（价格从低到高）
		if o.Size > ob.AskTotalVolume() {
			panic(fmt.Errorf("not enough volume [size: %.2f] for market order [size: %.2f]",
				ob.AskTotalVolume(), o.Size))
		}

		for _, limit := range ob.Asks() {
			limitMatches := limit.Fill(o)
			matches = append(matches, limitMatches...)

			if len(limit.Orders) == 0 {
				ob.clearLimit(false, limit)
			}
			if o.IsFilled() {
				break
			}
		}
	} else {
		// 卖单：消耗买盘档位（价格从高到低）
		if o.Size > ob.BitTotalVolume() {
			panic(fmt.Errorf("not enough volume [size: %.2f] for market order [size: %.2f]",
				ob.BitTotalVolume(), o.Size))
		}

		for _, limit := range ob.Bids() {
			limitMatches := limit.Fill(o)
			matches = append(matches, limitMatches...)

			if len(limit.Orders) == 0 {
				ob.clearLimit(true, limit)
			}
			if o.IsFilled() {
				break
			}
		}
	}
	return matches
}

// PlaceLimitOrder 将限价单挂入对应价格档位（档位不存在时自动创建），
// 并登记到 Orders 索引中。当前实现不主动与对手盘撮合。
func (ob *Orderbook) PlaceLimitOrder(price float64, o *Order) {
	var limit *Limit

	if o.Bid {
		limit = ob.BidLimits[price]
	} else {
		limit = ob.AskLimits[price]
	}

	if limit == nil {
		limit = NewLimit(price)
		if o.Bid {
			ob.bids = append(ob.bids, limit)
			ob.BidLimits[price] = limit
		} else {
			ob.asks = append(ob.asks, limit)
			ob.AskLimits[price] = limit
		}
	}

	ob.Orders[o.Id] = o
	limit.AddOrder(o)
	// TODO: do something
}

// clearLimit 从价格索引与档位切片中移除指定的空档位。
// bid 为 true 时清理买盘档位，否则清理卖盘档位。
func (ob *Orderbook) clearLimit(bid bool, l *Limit) {
	if bid {
		delete(ob.BidLimits, l.Price)
		for i := 0; i < len(ob.bids); i++ {
			if ob.bids[i] == l {
				ob.bids[i] = ob.bids[len(ob.bids)-1]
				ob.bids = ob.bids[:len(ob.bids)-1]
			}
		}
	} else {
		delete(ob.AskLimits, l.Price)
		for i := 0; i < len(ob.asks); i++ {
			if ob.asks[i] == l {
				ob.asks[i] = ob.asks[len(ob.asks)-1]
				ob.asks = ob.asks[:len(ob.asks)-1]
			}
		}
	}
}

// BitTotalVolume 返回买盘所有档位的总剩余数量（方法名保留历史拼写）。
func (ob *Orderbook) BitTotalVolume() float64 {
	totalVolume := 0.0

	for i := 0; i < len(ob.bids); i++ {
		totalVolume += ob.bids[i].TotalVolume
	}
	return totalVolume
}

// AskTotalVolume 返回卖盘所有档位的总剩余数量。
func (ob *Orderbook) AskTotalVolume() float64 {
	totalVolume := 0.0

	for i := 0; i < len(ob.asks); i++ {
		totalVolume += ob.asks[i].TotalVolume
	}
	return totalVolume
}

// Asks 将卖盘档位按价格升序原地排序，并返回底层切片引用（最优卖价在前）。
func (ob *Orderbook) Asks() []*Limit {
	sort.Sort(ByBestAsk{ob.asks})
	return ob.asks
}

// Bids 将买盘档位按价格降序原地排序，并返回底层切片引用（最优买价在前）。
func (ob *Orderbook) Bids() []*Limit {
	sort.Sort(ByBestBid{ob.bids})
	return ob.bids
}

// NewOrderbook 初始化一个空的订单簿及对应的买卖档位与订单索引。
func NewOrderbook() *Orderbook {
	return &Orderbook{
		asks:      []*Limit{},
		bids:      []*Limit{},
		AskLimits: make(map[float64]*Limit),
		BidLimits: make(map[float64]*Limit),
		Orders:    make(map[int64]*Order),
	}
}
