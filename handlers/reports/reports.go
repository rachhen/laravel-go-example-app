package reports

import (
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type Filters struct {
	Range int `json:"range"`
}

type ProductTotal struct {
	Name         string `json:"name"`
	SKU          string `json:"sku"`
	Quantity     int64  `json:"quantity"`
	RevenueCents int64  `json:"revenue_cents"`
}

type DayTotal struct {
	Date         string `json:"date"`
	RevenueCents int64  `json:"revenue_cents"`
}

func Index(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ViewReports(r, workspace)); err != nil {
		return web.Fail(err)
	}

	filters := Filters{Range: 30}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	switch filters.Range {
	case 7, 30, 90:
	default:
		filters.Range = 30
	}

	from := date.Now(r).AddDate(0, 0, -filters.Range)

	payments, err := model.Query[models.Payment]().
		WhereEq("workspace_id", workspace.ID).
		WhereGe("paid_at", from).
		OrderBy("paid_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := model.Query[models.Order]().
		WhereEq("workspace_id", workspace.ID).
		WhereGe("placed_at", from).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var revenue int64
	byDay := map[string]int64{}
	for _, payment := range payments {
		revenue += payment.AmountCents
		byDay[payment.PaidAt.Format("2006-01-02")] += payment.AmountCents
	}

	orderCounts := map[string]int{}
	var paidOrders int64
	activeIDs := make([]int64, 0, len(orders))
	for _, order := range orders {
		orderCounts[string(order.Status)]++
		if order.Status == models.OrderPaid || order.Status == models.OrderFulfilled {
			paidOrders++
		}
		if order.Status != models.OrderCancelled {
			activeIDs = append(activeIDs, order.ID)
		}
	}

	var averageOrder int64
	if paidOrders > 0 {
		averageOrder = revenue / paidOrders
	}

	productTotals := map[string]*ProductTotal{}
	if len(activeIDs) > 0 {
		items, err := model.Query[models.OrderItem]().
			WhereIn("order_id", activeIDs).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		for _, item := range items {
			total, ok := productTotals[item.SKU]
			if !ok {
				total = &ProductTotal{Name: item.ProductName, SKU: item.SKU}
				productTotals[item.SKU] = total
			}

			total.Quantity += item.Quantity
			total.RevenueCents += item.LineTotalCents
		}
	}

	topProducts := make([]ProductTotal, 0, len(productTotals))
	for _, total := range productTotals {
		topProducts = append(topProducts, *total)
	}
	sort.Slice(topProducts, func(i, j int) bool {
		if topProducts[i].RevenueCents == topProducts[j].RevenueCents {
			return topProducts[i].Name < topProducts[j].Name
		}

		return topProducts[i].RevenueCents > topProducts[j].RevenueCents
	})
	if len(topProducts) > 8 {
		topProducts = topProducts[:8]
	}

	days := make([]DayTotal, 0, len(byDay))
	for day, total := range byDay {
		days = append(days, DayTotal{Date: day, RevenueCents: total})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })

	return inertia.Render("Reports/Index", inertia.Props{
		"workspace":    workspace,
		"filters":      filters,
		"revenueCents": revenue,
		"orderCount":   len(orders),
		"paidOrders":   paidOrders,
		"averageOrder": averageOrder,
		"orderCounts":  orderCounts,
		"topProducts":  topProducts,
		"revenueByDay": days,
	})
}
