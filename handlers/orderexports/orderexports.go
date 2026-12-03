package orderexports

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	orders, err := model.Related[models.Order](workspace, "orders").
		With("customer").
		WithCount("items").
		OrderBy("placed_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var export strings.Builder

	rows := csv.NewWriter(&export)
	_ = rows.Write([]string{
		"number", "status", "customer", "email", "items", "subtotal", "total", "placed_at",
	})

	for _, order := range orders {
		customer := ""
		email := ""
		if order.Customer != nil {
			customer = order.Customer.Name
			email = order.Customer.DisplayEmail()
		}

		items := 0
		if order.ItemsCount != nil {
			items = *order.ItemsCount
		}

		_ = rows.Write([]string{
			order.Number,
			string(order.Status),
			customer,
			email,
			strconv.Itoa(items),
			fmt.Sprintf("%.2f", float64(order.SubtotalCents)/100),
			fmt.Sprintf("%.2f", float64(order.TotalCents)/100),
			order.PlacedAt.Format("2006-01-02 15:04"),
		})
	}

	rows.Flush()

	return web.Attachment("orders.csv", strings.NewReader(export.String()))
}
