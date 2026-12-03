package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInsufficientStock = errors.New("there is not enough stock for this item")
	ErrProductInactive   = errors.New("this product is not available")
	ErrInvalidQuantity   = errors.New("each quantity must be at least 1")
	ErrInvalidStatus     = errors.New("this order can't change that way")
	ErrInvalidAmount     = errors.New("the amount must be greater than zero")
)

type NewOrderItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type NewOrder struct {
	CustomerID int64          `json:"customer_id"`
	Notes      *string        `json:"notes"`
	Items      []NewOrderItem `json:"items"`
}

func PlaceOrder(ctx context.Context, workspace *models.Workspace, input NewOrder) (*models.Order, error) {
	order, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Order, error) {
		var order models.Order

		customer, err := model.Query[models.Customer]().
			WhereEq("id", input.CustomerID).
			WhereEq("workspace_id", workspace.ID).
			First(ctx)
		if err != nil {
			return order, err
		}

		sequence, err := db.Table("workspaces").
			WhereEq("id", workspace.ID).
			LockForUpdate().
			Value[int64](ctx, "order_sequence")
		if err != nil {
			return order, err
		}
		sequence++

		if _, err := db.Table("workspaces").
			WhereEq("id", workspace.ID).
			Update(ctx, db.Values{"order_sequence": sequence}); err != nil {
			return order, err
		}

		order = models.Order{
			WorkspaceID: workspace.ID,
			CustomerID:  customer.ID,
			Number:      fmt.Sprintf("ORD-%05d", sequence),
			Status:      models.OrderPending,
			Notes:       input.Notes,
			PlacedAt:    date.Now(ctx),
		}
		if err := model.Create(ctx, &order); err != nil {
			return order, err
		}

		var subtotal int64

		for _, item := range input.Items {
			if item.Quantity < 1 {
				return order, ErrInvalidQuantity
			}

			stock, err := db.Table("products").
				WhereEq("id", item.ProductID).
				WhereEq("workspace_id", workspace.ID).
				LockForUpdate().
				Value[int64](ctx, "stock")
			if err != nil {
				return order, err
			}

			product, err := model.Query[models.Product]().
				WhereEq("id", item.ProductID).
				WhereEq("workspace_id", workspace.ID).
				First(ctx)
			if err != nil {
				return order, err
			}

			if !product.Active {
				return order, fmt.Errorf("%w: %s", ErrProductInactive, product.Name)
			}
			if stock < item.Quantity {
				return order, fmt.Errorf("%w: %s", ErrInsufficientStock, product.Name)
			}

			if _, err := db.Table("products").
				WhereEq("id", product.ID).
				Decrement(ctx, "stock", item.Quantity); err != nil {
				return order, err
			}

			line := models.OrderItem{
				OrderID:        order.ID,
				ProductID:      &product.ID,
				ProductName:    product.Name,
				SKU:            product.SKU,
				UnitPriceCents: product.PriceCents,
				Quantity:       item.Quantity,
				LineTotalCents: product.PriceCents * item.Quantity,
			}
			if err := model.Create(ctx, &line); err != nil {
				return order, err
			}

			subtotal += line.LineTotalCents
		}

		order.SubtotalCents = subtotal
		order.TotalCents = subtotal

		if err := model.Save(ctx, &order); err != nil {
			return order, err
		}

		if err := recordOrderEvent(ctx, order.ID, "placed", "Order "+order.Number+" placed"); err != nil {
			return order, err
		}

		return order, nil
	})
	if err != nil {
		return nil, err
	}

	return &order, nil
}

func CancelOrder(ctx context.Context, order *models.Order) error {
	if !order.CanCancel() {
		return ErrInvalidStatus
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		items, err := model.Query[models.OrderItem]().
			WhereEq("order_id", order.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			if item.ProductID == nil {
				continue
			}

			if _, err := db.Table("products").
				WhereEq("id", *item.ProductID).
				Increment(ctx, "stock", item.Quantity); err != nil {
				return err
			}
		}

		order.Status = models.OrderCancelled
		if err := model.Save(ctx, order); err != nil {
			return err
		}

		return recordOrderEvent(ctx, order.ID, "cancelled", "Order "+order.Number+" cancelled")
	})
}

