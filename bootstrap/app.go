package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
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
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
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
	user := models.CurrentUser(r)
	var sharedUser any
	var role any
	visibleItems := []string{"sheetorders"}
	canManage := false
	if user != nil {
		avatar := ""
		if user.Photo != nil {
			avatar = *user.Photo
		}
		sharedUser = map[string]any{
			"id":                user.ID,
			"name":              user.Name,
			"email":             user.Email,
			"username":          user.Username,
			"roles":             user.Roles,
			"country_id":        user.CountryID,
			"store_name":        user.StoreName,
			"store_address":     user.StoreAddress,
			"avatar":            avatar,
			"email_verified_at": user.EmailVerifiedAt,
		}
		role = user.Role()
	}
	if config.From(r).App.Env == config.Local {
		visibleItems = []string{
			"dashboard", "waredash", "stats", "sheetorders", "order-product-matching", "updates", "assign",
			"dispatch", "maps", "sheets", "import", "incoming-sheet-orders", "whatsapp", "products",
			"shipments", "inventory-deductions", "deducted-orders", "order-scans", "agent-order-scans",
			"transfer", "units", "categories", "ai", "transactions", "budgets", "finance-workflow",
			"clearance", "requisitions", "reqcategories", "report", "undelivered", "unremitted", "stk",
			"integrations", "merchant-api-access", "api-dashboard", "sidebar-permissions", "users", "bulk-expire",
		}
		canManage = true
	}

	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": sharedUser,
		"sidebar": map[string]any{
			"role":         role,
			"visibleItems": visibleItems,
			"canManage":    canManage,
		},
	}, nil
}
