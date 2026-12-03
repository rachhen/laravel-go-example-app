package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOwnersCreateWorkspaces(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/workspaces", url.Values{
		"name": {"Northwind Traders"},
	}).AssertRedirectContains("/w/northwind-traders")

	client.AssertDatabaseHas("workspaces", db.Values{"name": "Northwind Traders", "slug": "northwind-traders"})
	client.AssertDatabaseCount("memberships", 1)
}

func TestNonMembersCannotReachAWorkspace(t *testing.T) {
	client := tests.New(t)

	_, workspace := ownerWorkspace(t, client)
	outsider := client.Create(factories.User)

	client.ActingAs(&outsider).Get(workspacePath(workspace, "/customers")).AssertNotFound()
}

func TestMembersCannotOpenWorkspaceSettings(t *testing.T) {
	client := tests.New(t)

	_, workspace := ownerWorkspace(t, client)
	member := joinWorkspace(t, client, workspace, models.RoleMember)

	client.ActingAs(&member).Get(workspacePath(workspace, "/settings")).AssertForbidden()
}

func TestOwnersAddAndUpdateMembers(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	newMember := client.Create(factories.User, func(user *models.User) {
		user.Email = "member@example.com"
	})

	settings := workspacePath(workspace, "/settings")

	client.ActingAs(&owner).From(settings).Post(workspacePath(workspace, "/settings/members"), url.Values{
		"email": {"member@example.com"},
		"role":  {"admin"},
	}).AssertRedirectBack().AssertSessionHas("status", "Member added.")

	client.AssertDatabaseHas("memberships", db.Values{
		"workspace_id": workspace.ID,
		"user_id":      newMember.ID,
		"role":         "admin",
	})

	memberships, err := modelMemberships(t, client, workspace.ID, newMember.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(memberships) != 1 {
		t.Fatalf("expected one membership, got %d", len(memberships))
	}

	client.ActingAs(&owner).From(settings).Patch(
		workspacePath(workspace, "/settings/members/"+itoa(memberships[0].ID)),
		url.Values{"role": {"member"}},
	).AssertRedirectBack()

	client.AssertDatabaseHas("memberships", db.Values{"id": memberships[0].ID, "role": "member"})
}

func TestTheLastOwnerCannotBeRemoved(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	settings := workspacePath(workspace, "/settings")

	owners, err := modelMemberships(t, client, workspace.ID, owner.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From(settings).Delete(
		workspacePath(workspace, "/settings/members/"+itoa(owners[0].ID)),
	).AssertInvalid("member")
}
