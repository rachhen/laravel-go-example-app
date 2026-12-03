package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show sends the signed-in user to their first workspace, or to the page that creates one.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	membership, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.RedirectRoute("workspaces.create")
		}

		return web.Fail(err)
	}

	workspace, err := model.Query[models.Workspace]().
		WhereEq("id", membership.WorkspaceID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("workspaces.dashboard", "workspace", workspace.Slug)
}
