package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	workspace, err := actions.CreateWorkspace(ctx, &user, "Acme Supply")
	if err != nil {
		return err
	}

	customers, err := factories.Customer.For("workspace", *workspace).CreateMany(ctx, 4)
	if err != nil {
		return err
	}

	products, err := factories.Product.For("workspace", *workspace).CreateMany(ctx, 6)
	if err != nil {
		return err
	}

	lowStock := []int64{0, 3}
	for _, stock := range lowStock {
		if _, err := factories.Product.For("workspace", *workspace).Create(ctx, func(product *models.Product) {
			product.Stock = stock
		}); err != nil {
			return err
		}
	}

	var orders []models.Order

	for index := 0; index < 6; index++ {
		customer := customers[index%len(customers)]
		first := products[index%len(products)]
		second := products[(index+1)%len(products)]

		order, err := actions.PlaceOrder(ctx, workspace, actions.NewOrder{
			CustomerID: customer.ID,
			Items: []actions.NewOrderItem{
				{ProductID: first.ID, Quantity: 1},
				{ProductID: second.ID, Quantity: 2},
			},
		})
		if err != nil {
			return err
		}

		orders = append(orders, *order)
	}

	paid := []int{1, 2, 4}
	for _, index := range paid {
		order := &orders[index]
		if _, err := actions.RecordPayment(ctx, workspace, order, order.TotalCents, models.PaymentCard, nil); err != nil {
			return err
		}
	}

	partial := &orders[5]
	if _, err := actions.RecordPayment(ctx, workspace, partial, partial.TotalCents/2, models.PaymentBankTransfer, nil); err != nil {
		return err
	}

	if err := actions.FulfillOrder(ctx, &orders[2]); err != nil {
		return err
	}

	if err := actions.CancelOrder(ctx, &orders[3]); err != nil {
		return err
	}

	if _, err := actions.IssueInvoice(ctx, workspace, &orders[1]); err != nil {
		return err
	}

	return nil
}
