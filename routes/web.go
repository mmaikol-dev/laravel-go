package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/orders"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Name("login.store").
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.Redirect("/sheetorders")
		}).Name("home")

		if cfg.App.Env == config.Local {
			route.Get("/dashboard", func(r *web.Request) *web.Response {
				props, err := loadUIPreviewProps(r, "dashboard")
				if err != nil {
					return web.Fail(err)
				}

				return inertia.Render("dashboard", props)
			}).Name("dashboard")

			for _, page := range uiPreviewPages {
				page := page
				route.Get(page.path, func(r *web.Request) *web.Response {
					props, err := loadUIPreviewProps(r, page.component)
					if err != nil {
						return web.Fail(err)
					}

					return inertia.Render(page.component, props)
				})
			}
		} else {
			route.Get("/dashboard", func(*web.Request) *web.Response {
				return web.Redirect("/sheetorders")
			}).Name("dashboard")
		}

		route.Get("/orders", orders.Index)
		route.Get("/sheetorders", orders.SheetOrders).Name("sheetorders.index")
		route.Post("/sheetorders", orders.Store).Name("sheetorders.store")
		route.Put("/sheetorders/{order}", orders.Update).Name("sheetorders.update")
		route.Delete("/sheetorders/{order}", orders.Destroy).Name("sheetorders.destroy")
		route.Get("/sheetorders/{order}/histories", orders.Histories).Name("sheetorders.histories")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

var uiPreviewPages = []struct {
	path      string
	component string
}{
	{"/waredash", "waredash/index"},
	{"/stats", "stats/index"},
	{"/order-product-matching", "orders/product-matching"},
	{"/updates", "updates/index"},
	{"/assign", "sheetorders/assign"},
	{"/dispatch", "dispatch/index"},
	{"/agent-order-scans", "agent-order-scans/index"},
	{"/maps", "maps/index"},
	{"/sheets", "sheets/index"},
	{"/import", "import/index"},
	{"/incoming-sheet-orders", "incoming-sheet-orders/index"},
	{"/whatsapp", "whatsapp/index"},
	{"/orders/bulk-expire", "orders/bulk-expire"},
	{"/products", "products/index"},
	{"/products/agent-transfers", "products/agent-transfers"},
	{"/products/transfer", "products/transfer"},
	{"/products/transferdetails", "products/transferdetails"},
	{"/shipments", "shipments/index"},
	{"/shipments/create", "shipments/create"},
	{"/shipments/{shipment}", "shipments/show"},
	{"/inventory-deductions", "inventory-deductions/index"},
	{"/deducted-orders", "deducted-orders/index"},
	{"/order-scans", "order-scans/index"},
	{"/units", "units/index"},
	{"/categories", "categories/index"},
	{"/ai", "ai/index"},
	{"/transactions", "transactions/index"},
	{"/budgets", "budgets/index"},
	{"/budgets/{budget}", "budgets/show"},
	{"/finance-workflow", "finance-workflow/index"},
	{"/clearance", "clearance/index"},
	{"/requisitions", "requisitions/index"},
	{"/requisitions/{requisition}", "requisitions/show"},
	{"/reqcategories", "reqcategories/index"},
	{"/report", "report/index"},
	{"/undelivered", "undelivered/index"},
	{"/unremitted", "unremitted/index"},
	{"/stk", "stk/index"},
	{"/users", "users/index"},
	{"/integrations", "integrations/index"},
	{"/integrations/partner-orders", "integrations/partner-orders"},
	{"/api-dashboard", "merchant-api-dashboard/index"},
	{"/merchant-api-access", "merchant-api-access/index"},
	{"/sidebar-permissions", "sidebar-permissions/index"},
	{"/settings/profile", "settings/profile"},
	{"/settings/password", "settings/password"},
	{"/settings/appearance", "settings/appearance"},
	{"/developers/api", "developers/api"},
	{"/errors/not-allowed", "errors/not-allowed"},
	{"/welcome", "welcome"},
	{"/forgot-password", "auth/forgot-password"},
	{"/reset-password/{token}", "auth/reset-password"},
	{"/confirm-password", "auth/confirm-password"},
	{"/verify-email", "auth/verify-email"},
}

