package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":       config.From(r).App.Name,
		"status":     r.Session().Get("status"),
		"auth":       map[string]any{"user": nil},
		"workspaces": []map[string]any{},
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	props["auth"] = map[string]any{"user": user}

	memberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		With("workspace").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	workspaces := make([]map[string]any, 0, len(memberships))
	for _, membership := range memberships {
		if membership.Workspace == nil {
			continue
		}

		workspaces = append(workspaces, map[string]any{
			"id":   membership.Workspace.ID,
			"name": membership.Workspace.Name,
			"slug": membership.Workspace.Slug,
			"role": string(membership.Role),
		})
	}
	props["workspaces"] = workspaces

	return props, nil
}
