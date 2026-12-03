package invoices

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
	"app/support"
)

type printLine struct {
	Description string
	SKU         string
	Quantity    int64
	UnitPrice   string
	Amount      string
}

type printPayment struct {
	When      string
	Method    string
	Reference string
	Amount    string
}

type printPage struct {
	WorkspaceName string
	InvoiceNumber string
	IssuedAt      string
	DueAt         string
	OrderNumber   string
	CustomerName  string
	CustomerEmail string
	CustomerPhone string
	Lines         []printLine
	Payments      []printPayment
	Total         string
	Paid          string
	Balance       string
	HasPayments   bool
	Notes         string
	InvoiceURL    string
	AutoPrint     bool
}

func Index(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	invoices, err := model.Related[models.Invoice](workspace, "invoices").
		With("order.customer").
		OrderByDesc("issued_at").
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Invoices/Index", inertia.Props{
		"workspace": workspace,
		"invoices":  invoices.WithQueryString(),
	})
}

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	invoice, err := model.Related[models.Invoice](workspace, "invoices").
		With("workspace", "order.customer", "order.items").
		FromRoute(r, "invoice")
	if err != nil {
		return web.Fail(err)
	}

	var payments []models.Payment
	if invoice.Order != nil {
		payments, err = model.Related[models.Payment](invoice.Order, "payments").
			OrderBy("paid_at").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Invoices/Show", inertia.Props{
		"workspace": workspace,
		"invoice":   invoice,
		"payments":  payments,
	})
}

// Print renders a standalone document so printing never depends on the SPA bundle.
func Print(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	invoice, err := model.Related[models.Invoice](workspace, "invoices").
		With("workspace", "order.customer").
		WithQuery("order.items", func(q *model.Builder[models.OrderItem]) *model.Builder[models.OrderItem] {
			return q.OrderBy("id")
		}).
		FromRoute(r, "invoice")
	if err != nil {
		return web.Fail(err)
	}

	var payments []models.Payment
	if invoice.Order != nil {
		payments, err = model.Related[models.Payment](invoice.Order, "payments").
			OrderBy("paid_at").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	currency := workspace.Currency
	workspaceName := workspace.Name
	customerName := ""
	customerEmail := ""
	customerPhone := ""
	orderNumber := ""
	lines := []printLine{}

	if invoice.Workspace != nil {
		workspaceName = invoice.Workspace.Name
	}
	if invoice.Order != nil {
		orderNumber = invoice.Order.Number

		if invoice.Order.Customer != nil {
			customerName = invoice.Order.Customer.Name
			customerEmail = invoice.Order.Customer.DisplayEmail()
			customerPhone = invoice.Order.Customer.DisplayPhone()
		}
		for _, item := range invoice.Order.Items {
			lines = append(lines, printLine{
				Description: item.ProductName,
				SKU:         item.SKU,
				Quantity:    item.Quantity,
				UnitPrice:   support.Money(item.UnitPriceCents, currency),
				Amount:      support.Money(item.LineTotalCents, currency),
			})
		}
	}

	printed := make([]printPayment, 0, len(payments))
	var paidCents int64
	for _, payment := range payments {
		paidCents += payment.AmountCents
		reference := ""
		if payment.Reference != nil {
			reference = *payment.Reference
		}
		printed = append(printed, printPayment{
			When:      payment.PaidAt.Format("Jan 2, 2006 3:04 PM"),
			Method:    payment.Method.Label(),
			Reference: reference,
			Amount:    support.Money(payment.AmountCents, currency),
		})
	}

	balance := invoice.TotalCents - paidCents
	if balance < 0 {
		balance = 0
	}

	notes := ""
	if invoice.Notes != nil {
		notes = *invoice.Notes
	}
	dueAt := "—"
	if invoice.DueAt != nil {
		dueAt = invoice.DueAt.Format("Jan 2, 2006")
	}

	page := printPage{
		WorkspaceName: workspaceName,
		InvoiceNumber: invoice.Number,
		IssuedAt:      invoice.IssuedAt.Format("Jan 2, 2006"),
		DueAt:         dueAt,
		OrderNumber:   orderNumber,
		CustomerName:  customerName,
		CustomerEmail: customerEmail,
		CustomerPhone: customerPhone,
		Lines:         lines,
		Payments:      printed,
		Total:         support.Money(invoice.TotalCents, currency),
		Paid:          support.Money(paidCents, currency),
		Balance:       support.Money(balance, currency),
		HasPayments:   len(printed) > 0,
		Notes:         notes,
		InvoiceURL:    fmt.Sprintf("/w/%s/invoices/%d", workspace.Slug, invoice.ID),
		AutoPrint:     r.URL.Query().Get("auto") == "1",
	}

	return web.View("invoices.print", page)
}