func FulfillOrder(ctx context.Context, order *models.Order) error {
	if !order.CanFulfill() {
		return ErrInvalidStatus
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		order.Status = models.OrderFulfilled
		if err := model.Save(ctx, order); err != nil {
			return err
		}

		return recordOrderEvent(ctx, order.ID, "fulfilled", "Order "+order.Number+" fulfilled")
	})
}

func RecordPayment(
	ctx context.Context,
	workspace *models.Workspace,
	order *models.Order,
	amount int64,
	method models.PaymentMethod,
	reference *string,
) (*models.Payment, error) {
	if amount < 1 {
		return nil, ErrInvalidAmount
	}

	payment, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Payment, error) {
		payment := models.Payment{
			WorkspaceID: workspace.ID,
			OrderID:     order.ID,
			AmountCents: amount,
			Method:      method,
			Reference:   reference,
			PaidAt:      date.Now(ctx),
		}
		if err := model.Create(ctx, &payment); err != nil {
			return payment, err
		}

		paid, err := model.Query[models.Payment]().
			WhereEq("order_id", order.ID).
			Sum[int64](ctx, "amount_cents")
		if err != nil {
			return payment, err
		}

		if order.Status == models.OrderPending && paid >= order.TotalCents {
			order.Status = models.OrderPaid
			if err := model.Save(ctx, order); err != nil {
				return payment, err
			}

			if err := recordOrderEvent(ctx, order.ID, "paid", "Order "+order.Number+" paid in full"); err != nil {
				return payment, err
			}
		}

		description := fmt.Sprintf("Payment of %d cents recorded", amount)
		if err := recordOrderEvent(ctx, order.ID, "payment_recorded", description); err != nil {
			return payment, err
		}

		return payment, nil
	})
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func VoidPayment(ctx context.Context, order *models.Order, payment *models.Payment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, payment); err != nil {
			return err
		}

		paid, err := model.Query[models.Payment]().
			WhereEq("order_id", order.ID).
			Sum[int64](ctx, "amount_cents")
		if err != nil {
			return err
		}

		if order.Status == models.OrderPaid && paid < order.TotalCents {
			order.Status = models.OrderPending
			if err := model.Save(ctx, order); err != nil {
				return err
			}
		}

		return recordOrderEvent(ctx, order.ID, "payment_voided", "A payment was voided")
	})
}

func IssueInvoice(ctx context.Context, workspace *models.Workspace, order *models.Order) (*models.Invoice, error) {
	existing, err := model.Query[models.Invoice]().WhereEq("order_id", order.ID).First(ctx)
	if err == nil {
		return &existing, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	invoice, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Invoice, error) {
		var invoice models.Invoice

		sequence, err := db.Table("workspaces").
			WhereEq("id", workspace.ID).
			LockForUpdate().
			Value[int64](ctx, "invoice_sequence")
		if err != nil {
			return invoice, err
		}
		sequence++

		if _, err := db.Table("workspaces").
			WhereEq("id", workspace.ID).
			Update(ctx, db.Values{"invoice_sequence": sequence}); err != nil {
			return invoice, err
		}

		now := date.Now(ctx)
		due := now.AddDate(0, 0, 14)

		invoice = models.Invoice{
			WorkspaceID: workspace.ID,
			OrderID:     order.ID,
			Number:      fmt.Sprintf("INV-%05d", sequence),
			TotalCents:  order.TotalCents,
			IssuedAt:    now,
			DueAt:       &due,
		}
		if err := model.Create(ctx, &invoice); err != nil {
			return invoice, err
		}

		if err := recordOrderEvent(ctx, order.ID, "invoice_issued", "Invoice "+invoice.Number+" issued"); err != nil {
			return invoice, err
		}

		return invoice, nil
	})
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}

func recordOrderEvent(ctx context.Context, orderID int64, kind, description string) error {
	return model.Create(ctx, &models.OrderEvent{
		OrderID:     orderID,
		Type:        kind,
		Description: description,
	})
}