func previewDefaults(component string) inertia.Props {
	props := inertia.Props{"flash": map[string]any{}, "errors": map[string]any{}}

	switch component {
	case "dashboard":
		props["userName"] = "Preview User"
		props["userRole"] = ""
		props["countryLabel"] = "All countries"
		props["countryOptions"] = []string{}
		props["productOptions"] = []string{}
		props["needsYou"] = map[string]any{
			"toConfirm": 0, "outOfStock": 0, "toPrepare": 0,
			"readyForCourier": 0, "expectedBack": 0, "cashUpsToSettle": 0,
		}
		props["needsYouSample"] = false
	case "waredash/index":
		props["userName"] = "Preview User"
	case "orders/product-matching":
		props["orders"] = emptyPreviewPage()
		props["products"] = []any{}
		props["agents"] = []any{}
		props["merchants"] = []any{}
		props["orderProductNames"] = []any{}
		props["statuses"] = []any{}
		props["filters"] = map[string]any{"product_names": []any{}, "merchant": "", "status": "", "agent_id": nil, "per_page": 20}
	case "updates/index":
		props["updates"] = []any{}
		props["filters"] = map[string]any{}
	case "sheetorders/assign":
		props["orders"] = emptyPreviewPage()
		props["filters"] = map[string]any{}
		props["merchantUsers"] = []any{}
		props["ccUsers"] = []any{}
		props["productNames"] = []any{}
	case "dispatch/index":
		props["orders"] = emptyPreviewPage()
		props["agents"] = []any{}
		props["ccEmails"] = []any{}
		props["filters"] = map[string]any{}
	case "agent-order-scans/index":
		props["agents"] = []any{}
		props["recentScans"] = []any{}
	case "sheets/index":
		props["sheets"] = []any{}
		props["ccUsers"] = []any{}
		props["filters"] = map[string]any{}
	case "import/index":
		props["sheets"] = []any{}
		props["countries"] = []any{}
	case "incoming-sheet-orders/index":
		props["incomingOrders"] = emptyPreviewPage()
		props["filters"] = map[string]any{"search": "", "status": "all"}
		props["statusCounts"] = map[string]any{"pending": 0, "processing": 0, "processed": 0, "failed": 0, "skipped": 0}
	case "whatsapp/index":
		props["chatData"] = map[string]any{
			"conversations": []any{},
			"pagination":    map[string]any{"current_page": 1, "per_page": 50, "total": 0, "last_page": 1, "has_more_pages": false},
		}
	case "orders/bulk-expire":
		props["merchants"] = []any{}
		props["orders"] = emptyPreviewPage()
		props["filters"] = map[string]any{"from_date": "", "to_date": "", "merchant": "", "statuses": []any{}}
		props["hasPreviewed"] = true
	case "products/index":
		props["products"] = emptyPreviewPage()
		props["categories"] = []any{}
		props["units"] = []any{}
		props["merchantUsers"] = []any{}
		props["filters"] = map[string]any{}
	case "products/agent-transfers":
		props["agent"] = map[string]any{"id": 0, "name": "Preview Agent"}
		props["transfers"] = map[string]any{"data": []any{}, "search": ""}
		props["products"] = []any{}
		props["countries"] = []any{}
	case "products/transfer":
		props["products"] = []any{}
		props["agents"] = []any{}
	case "products/transferdetails":
		props["transfers"] = map[string]any{"data": []any{}}
		props["deductions"] = []any{}
		props["productId"] = 0
		props["agentId"] = 0
		props["totalTransferred"] = 0
		props["totalDeducted"] = 0
		props["remainingQuantity"] = 0
	case "shipments/index":
		props["shipments"] = emptyPreviewPage()
		props["stats"] = map[string]any{"expected_count": 0, "expected_units": 0, "arriving_soon": 0, "at_dock": 0, "received_count": 0, "units_received": 0, "discrepancies": 0}
		props["stage"] = "ALL"
	case "shipments/create":
		props["warehouses"] = []any{}
		props["defaultWarehouseCode"] = nil
	case "shipments/show":
		props["shipment"] = map[string]any{
			"id": 0, "shipment_number": "PREVIEW", "supplier": "Preview supplier", "supplier_reference": nil,
			"carrier": nil, "tracking_number": nil, "expected_on": nil, "cartons": nil, "warehouse_code": "",
			"warehouse_name": "Preview warehouse", "country": "", "status": "EXPECTED", "note": nil,
			"arrived_at": nil, "received_at": nil, "items": []any{},
		}
	case "inventory-deductions/index":
		props["merchantOptions"] = []any{}
		props["selectedMerchant"] = ""
		props["search"] = ""
		props["orders"] = emptyPreviewPage()
		props["products"] = []any{}
	case "deducted-orders/index":
		props["merchantOptions"] = []any{}
		props["selectedMerchant"] = ""
		props["isMerchant"] = false
		props["search"] = ""
		props["summary"] = map[string]any{"totalOrders": 0, "totalQuantity": 0, "productsAffected": 0, "totalRevenue": 0}
		props["orders"] = emptyPreviewPage()
	case "order-scans/index":
		props["scans"] = emptyPreviewPage()
		props["filters"] = map[string]any{"search": "", "date_from": nil, "date_to": nil}
	case "units/index":
		props["units"] = []any{}
	case "categories/index", "reqcategories/index":
		props["categories"] = []any{}
	case "budgets/index":
		props["budgets"] = []any{}
	case "budgets/show":
		props["budget"] = map[string]any{"budget_date": "2026-12-09", "initial_amount": "0", "spent_amount": "0", "current_amount": "0", "transactions": []any{}}
	case "finance-workflow/index":
		props["statusOptions"] = []any{}
		props["countries"] = []any{}
	case "clearance/index":
		props["orders"] = emptyPreviewPage()
		props["agents"] = []any{}
		props["filters"] = map[string]any{}
	case "requisitions/index":
		props["requisitions"] = emptyPreviewPage()
		props["categories"] = []any{}
		props["users"] = []any{}
		props["filters"] = map[string]any{}
	case "requisitions/show":
		props["requisition"] = map[string]any{"id": 0, "items": []any{}, "status": "Pending", "user": map[string]any{}, "category": map[string]any{}}
	case "report/index":
		props["merchants"] = []any{}
		props["statuses"] = []any{}
		props["dateFields"] = []string{"order_date", "delivery_date"}
		props["isMerchantUser"] = false
	case "unremitted/index", "undelivered/index":
		props["orders"] = emptyPreviewPage()
		props["merchantUsers"] = []any{}
		props["filters"] = map[string]any{}
	case "stk/index":
		props["orders"] = emptyPreviewPage()
		props["filters"] = map[string]any{}
		props["agents"] = []any{}
		props["callCenterUsers"] = []any{}
	case "users/index":
		props["users"] = emptyPreviewPage()
		props["countries"] = []any{}
		props["search"] = ""
		props["roleFilter"] = ""
		props["countryFilter"] = ""
	case "integrations/index":
		props["integrations"] = []any{}
		props["sheets"] = []any{}
		props["countryNames"] = map[string]any{}
		props["prefixSuggestions"] = []any{}
	case "integrations/partner-orders":
		props["integrations"] = []any{}
		props["sheets"] = []any{}
		props["canManage"] = true
		props["today"] = "2026-12-09"
	case "merchant-api-access/index":
		props["integrations"] = []any{}
		props["merchants"] = []any{}
		props["canManage"] = true
		props["currentMerchant"] = nil
		props["availableScopes"] = []any{}
		props["availableEvents"] = []any{}
		props["ccUsers"] = []any{}
		props["ccUsersByCountry"] = []any{}
		props["newCredentials"] = nil
	case "merchant-api-dashboard/index":
		props["canManage"] = true
		props["dashboardData"] = map[string]any{
			"stats": map[string]any{"requests": 0, "errors": 0, "latency": 0, "success_rate": nil, "active_integrations": 0, "total_integrations": 0},
			"chart": []any{}, "logs": []any{}, "integrations": []any{}, "externalConnections": []any{}, "endpointStats": []any{},
		}
	case "sidebar-permissions/index":
		props["sidebarData"] = map[string]any{"roles": []any{}, "sidebarItems": []any{}, "permissionsByRole": map[string]any{}}
	case "settings/profile":
		props["mustVerifyEmail"] = false
	case "errors/not-allowed":
		props["pageTitle"] = "Preview"
	case "welcome":
		props["canResetPassword"] = false
	case "auth/forgot-password", "auth/verify-email":
		props["status"] = ""
	case "auth/reset-password":
		props["token"] = ""
		props["email"] = ""
	}

	return props
}

func emptyPreviewPage() map[string]any {
	return map[string]any{
		"data": []any{}, "current_page": 1, "last_page": 1, "per_page": 20, "total": 0,
		"from": nil, "to": nil, "links": []any{},
	}
}
