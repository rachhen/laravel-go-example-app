package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func ownerWorkspace(t *testing.T, client *laraveltest.Client) (models.User, models.Workspace) {
	t.Helper()

	user := client.Create(factories.User)
	workspace := client.Create(factories.Workspace)

	client.Create(factories.Membership, func(membership *models.Membership) {
		membership.WorkspaceID = workspace.ID
		membership.UserID = user.ID
		membership.Role = models.RoleOwner
	})

	return user, workspace
}

func joinWorkspace(t *testing.T, client *laraveltest.Client, workspace models.Workspace, role models.Role) models.User {
	t.Helper()

	user := client.Create(factories.User)

	client.Create(factories.Membership, func(membership *models.Membership) {
		membership.WorkspaceID = workspace.ID
		membership.UserID = user.ID
		membership.Role = role
	})

	return user
}

func workspacePath(workspace models.Workspace, path string) string {
	return "/w/" + workspace.Slug + path
}

func modelMemberships(t *testing.T, client *laraveltest.Client, workspaceID, userID int64) ([]models.Membership, error) {
	t.Helper()

	return model.Query[models.Membership]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		Get(client.Context())
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

func latestOrder(t *testing.T, client *laraveltest.Client, workspaceID int64) models.Order {
	t.Helper()

	order, err := model.Query[models.Order]().
		WhereEq("workspace_id", workspaceID).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return order
}

func latestPayment(t *testing.T, client *laraveltest.Client, orderID int64) models.Payment {
	t.Helper()

	payment, err := model.Query[models.Payment]().
		WhereEq("order_id", orderID).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return payment
}

func latestInvoice(t *testing.T, client *laraveltest.Client, workspaceID int64) models.Invoice {
	t.Helper()

	invoice, err := model.Query[models.Invoice]().
		WhereEq("workspace_id", workspaceID).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return invoice
}
