package customerexports

import (
	"encoding/csv"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	customers, err := model.Related[models.Customer](workspace, "customers").
		WithCount("orders").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var export strings.Builder

	rows := csv.NewWriter(&export)
	_ = rows.Write([]string{"name", "email", "phone", "orders", "created_at"})

	for _, customer := range customers {
		orders := 0
		if customer.OrdersCount != nil {
			orders = *customer.OrdersCount
		}

		_ = rows.Write([]string{
			customer.Name,
			customer.DisplayEmail(),
			customer.DisplayPhone(),
			strconv.Itoa(orders),
			customer.CreatedAt.Format("2006-01-02"),
		})
	}

	rows.Flush()

	return web.Attachment("customers.csv", strings.NewReader(export.String()))
}
