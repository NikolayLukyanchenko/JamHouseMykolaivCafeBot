package reports

import (
	"fmt"
	"strings"
	"time"

	"github.com/NikolayLukyanchenko/JamHouseMykolaivCafeBot/models"
	"github.com/NikolayLukyanchenko/JamHouseMykolaivCafeBot/utils"
)

const otherCategory = "Інше"

func FormatDailyReport(report models.DailyReport) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("📊 Звіт за %s\n\n", report.Date.Format("02.01.2006")))
	if report.Checks == 0 && report.FreeChecks == 0 {
		b.WriteString("Продажів за цей день немає.")
		if report.VoidedChecks > 0 {
			b.WriteString("\n" + voidedLine(report))
		}
		return strings.TrimSpace(b.String())
	}

	writeTotals(&b, report)
	writeBreakdown(&b, report)
	return strings.TrimSpace(b.String())
}

// writeTotals writes revenue by payment, cost, profit with margin, checks and
// voided checks.
func writeTotals(b *strings.Builder, report models.DailyReport) {
	b.WriteString(fmt.Sprintf("💰 Виручка: %s\n", utils.FormatMoney(report.TotalRevenue)))
	b.WriteString(fmt.Sprintf("    💵 Готівка: %s\n", utils.FormatMoney(report.CashRevenue)))
	b.WriteString(fmt.Sprintf("    💳 Карта: %s\n", utils.FormatMoney(report.CardRevenue)))
	b.WriteString(fmt.Sprintf("📦 Собівартість: %s\n", utils.FormatMoney(report.CostTotal)))
	b.WriteString(fmt.Sprintf("📈 Прибуток: %s", utils.FormatMoney(report.Profit)))
	if report.TotalRevenue > 0 {
		b.WriteString(fmt.Sprintf(" (маржа %.0f%%)", report.Profit/report.TotalRevenue*100))
	}
	b.WriteString("\n")
	if report.Checks > 0 {
		b.WriteString(fmt.Sprintf("🧾 Чеків: %d, середній чек: %s\n", report.Checks, utils.FormatMoney(report.TotalRevenue/float64(report.Checks))))
	}
	if report.FreeChecks > 0 {
		b.WriteString(fmt.Sprintf("🎁 Безоплатно (за рахунок закладу): чеків %d, собівартість %s\n", report.FreeChecks, utils.FormatMoney(report.FreeCost)))
	}
	if report.VoidedChecks > 0 {
		b.WriteString(voidedLine(report))
	}
}

// writeBreakdown writes sold items by category and the per-seller summary.
func writeBreakdown(b *strings.Builder, report models.DailyReport) {
	b.WriteString("\n🛍 Продані товари\n")
	b.WriteString("(кількість · виручка · собівартість · прибуток)\n")
	writeItemsByCategory(b, report.Items, true)

	if len(report.Sellers) > 0 {
		b.WriteString("\n👥 По продавцях\n")
		for _, seller := range report.Sellers {
			name := seller.Name
			if name == "" {
				name = fmt.Sprintf("ID %d", seller.UserID)
			}
			line := fmt.Sprintf("• %s — %s, чеків: %d (💵 %s / 💳 %s)", name, utils.FormatMoney(seller.Total), seller.Checks, utils.FormatMoney(seller.Cash), utils.FormatMoney(seller.Card))
			if seller.Free > 0 {
				line += fmt.Sprintf(", 🎁 %d", seller.Free)
			}
			b.WriteString(line + "\n")
		}
	}
}

