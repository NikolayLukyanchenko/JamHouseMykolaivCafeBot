package models

import "time"

const (
	RoleSeller     = "seller"
	RoleSellerHead = "seller_head"
	RoleAdmin      = "admin"

	PaymentCash = "cash"
	PaymentCard = "card"
	// PaymentFree is "🎁 Безоплатно": on the house. The sale brings no
	// revenue, but its items are written off and their cost is counted.
	PaymentFree = "free"

	CategoryDrinks = "Напої"
	CategoryFood   = "Їжа"
	CategorySweets = "Солодощі"
)

type User struct {
	UserID    int64
	Username  string
	FullName  string
	Role      string
	CreatedAt time.Time
}

type Product struct {
	ID        int64
	Name      string
	Category  string
	CostPrice float64
	SellPrice float64
	Unit      string
	Stock     float64
	IsActive  bool
	// FreeAllowed marks products that may be given away with "🎁 Безоплатно"
	// (coffee and its add-ons).
	FreeAllowed bool
	CreatedAt   time.Time
}

type Sale struct {
	ID            int64
	UserID        int64
	Total         float64
	CostTotal     float64
	PaymentMethod string
	CreatedAt     time.Time
}

type SaleItem struct {
	ID        int64
	SaleID    int64
	ProductID int64
	Name      string
	Qty       float64
	SellPrice float64
	CostPrice float64
}

type OrderItem struct {
	ProductID   int64
	Name        string
	Category    string
	Qty         float64
	SellPrice   float64
	CostPrice   float64
	Unit        string
	FreeAllowed bool
}

type UserSalesSummary struct {
	CashTotal  float64
	CardTotal  float64
	GrandTotal float64
	Checks     int // paid checks
	FreeChecks int
	Items      []DailyReportItem
}

type DailyReport struct {
	Date         time.Time
	CashRevenue  float64
	CardRevenue  float64
	TotalRevenue float64
	CostTotal    float64
	Profit       float64
	Checks       int // paid checks; free ones are counted in FreeChecks
	Items        []DailyReportItem
	Sellers      []SellerSummary
	// "🎁 Безоплатно" checks: no revenue, their cost is part of CostTotal.
	FreeChecks int
	FreeCost   float64
	// Checks cancelled with "↩️ Скасувати чек" for sales of that day; they
	// are not part of the totals above.
	VoidedChecks int
	VoidedTotal  float64
}

type DailyReportItem struct {
	ProductID int64
	Name      string
	Category  string
	Unit      string
	Qty       float64
	Revenue   float64
	Cost      float64
}

// SellerSummary is one seller's share of a day's sales.
type SellerSummary struct {
	UserID int64
	Name   string
	Checks int
	Cash   float64
	Card   float64
	Total  float64
	Free   int // "🎁 Безоплатно" checks
}

func Categories() []string {
	return []string{CategoryDrinks, CategoryFood, CategorySweets}
}

// PurchaseItem is a position from the admin-managed list that staff can tap
// when composing a purchase request.
type PurchaseItem struct {
	ID        int64
	Name      string
	Unit      string
	CreatedAt time.Time
}

// SaleCheck is one sale (check) with its items, for check lists in reports.
type SaleCheck struct {
	ID            int64
	UserID        int64
	SellerName    string
	Total         float64
	PaymentMethod string
	CreatedAt     time.Time // local time
	Items         []SaleItem
}

// Bundle is a checkout shortcut: one button that adds several products to
// the order. It exists only on the checkout screen; sales, stock and reports
// see the individual products.
type Bundle struct {
	ID    int64
	Name  string
	Items []BundleItem
}

// BundleItem is one product of a bundle with the product's current data.
type BundleItem struct {
	Product Product
	Qty     int
}

// Price is the sum of the components' current prices.
func (b Bundle) Price() float64 {
	var total float64
	for _, item := range b.Items {
		total += item.Product.SellPrice * float64(item.Qty)
	}
	return total
}

// StockReceipt is one replenishment from the receipt log ("журнал приходів").
type StockReceipt struct {
	ID          int64
	ProductID   int64
	ProductName string
	Unit        string
	Qty         float64
	UnitCost    float64 // purchase price per unit
	StockBefore float64
	CostBefore  float64
	CostAfter   float64 // weighted average after the receipt
	UserID      int64
	UserName    string
	CreatedAt   time.Time // local time
}

// MonthlyReport is the report for one calendar month.
type MonthlyReport struct {
	Month   time.Time   // first day of the month, local time
	Summary DailyReport // totals, items and sellers for the whole month
	Days    []DayTotal  // days with sales, in order
	// PurchaseTotal is the sum of stock receipts in the month. The receipt
	// log exists only since ReceiptsSince (zero if it is still empty).
	PurchaseTotal float64
	ReceiptsSince time.Time
}

// DayTotal is one day's revenue within a monthly report.
type DayTotal struct {
	Date    time.Time
	Revenue float64
	Checks  int
}
