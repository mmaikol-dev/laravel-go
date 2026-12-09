package routes

import (
	"strings"
	"time"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func orderScansPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query := db.Table("order_scans").
		Join("sheet_orders", "sheet_orders.id", "=", "order_scans.order_id").
		Select(
			"order_scans.id", "order_scans.order_no", "order_scans.product_name",
			"order_scans.quantity", "order_scans.scan_type", "order_scans.scanned_by", "order_scans.scanned_at",
		)
	query, err := scopeScanOrders(r, query, user)
	if err != nil {
		return nil, err
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(order_scans.order_no LIKE ? OR order_scans.product_name LIKE ? OR order_scans.scanned_by LIKE ?)", like, like, like)
	}
	if dateFrom := strings.TrimSpace(r.URL.Query().Get("date_from")); dateFrom != "" {
		query = query.WhereDate("order_scans.scanned_at", ">=", dateFrom)
	}
	if dateTo := strings.TrimSpace(r.URL.Query().Get("date_to")); dateTo != "" {
		query = query.WhereDate("order_scans.scanned_at", "<=", dateTo)
	}
	scans, err := query.
		OrderByDesc("order_scans.scanned_at").
		OrderByDesc("order_scans.id").
		Paginate[previewOrderScan](r, r.Page(50))
	if err != nil {
		return nil, err
	}
	props["scans"] = scans.WithQueryString()
	props["filters"] = queryValues(r, "search", "date_from", "date_to")
	return props, nil
}

func agentOrderScansPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	agents, err := previewUsers(r, user, "agent")
	if err != nil {
		return nil, err
	}
	query := db.Table("agent_assignment_scans").
		Join("sheet_orders", "sheet_orders.id", "=", "agent_assignment_scans.order_id").
		LeftJoin("users as agents", "agents.id", "=", "agent_assignment_scans.agent_id").
		LeftJoin("users as scanners", "scanners.id", "=", "agent_assignment_scans.scanned_by").
		Select(
			"agent_assignment_scans.id", "agent_assignment_scans.order_no", "agent_assignment_scans.scan_type",
			"agent_assignment_scans.scanned_at", "agents.name as agent_name", "scanners.name as scanned_by",
		)
	query, err = scopeScanOrders(r, query, user)
	if err != nil {
		return nil, err
	}
	scans, err := query.
		OrderByDesc("agent_assignment_scans.scanned_at").
		Limit(20).
		Get[previewAgentScan](r)
	if err != nil {
		return nil, err
	}
	props["agents"] = agents
	props["recentScans"] = scans
	return props, nil
}

func scopeScanOrders(r *web.Request, query *db.Query, user *models.User) (*db.Query, error) {
	if user.Role() == "g.o.d" {
		return query, nil
	}
	if user.Role() == "merchant" {
		return query.WhereEq("sheet_orders.merchant", user.Name), nil
	}
	country, err := previewCountryName(r, user)
	if err != nil {
		return nil, err
	}
	if country == "" {
		return query.WhereRaw("1 = 0"), nil
	}
	return query.WhereRaw("LOWER(TRIM(sheet_orders.country)) = ?", strings.ToLower(country)), nil
}

type previewOrderScan struct {
	ID          int64      `json:"id"`
	OrderNo     string     `json:"order_no"`
	ProductName *string    `json:"product_name"`
	Quantity    *int64     `json:"quantity"`
	ScanType    string     `json:"scan_type"`
	ScannedBy   *string    `json:"scanned_by"`
	ScannedAt   *time.Time `json:"scanned_at"`
}

type previewAgentScan struct {
	ID        int64      `json:"id"`
	OrderNo   string     `json:"order_no"`
	ScanType  string     `json:"scan_type"`
	ScannedAt *time.Time `json:"scanned_at"`
	AgentName *string    `json:"agent_name"`
	ScannedBy *string    `json:"scanned_by"`
}