// FormatMonthlyReport renders the report for a calendar month.
func FormatMonthlyReport(r models.MonthlyReport, now time.Time) string {
	var b strings.Builder
	title := utils.MonthTitle(r.Month)
	if r.Month.Year() == now.Year() && r.Month.Month() == now.Month() {
		title += fmt.Sprintf(" (поточний, по %s)", now.Format("02.01"))
	}
	b.WriteString(fmt.Sprintf("📆 Звіт за %s\n\n", title))
	s := r.Summary
	if s.Checks == 0 && s.FreeChecks == 0 {
		b.WriteString("Продажів за цей місяць немає.\n")
		if s.VoidedChecks > 0 {
			b.WriteString(voidedLine(s))
		}
	} else {
		writeTotals(&b, s)
		b.WriteString(fmt.Sprintf("📅 Днів з продажами: %d, середня виручка за день: %s\n", len(r.Days), utils.FormatMoney(s.TotalRevenue/float64(len(r.Days)))))
	}
	writePurchases(&b, r)
	if s.Checks == 0 && s.FreeChecks == 0 {
		return strings.TrimSpace(b.String())
	}

	writeBreakdown(&b, s)

	b.WriteString("\n📅 По днях\n")
	for _, d := range r.Days {
		b.WriteString(fmt.Sprintf("• %s %s — %s · чеків: %d\n", d.Date.Format("02.01"), utils.WeekdayShort(d.Date), utils.FormatMoney(d.Revenue), d.Checks))
	}
	return strings.TrimSpace(b.String())
}

func writePurchases(b *strings.Builder, r models.MonthlyReport) {
	end := r.Month.AddDate(0, 1, 0)
	switch {
	case r.ReceiptsSince.IsZero() || !r.ReceiptsSince.Before(end):
		b.WriteString("📥 Закупки: журнал приходів за цей місяць ще не вівся\n")
	case r.ReceiptsSince.After(r.Month):
		b.WriteString(fmt.Sprintf("📥 Закупки: %s (журнал приходів ведеться з %s)\n", utils.FormatMoney(r.PurchaseTotal), r.ReceiptsSince.Format("02.01.2006")))
	default:
		b.WriteString(fmt.Sprintf("📥 Закупки: %s (за журналом приходів)\n", utils.FormatMoney(r.PurchaseTotal)))
	}
}

// DayLabel renders "сьогодні", "вчора" or the date.
func DayLabel(date, now time.Time) string {
	switch date.Format("2006-01-02") {
	case now.Format("2006-01-02"):
		return "сьогодні"
	case now.AddDate(0, 0, -1).Format("2006-01-02"):
		return "вчора"
	default:
		return date.Format("02.01.2006")
	}
}

// FormatUserSales renders "Мої продажі" for one seller and one day.
func FormatUserSales(name string, date, now time.Time, summary models.UserSalesSummary, checks []models.SaleCheck) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("📅 Ваші продажі за %s\n👤 %s\n\n", DayLabel(date, now), name))
	if summary.Checks == 0 && summary.FreeChecks == 0 {
		b.WriteString("Продажів за цей день немає.")
		return b.String()
	}
	b.WriteString(fmt.Sprintf("💵 Готівка: %s\n", utils.FormatMoney(summary.CashTotal)))
	b.WriteString(fmt.Sprintf("💳 Карта: %s\n", utils.FormatMoney(summary.CardTotal)))
	b.WriteString(fmt.Sprintf("💰 Разом: %s\n", utils.FormatMoney(summary.GrandTotal)))
	b.WriteString(fmt.Sprintf("🧾 Кількість чеків: %d\n", summary.Checks))
	if summary.FreeChecks > 0 {
		b.WriteString(fmt.Sprintf("🎁 Безоплатно: %d\n", summary.FreeChecks))
	}
	if len(summary.Items) > 0 {
		b.WriteString("\n🛍 Продані товари\n")
		writeItemsByCategory(&b, summary.Items, false)
	}
	if len(checks) > 0 {
		b.WriteString("\n🧾 Чеки\n")
		writeChecks(&b, checks, false)
	}
	b.WriteString("\nℹ️ Тут лише чеки, які провели ви. Підсумок усього кафе — у звіті за день.")
	return strings.TrimSpace(b.String())
}

// FormatChecks renders all checks of a day with time and seller.
func FormatChecks(date time.Time, checks []models.SaleCheck) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("🧾 Чеки за %s\n\n", date.Format("02.01.2006")))
	if len(checks) == 0 {
		b.WriteString("Продажів за цей день немає.")
		return b.String()
	}
	writeChecks(&b, checks, true)
	return strings.TrimSpace(b.String())
}

