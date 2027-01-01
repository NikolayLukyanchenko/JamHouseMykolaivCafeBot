package handlers

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/NikolayLukyanchenko/JamHouseMykolaivCafeBot/models"
)

func TestFreeCoffeeOnTheHouse(t *testing.T) {
	h, fake := newTestHandler(t)
	ctx := context.Background()
	mk := func(name string, cost, price float64) int64 {
		id, err := h.storage.CreateProduct(ctx, models.Product{Name: name, Category: models.CategoryDrinks, CostPrice: cost, SellPrice: price, Unit: "шт", Stock: 10, IsActive: true})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	coffee := mk("Кава", 15, 45)
	cream := mk("Вершки", 4, 10)
	water := mk("Вода", 10, 20)

	// Admin marks coffee and cream in the product card.
	for _, id := range []int64{coffee, cream} {
		sendCallbackUpdate(t, h, fmt.Sprintf("admin:edit_select:%d", id))
		if got := fake.last(t).Markup; !strings.Contains(got, "🎁 Можна безоплатно: ні") {
			t.Fatalf("card must show the switch: %q", got)
		}
		sendCallbackUpdate(t, h, fmt.Sprintf("admin:action:free:%d", id))
		if got := fake.last(t); !strings.Contains(got.Text, "Тепер цей товар можна віддати безоплатно") || !strings.Contains(got.Markup, "🎁 Можна безоплатно: так") {
			t.Fatalf("unexpected card after switching on: %+v", got)
		}
	}
	// Bundle "Кава + Вершки" works the same way.
	bundleID, err := h.storage.SaveBundle(ctx, 0, "Кава + Вершки", map[int64]int{coffee: 1, cream: 1})
	if err != nil {
		t.Fatal(err)
	}

	sendTextUpdate(t, h, "🧾 Продаж")
	sendCallbackUpdate(t, h, fmt.Sprintf("pos:set:%d", bundleID))
	if got := fake.last(t).Markup; !strings.Contains(got, "pos:pay:free") {
		t.Fatalf("coffee + cream must offer the free button: %q", got)
	}
	sendCallbackUpdate(t, h, fmt.Sprintf("pos:add:%d", water))
	if got := fake.last(t).Markup; strings.Contains(got, "pos:pay:free") {
		t.Fatalf("water in the order must hide the free button: %q", got)
	}
	// A stale free button is refused by the bot as well.
	sendCallbackUpdate(t, h, "pos:pay:free")
	if got := fake.lastAnswer(); !strings.HasPrefix(got, "!") || !strings.Contains(got, "Безоплатно можна лише каву") {
		t.Fatalf("expected refusal alert, got %q", got)
	}
	sendCallbackUpdate(t, h, fmt.Sprintf("pos:sub:%d", water))

	before := len(fake.all())
	sendCallbackUpdate(t, h, "pos:pay:free")
	receipt := fake.all()[before]
	if !strings.Contains(receipt.Text, "🎁 Безоплатно (за рахунок закладу)") || !strings.Contains(receipt.Text, "Разом: 0.00 грн") {
		t.Fatalf("unexpected free receipt: %q", receipt.Text)
	}
	if p, _ := h.storage.GetProduct(ctx, coffee); p.Stock != 9 {
		t.Fatalf("free coffee must be written off: %v", p.Stock)
	}

	report, _ := h.storage.GetDailyReport(ctx, time.Now())
	if report.FreeChecks != 1 || report.FreeCost != 19 || report.TotalRevenue != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	sendCallbackUpdate(t, h, "report:today")
	if got := fake.last(t).Text; !strings.Contains(got, "🎁 Безоплатно (за рахунок закладу): чеків 1, собівартість 19.00 грн") {
		t.Fatalf("daily report must show free checks:\n%s", got)
	}
	sendTextUpdate(t, h, "Мої продажі за сьогодні")
	if got := fake.last(t).Text; !strings.Contains(got, "🎁 Безоплатно: 1") || !strings.Contains(got, "🎁 0.00 грн") {
		t.Fatalf("own sales must show the free check:\n%s", got)
	}
}

func TestAdminMenuButtons(t *testing.T) {
	h, fake := newTestHandler(t)
	sendCommand(t, h, "/start")
	if got := fake.last(t).Markup; !strings.Contains(got, "📊 Звіт") || !strings.Contains(got, "⚙️ Адмін") {
		t.Fatalf("admin keyboard must have report and admin buttons: %q", got)
	}
	sendTextUpdate(t, h, "⚙️ Адмін")
	if got := fake.last(t).Text; got != "Адмін-панель: оберіть потрібну дію." {
		t.Fatalf("admin button must open the admin panel: %q", got)
	}
	sendTextUpdate(t, h, "📊 Звіт")
	if got := fake.last(t); got.Text != "Оберіть період для звіту." || !strings.Contains(got.Markup, "report:today") {
		t.Fatalf("report button must open the report menu: %+v", got)
	}
	// Buttons also interrupt a pending prompt.
	sendCallbackUpdate(t, h, "admin:add_product")
	sendTextUpdate(t, h, "⚙️ Адмін")
	if got := fake.last(t).Text; got != "Адмін-панель: оберіть потрібну дію." {
		t.Fatalf("admin button must not be taken as a product name: %q", got)
	}
}
