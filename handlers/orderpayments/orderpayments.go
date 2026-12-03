package orderpayments

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type StorePayment struct {
	AmountCents int64                `json:"amount_cents"`
	Method      models.PaymentMethod `json:"method"`
	Reference   *string              `json:"reference"`
}

func (f *StorePayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountCents, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In(
			models.PaymentCash,
			models.PaymentCard,
			models.PaymentBankTransfer,
			models.PaymentOther,
		)),
		rule.Field(&f.Reference, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if order.Status == models.OrderCancelled {
		return web.Invalid("order", "Cancelled orders can't take payments.")
	}

	form, err := r.Validate[StorePayment]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.RecordPayment(r, workspace, &order, form.AmountCents, form.Method, form.Reference); err != nil {
		if errors.Is(err, actions.ErrInvalidAmount) {
			return web.Invalid("amount_cents", err.Error())
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Payment recorded.")
}

func Destroy(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	payment, err := model.Related[models.Payment](&order, "payments").FromRoute(r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VoidPayment(r, &order, &payment); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Payment voided.")
}
