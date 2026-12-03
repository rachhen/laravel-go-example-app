package tenant

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

type state struct {
	workspace  *models.Workspace
	membership *models.Membership
}

// Resolve loads the workspace named in the route and the signed-in user's membership.
// A missing workspace or membership responds with 404 so tenant boundaries don't leak.
type Resolve struct{}

func (Resolve) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(404)
	}

	workspace, err := model.Query[models.Workspace]().
		WhereEq("slug", r.PathValue("workspace")).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}

		return web.Fail(err)
	}

	membership, err := model.Query[models.Membership]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}

		return web.Fail(err)
	}

	ctx := context.WithValue(r.Context(), contextKey{}, &state{
		workspace:  &workspace,
		membership: &membership,
	})

	return next(r.WithContext(ctx))
}

func Current(ctx context.Context) *models.Workspace {
	if s, ok := ctx.Value(contextKey{}).(*state); ok {
		return s.workspace
	}

	return nil
}

func Membership(ctx context.Context) *models.Membership {
	if s, ok := ctx.Value(contextKey{}).(*state); ok {
		return s.membership
	}

	return nil
}

func Role(ctx context.Context) models.Role {
	if membership := Membership(ctx); membership != nil {
		return membership.Role
	}

	return ""
}