func writeChecks(b *strings.Builder, checks []models.SaleCheck, withSeller bool) {
	for _, check := range checks {
		payment := PaymentIcon(check.PaymentMethod)
		b.WriteString(fmt.Sprintf("🕐 %s · #%d · %s %s", check.CreatedAt.Format("15:04"), check.ID, payment, utils.FormatMoney(check.Total)))
		if withSeller && check.SellerName != "" {
			b.WriteString(" · " + check.SellerName)
		}
		b.WriteString("\n")
		if len(check.Items) > 0 {
			names := make([]string, 0, len(check.Items))
			for _, item := range check.Items {
				names = append(names, fmt.Sprintf("%s ×%s", item.Name, utils.FormatQuantity(item.Qty)))
			}
			b.WriteString("    " + strings.Join(names, ", ") + "\n")
		}
	}
}

func writeItemsByCategory(b *strings.Builder, items []models.DailyReportItem, withCost bool) {
	categories := append(models.Categories(), otherCategory)
	for _, category := range categories {
		var group []models.DailyReportItem
		for _, item := range items {
			itemCategory := item.Category
			if !isKnownCategory(itemCategory) {
				itemCategory = otherCategory
			}
			if itemCategory == category {
				group = append(group, item)
			}
		}
		if len(group) == 0 {
			continue
		}
		b.WriteString(fmt.Sprintf("\n%s %s\n", utils.CategoryEmoji(category), category))
		for _, item := range group {
			qty := utils.FormatQuantity(item.Qty)
			if item.Unit != "" {
				qty += " " + item.Unit
			}
			if withCost {
				b.WriteString(fmt.Sprintf("• %s — %s · %s · %s · %s\n", item.Name, qty, utils.FormatMoney(item.Revenue), utils.FormatMoney(item.Cost), utils.FormatMoney(item.Revenue-item.Cost)))
			} else {
				b.WriteString(fmt.Sprintf("• %s — %s · %s\n", item.Name, qty, utils.FormatMoney(item.Revenue)))
			}
		}
	}
}

func isKnownCategory(category string) bool {
	for _, known := range models.Categories() {
		if category == known {
			return true
		}
	}
	return false
}

func voidedLine(report models.DailyReport) string {
	return fmt.Sprintf("↩️ Скасовано чеків: %d на %s (не входять у виручку)\n", report.VoidedChecks, utils.FormatMoney(report.VoidedTotal))
}

// FormatReceipts renders the receipt log ("журнал приходів") for a day.
func FormatReceipts(date, now time.Time, receipts []models.StockReceipt) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("📥 Журнал приходів за %s\n\n", DayLabel(date, now)))
	if len(receipts) == 0 {
		b.WriteString("Приходів за цей день немає.")
		return b.String()
	}
	var total float64
	for _, r := range receipts {
		b.WriteString(fmt.Sprintf("🕐 %s · %s +%s %s по %s\n", r.CreatedAt.Format("15:04"), r.ProductName, utils.FormatQuantity(r.Qty), r.Unit, utils.FormatMoney(r.UnitCost)))
		line := fmt.Sprintf("    собівартість %s → %s", utils.FormatMoney(r.CostBefore), utils.FormatMoney(r.CostAfter))
		if r.UserName != "" {
			line += " · " + r.UserName
		}
		b.WriteString(line + "\n")
		total += r.Qty * r.UnitCost
	}
	b.WriteString(fmt.Sprintf("\n💸 Закуплено на: %s", utils.FormatMoney(total)))
	return b.String()
}

// PaymentIcon is 💵, 💳 or 🎁 for a payment method.
func PaymentIcon(method string) string {
	switch method {
	case models.PaymentCard:
		return "💳"
	case models.PaymentFree:
		return "🎁"
	default:
		return "💵"
	}
}
