package routes

import (
	"encoding/json"
	"strings"
	"time"

	orderhandlers "app/handlers/orders"
	"app/models"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"
)

func loadUIPreviewProps(r *web.Request, component string) (inertia.Props, error) {
	props := previewDefaults(component)

	switch component {
	case "dashboard":
		return dashboardPreviewProps(r, props)
	case "sheetorders/assign":
		return assignPreviewProps(r, props)
	case "dispatch/index":
		return dispatchPreviewProps(r, props)
	case "updates/index":
		return updatesPreviewProps(r, props)
	case "incoming-sheet-orders/index":
		return incomingOrdersPreviewProps(r, props)
	case "clearance/index":
		return clearancePreviewProps(r, props)
	case "undelivered/index":
		return undeliveredPreviewProps(r, props)
	case "unremitted/index":
		return unremittedPreviewProps(r, props)
	case "orders/bulk-expire":
		return bulkExpirePreviewProps(r, props)
	case "report/index":
		return reportPreviewProps(r, props)
	case "transactions/index":
		return transactionsPreviewProps(r, props)
	case "stk/index":
		return stkPreviewProps(r, props)
	case "users/index":
		return usersPreviewProps(r, props)
	case "products/index":
		return productsPreviewProps(r, props)
	case "categories/index":
		return categoriesPreviewProps(r, props)
	case "reqcategories/index":
		return requisitionCategoriesPreviewProps(r, props)
	case "units/index":
		return unitsPreviewProps(r, props)
	case "sheets/index":
		return sheetsPreviewProps(r, props)
	case "import/index":
		return importPreviewProps(r, props)
	case "order-scans/index":
		return orderScansPreviewProps(r, props)
	case "agent-order-scans/index":
		return agentOrderScansPreviewProps(r, props)
	case "budgets/index":
		return budgetsPreviewProps(r, props)
	case "budgets/show":
		return budgetShowPreviewProps(r, props)
	case "requisitions/index":
		return requisitionsPreviewProps(r, props)
	case "requisitions/show":
		return requisitionShowPreviewProps(r, props)
	case "waredash/index":
		return warehousePreviewProps(r, props)
	case "stats/index":
		return statsPreviewProps(r, props)
	}

	return props, nil
}

func dashboardPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}

	totalOrderCount, err := query.Count(r)
	if err != nil {
		return nil, err
	}
	totalOrders := int64(totalOrderCount)
	totalRevenue, err := query.Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return nil, err
	}
	totalQuantity, err := query.Sum[int64](r, "quantity")
	if err != nil {
		return nil, err
	}
	totalCustomers, err := query.CountDistinct(r, "client_name")
	if err != nil {
		return nil, err
	}
	statusRows, err := query.
		Select("status").
		SelectRaw("COUNT(*) AS total_orders, SUM(COALESCE(amount, 0)) AS total_amount").
		GroupBy("status").
		Get[previewStatusTotal](r)
	if err != nil {
		return nil, err
	}
	topProducts, err := query.
		WhereNotNull("product_name").
		Where("product_name", "!=", "").
		Select("product_name").
		SelectRaw("COUNT(*) AS order_count, SUM(COALESCE(quantity, 0)) AS total_quantity, SUM(COALESCE(amount, 0)) AS total_revenue").
		GroupBy("product_name").
		OrderByDesc("total_revenue").
		Limit(5).
		Get[previewProductTotal](r)
	if err != nil {
		return nil, err
	}
	countries, err := db.Table("countries").OrderBy("name").Pluck[string](r, "name")
	if err != nil {
		return nil, err
	}
	productOptions, err := query.
		WhereNotNull("product_name").
		Where("product_name", "!=", "").
		Distinct().
		OrderBy("product_name").
		Pluck[string](r, "product_name")
	if err != nil {
		return nil, err
	}

	statusSummary := make([]map[string]any, 0, len(statusRows))
	var pending, completed, cancelled, scheduled, delivered int64
	for _, row := range statusRows {
		status := strings.TrimSpace(valueOrEmpty(row.Status))
		statusSummary = append(statusSummary, map[string]any{
			"status":      status,
			"totalOrders": row.TotalOrders,
			"totalAmount": row.TotalAmount.Float64(),
		})
		switch strings.ToLower(status) {
		case "pending", "new orders":
			pending += row.TotalOrders
		case "completed":
			completed += row.TotalOrders
		case "cancelled":
			cancelled += row.TotalOrders
		case "scheduled", "dispatched":
			scheduled += row.TotalOrders
		case "delivered":
			delivered += row.TotalOrders
		}
	}

	averageOrderValue := 0.0
	if totalOrders > 0 {
		averageOrderValue = totalRevenue.Float64() / float64(totalOrders)
	}
	totalRevenueValue := totalRevenue.Float64()
	metrics := map[string]any{
		"totalOrders": totalOrders, "totalRevenue": totalRevenueValue, "avgOrderValue": averageOrderValue,
		"totalCustomers": totalCustomers, "pendingOrders": pending, "completedOrders": completed,
		"cancelledOrders": cancelled, "scheduledOrders": scheduled, "deliveredOrScheduledCount": delivered + scheduled,
		"rateFromLead": 0, "completionRate": percentage(completed, totalOrders),
		"cancellationRate": percentage(cancelled, totalOrders), "deliveryRate": percentage(delivered, totalOrders),
	}
	kpiMetrics := map[string]any{
		"totalLeads": totalOrders, "duplicateLeads": 0, "totalOrders": totalOrders, "totalRevenue": totalRevenueValue,
		"confirmedOrders": scheduled + delivered, "deliveredOrders": delivered, "pendingOrders": pending,
		"shippedOrders": scheduled, "returnedOrders": 0, "remittedAmount": 0, "productsCount": len(productOptions),
		"stockAvailable": 0, "agentStockAvailable": 0, "lowStockProducts": 0, "codCollected": nil,
		"courierHeldAmount": nil, "upsellRate": nil, "confirmationRate": percentage(scheduled+delivered, totalOrders),
		"deliveryRate": percentage(delivered, totalOrders), "returnRate": 0, "averageOrderValue": averageOrderValue,
	}

	topProductRows := make([]map[string]any, 0, len(topProducts))
	for _, row := range topProducts {
		topProductRows = append(topProductRows, map[string]any{
			"product_name": row.ProductName, "order_count": row.OrderCount, "confirmed_count": 0,
			"total_quantity": row.TotalQuantity, "total_revenue": row.TotalRevenue.Float64(),
		})
	}

	props["userName"] = user.Name
	props["userRole"] = user.Role()
	props["countryLabel"] = "All countries"
	props["countryOptions"] = countries
	props["productOptions"] = productOptions
	props["needsYou"] = zeroNeedsYou()
	props["needsYouSample"] = false
	props["dashboardReport"] = map[string]any{
		"countryOptions": countries, "productOptions": productOptions, "userName": user.Name, "userRole": user.Role(),
		"chartData": []any{}, "dailyTrend": []any{}, "statusSummary": statusSummary,
		"metrics": metrics, "kpiMetrics": kpiMetrics, "topProducts": topProductRows,
		"productPerformance": []any{}, "recentOrders": []any{},
		"deliveryStats": map[string]any{"totalWithDelivery": totalOrders, "delivered": delivered, "pendingDelivery": pending, "deliveryRate": percentage(delivered, totalOrders)},
	}
	props["selectedCurrency"] = "KES"
	props["totalQuantity"] = totalQuantity

	return props, nil
}

func assignPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	filters, err := r.Query[orderhandlers.OrderFilters]()
	if err != nil {
		return nil, err
	}
	query, err = orderhandlers.ApplyOrderFilters(query, filters, user.Role())
	if err != nil {
		return nil, err
	}
	total, err := query.Count(r)
	if err != nil {
		return nil, err
	}
	orders, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(50))
	if err != nil {
		return nil, err
	}
	metadataQuery, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	metadata, err := metadataQuery.
		WhereNotNull("merchant").
		WhereNotNull("sheet_id").
		WhereNotNull("sheet_name").
		Select("merchant", "sheet_id", "sheet_name").
		Distinct().
		Get[previewSheetMetadata](r)
	if err != nil {
		return nil, err
	}

	merchants := make([]string, 0)
	ccUsers := make([]string, 0)
	productNames := make([]string, 0)
	merchantData := map[string]any{}
	merchantSet := map[string]struct{}{}
	merchantSheets := map[string]map[string]struct{}{}
	for _, row := range metadata {
		if row.Merchant == "" || row.SheetID == nil || row.SheetName == "" {
			continue
		}
		if _, ok := merchantSet[row.Merchant]; !ok {
			merchants = append(merchants, row.Merchant)
			merchantSet[row.Merchant] = struct{}{}
			merchantData[row.Merchant] = map[string]any{
				"sheet_id": row.SheetID, "sheet_names": []string{},
			}
			merchantSheets[row.Merchant] = map[string]struct{}{}
		}
		if _, ok := merchantSheets[row.Merchant][row.SheetName]; ok {
			continue
		}
		merchantSheets[row.Merchant][row.SheetName] = struct{}{}
		data := merchantData[row.Merchant].(map[string]any)
		data["sheet_names"] = append(data["sheet_names"].([]string), row.SheetName)
	}
	if user.Role() == "merchant" {
		merchants = []string{user.Name}
	}
	ccQuery, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	ccUsers, err = ccQuery.
		WhereNotNull("cc_email").
		WhereRaw("TRIM(cc_email) <> ''").
		Distinct().
		OrderBy("cc_email").
		Pluck[string](r, "cc_email")
	if err != nil {
		return nil, err
	}
	productsQuery, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	productNames, err = productsQuery.
		WhereNotNull("product_name").
		Where("product_name", "!=", "").
		Distinct().
		OrderBy("product_name").
		Pluck[string](r, "product_name")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["totalOrders"] = total
	props["merchantUsers"] = merchants
	props["merchantData"] = merchantData
	props["ccUsers"] = ccUsers
	props["productNames"] = productNames
	props["filters"] = queryValues(r, "country", "merchant", "cc_email", "status", "product_name", "from_date", "to_date")

	return props, nil
}

func dispatchPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	query = query.WhereIn("status", []string{"scheduled", "dispatched", "delivered"})

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(order_no LIKE ? OR product_name LIKE ? OR client_name LIKE ?)", like, like, like)
	}
	for _, filter := range []struct {
		key    string
		column string
	}{
		{"agent", "agent"},
		{"country", "country"},
		{"order_type", "order_type"},
		{"cc_email", "cc_email"},
	} {
		if value := strings.TrimSpace(r.URL.Query().Get(filter.key)); value != "" {
			query = query.WhereEq(filter.column, value)
		}
	}
	if from := r.URL.Query().Get("start_date"); from != "" {
		query = query.WhereRaw("DATE(delivery_date) >= ?", from)
	}
	if to := r.URL.Query().Get("end_date"); to != "" {
		query = query.WhereRaw("DATE(delivery_date) <= ?", to)
	}
	orders, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(50))
	if err != nil {
		return nil, err
	}
	ccQuery, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	ccEmails, err := ccQuery.
		WhereIn("status", []string{"scheduled", "dispatched", "delivered"}).
		WhereNotNull("cc_email").
		WhereRaw("TRIM(cc_email) <> ''").
		Distinct().
		OrderBy("cc_email").
		Pluck[string](r, "cc_email")
	if err != nil {
		return nil, err
	}
	agents, err := previewUsers(r, user, "agent")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["agents"] = agents
	props["ccEmails"] = ccEmails
	props["filters"] = queryValues(r, "search", "start_date", "end_date", "agent", "country", "order_type", "cc_email")
	return props, nil
}

func updatesPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	type updateOrder struct {
		ID                         int64      `json:"id"`
		OrderNo                    string     `json:"order_no"`
		SheetID                    *string    `json:"sheet_id"`
		SheetName                  string     `json:"sheet_name"`
		Merchant                   string     `json:"merchant"`
		Status                     *string    `json:"status"`
		DeliveryDate               *time.Time `json:"delivery_date"`
		Instructions               *string    `json:"instructions"`
		EditedAt                   *time.Time `json:"edited_at"`
		SheetUpdateAttempts        int64      `json:"sheet_update_attempts"`
		SheetUpdateLastError       *string    `json:"sheet_update_last_error"`
		SheetUpdateLastAttemptedAt *time.Time `json:"sheet_update_last_attempted_at"`
	}

	query, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	query = query.
		WhereNotNull("edited_at").
		WhereNotNull("sheet_id").
		WhereNotNull("sheet_name")
	if country := strings.TrimSpace(r.URL.Query().Get("country")); country != "" {
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country))
	}
	updates, err := query.
		Select("id", "order_no", "sheet_id", "sheet_name", "merchant", "status", "delivery_date", "instructions", "edited_at", "sheet_update_attempts", "sheet_update_last_error", "sheet_update_last_attempted_at").
		OrderBy("edited_at").
		Limit(500).
		Get[updateOrder](r)
	if err != nil {
		return nil, err
	}

	props["updates"] = updates
	props["filters"] = queryValues(r, "search", "country")
	return props, nil
}

func incomingOrdersPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	type incomingOrder struct {
		ID           int64           `json:"id"`
		OrderNo      *string         `json:"order_no"`
		SheetID      *string         `json:"sheet_id"`
		SheetName    *string         `json:"sheet_name"`
		Status       string          `json:"status"`
		Attempts     int64           `json:"attempts"`
		ErrorMessage *string         `json:"error_message"`
		Payload      json.RawMessage `json:"payload"`
		ProcessedAt  *time.Time      `json:"processed_at"`
		AvailableAt  *time.Time      `json:"available_at"`
		CreatedAt    *time.Time      `json:"created_at"`
		UpdatedAt    *time.Time      `json:"updated_at"`
	}
	type countRow struct {
		Status string `json:"status"`
		Total  int64  `json:"total"`
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	query := db.Table("incoming_sheet_orders")
	if status != "" && status != "all" {
		query = query.WhereEq("status", status)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(order_no LIKE ? OR sheet_id LIKE ? OR sheet_name LIKE ?)", like, like, like)
	}
	incoming, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[incomingOrder](r, r.Page(50))
	if err != nil {
		return nil, err
	}
	counts, err := db.Table("incoming_sheet_orders").
		Select("status").
		SelectRaw("COUNT(*) AS total").
		GroupBy("status").
		Get[countRow](r)
	if err != nil {
		return nil, err
	}
	statusCounts := map[string]int64{"all": 0, "pending": 0, "processing": 0, "processed": 0, "skipped": 0, "failed": 0}
	for _, row := range counts {
		statusCounts["all"] += row.Total
		statusCounts[row.Status] = row.Total
	}

	props["incomingOrders"] = incoming.WithQueryString()
	props["filters"] = map[string]any{"search": search, "status": status}
	if status == "" {
		props["filters"].(map[string]any)["status"] = "all"
	}
	props["statusCounts"] = statusCounts
	return props, nil
}

func clearancePreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	query = query.
		WhereNotNull("agent").
		Where("agent", "!=", "").
		Where("agent", "!=", "Remitted")
	if agent := r.URL.Query().Get("agent"); agent != "" {
		query = query.WhereEq("agent", agent)
	}
	if from := r.URL.Query().Get("from_date"); from != "" {
		query = query.WhereRaw("DATE(delivery_date) >= ?", from)
	}
	if to := r.URL.Query().Get("to_date"); to != "" {
		query = query.WhereRaw("DATE(delivery_date) <= ?", to)
	}
	orders, err := query.
		OrderByDesc("delivery_date").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(100))
	if err != nil {
		return nil, err
	}
	agents, err := previewUsers(r, user, "agent")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["agents"] = agents
	props["filters"] = queryValues(r, "agent", "from_date", "to_date")
	return props, nil
}

func undeliveredPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	query, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	query = query.
		WhereNotNull("code").
		Where("code", "!=", "").
		WhereRaw("(status IS NULL OR LOWER(status) <> ?)", "delivered")
	if merchant := strings.TrimSpace(r.URL.Query().Get("merchant")); merchant != "" {
		query = query.WhereEq("merchant", merchant)
	}
	if status := splitQueryValues(r.URL.Query().Get("status")); len(status) > 0 {
		query = query.WhereIn("status", status)
	}
	if from := r.URL.Query().Get("from_date"); from != "" {
		query = query.WhereRaw("DATE(delivery_date) >= ?", from)
	}
	if to := r.URL.Query().Get("to_date"); to != "" {
		query = query.WhereRaw("DATE(delivery_date) <= ?", to)
	}
	orders, err := query.
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(100))
	if err != nil {
		return nil, err
	}
	merchantQuery, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	merchants, err := merchantQuery.
		WhereNotNull("merchant").
		Where("merchant", "!=", "").
		Distinct().
		OrderBy("merchant").
		Pluck[string](r, "merchant")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["merchantUsers"] = merchants
	props["filters"] = queryValues(r, "merchant", "status", "from_date", "to_date")
	return props, nil
}

func unremittedPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	query, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	query = query.
		WhereNotNull("code").
		WhereRaw("LOWER(status) = ?", "delivered").
		WhereRaw("(agent IS NULL OR agent <> ?)", "Remitted")
	if merchant := strings.TrimSpace(r.URL.Query().Get("merchant")); merchant != "" {
		query = query.WhereEq("merchant", merchant)
	}
	if from := r.URL.Query().Get("from_date"); from != "" {
		query = query.WhereRaw("DATE(delivery_date) >= ?", from)
	}
	if to := r.URL.Query().Get("to_date"); to != "" {
		query = query.WhereRaw("DATE(delivery_date) <= ?", to)
	}
	orders, err := query.
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(100))
	if err != nil {
		return nil, err
	}
	merchantQuery, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	merchants, err := merchantQuery.
		WhereNotNull("merchant").
		Where("merchant", "!=", "").
		Distinct().
		OrderBy("merchant").
		Pluck[string](r, "merchant")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["merchantUsers"] = merchants
	props["filters"] = queryValues(r, "merchant", "from_date", "to_date")
	return props, nil
}

func bulkExpirePreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	merchants, err := query.
		WhereNotNull("merchant").
		Where("merchant", "!=", "").
		Distinct().
		OrderBy("merchant").
		Pluck[string](r, "merchant")
	if err != nil {
		return nil, err
	}

	filters := map[string]any{
		"from_date": r.URL.Query().Get("from_date"),
		"to_date":   r.URL.Query().Get("to_date"),
		"merchant":  r.URL.Query().Get("merchant"),
		"statuses":  splitQueryValues(r.URL.Query().Get("statuses")),
	}
	hasPreviewed := r.URL.Query().Has("from_date") || r.URL.Query().Has("to_date") ||
		r.URL.Query().Has("merchant") || r.URL.Query().Has("statuses")
	props["orders"] = nil
	if hasPreviewed {
		query, err = orderQueryForPreview(r, user)
		if err != nil {
			return nil, err
		}
		fromDate, toDate := filters["from_date"].(string), filters["to_date"].(string)
		if fromDate != "" {
			query = query.WhereRaw("delivery_date >= ?", fromDate+" 00:00:00")
		}
		if toDate != "" {
			query = query.WhereRaw("delivery_date <= ?", toDate+" 23:59:59")
		}
		if merchant := filters["merchant"].(string); merchant != "" {
			query = query.WhereEq("merchant", merchant)
		}
		if statuses := filters["statuses"].([]string); len(statuses) > 0 {
			query = query.WhereIn("status", statuses)
		}
		orders, err := query.
			Select("id", "order_no", "client_name", "product_name", "merchant", "status", "delivery_date", "amount", "quantity").
			OrderBy("delivery_date").
			OrderBy("id").
			Paginate[models.SheetOrder](r, r.Page(25))
		if err != nil {
			return nil, err
		}
		props["orders"] = orders.WithQueryString()
	}
	props["merchants"] = merchants
	props["filters"] = filters
	props["hasPreviewed"] = hasPreviewed
	return props, nil
}

func reportPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	query, err := orderQueryForPreview(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	merchants, err := query.
		WhereNotNull("merchant").
		Where("merchant", "!=", "").
		Distinct().
		OrderBy("merchant").
		Pluck[string](r, "merchant")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r)
	props["merchants"] = merchants
	props["statuses"] = []string{"Scheduled", "Dispatched", "Followup", "New Orders", "Pending", "Delivered", "Cancelled", "Expired", "Returned", "WrongContact"}
	props["dateFields"] = []string{"delivery_date", "order_date"}
	props["isMerchantUser"] = user.Role() == "merchant"
	return props, nil
}

func transactionsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	type transaction struct {
		ID                int64      `json:"id"`
		TransactionID     string     `json:"transaction_id"`
		AccountNumber     string     `json:"account_number"`
		Amount            string     `json:"amount"`
		PayerPhone        string     `json:"payer_phone"`
		BusinessShortcode *string    `json:"business_shortcode"`
		Processed         bool       `json:"processed"`
		CreatedAt         *time.Time `json:"created_at"`
	}

	query := db.Table("c2b_transactions")
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(transaction_id LIKE ? OR account_number LIKE ? OR payer_phone LIKE ? OR business_shortcode LIKE ?)", like, like, like, like)
	}
	switch r.URL.Query().Get("status") {
	case "processed":
		query = query.WhereEq("processed", true)
	case "pending":
		query = query.WhereEq("processed", false)
	}
	if from := r.URL.Query().Get("start_date"); from != "" {
		query = query.WhereRaw("DATE(created_at) >= ?", from)
	}
	if to := r.URL.Query().Get("end_date"); to != "" {
		query = query.WhereRaw("DATE(created_at) <= ?", to)
	}

	total, err := query.Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return nil, err
	}
	totalRecords, err := query.Count(r)
	if err != nil {
		return nil, err
	}
	transactions, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[transaction](r, r.Page(100))
	if err != nil {
		return nil, err
	}

	props["transactionReport"] = map[string]any{
		"transactions": transactions.WithQueryString(),
		"summary":      map[string]any{"totalAmount": total.Float64(), "totalRecords": totalRecords},
	}
	props["filters"] = queryValues(r, "search", "status", "start_date", "end_date")
	return props, nil
}

func stkPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	query = query.WhereIn("status", []string{"scheduled", "dispatched", "delivered"})
	if user.Role() == "agent" {
		query = query.WhereEq("agent_id", user.ID)
	}
	for _, filter := range []struct {
		key    string
		column string
	}{
		{"agent", "agent"},
		{"cc_name", "cc_email"},
		{"search", "order_no"},
		{"status", "status"},
	} {
		if value := strings.TrimSpace(r.URL.Query().Get(filter.key)); value != "" {
			query = query.WhereEq(filter.column, value)
		}
	}
	if from := r.URL.Query().Get("start_date"); from != "" {
		query = query.WhereRaw("DATE(delivery_date) >= ?", from)
	}
	if to := r.URL.Query().Get("end_date"); to != "" {
		query = query.WhereRaw("DATE(delivery_date) <= ?", to)
	}
	orders, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[models.SheetOrder](r, r.Page(30))
	if err != nil {
		return nil, err
	}
	agents, err := previewUsers(r, user, "agent")
	if err != nil {
		return nil, err
	}
	callCenterUsers, err := previewUsers(r, user, "callcenter1")
	if err != nil {
		return nil, err
	}

	props["orders"] = orders.WithQueryString()
	props["agents"] = agents
	props["callCenterUsers"] = callCenterUsers
	props["filters"] = queryValues(r, "search", "status", "start_date", "end_date", "agent", "cc_name")
	return props, nil
}

func orderQueryForPreview(r *web.Request, user *models.User) (*db.Query, error) {
	if user == nil {
		return nil, auth.ErrUnauthenticated
	}
	return orderhandlers.VisibleOrderQuery(r, user)
}

func previewUsers(r *web.Request, user *models.User, role string) ([]previewUser, error) {
	query := db.Table("users").Select("id", "name", "email")
	if role != "" {
		query = query.WhereEq("roles", role)
	}
	if user.Role() != "g.o.d" {
		if user.CountryID == nil {
			return []previewUser{}, nil
		}
		query = query.WhereEq("country_id", *user.CountryID)
	}
	return query.OrderBy("name").Get[previewUser](r)
}

func queryValues(r *web.Request, keys ...string) map[string]any {
	values := make(map[string]any, len(keys))
	for _, key := range keys {
		value := r.URL.Query()[key]
		if len(value) > 1 {
			values[key] = value
		} else if len(value) == 1 && value[0] != "" {
			values[key] = value[0]
		}
	}
	return values
}

func splitQueryValues(value string) []string {
	items := strings.Split(value, ",")
	values := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}

func percentage(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func zeroNeedsYou() map[string]any {
	return map[string]any{
		"toConfirm": 0, "outOfStock": 0, "toPrepare": 0,
		"readyForCourier": 0, "expectedBack": 0, "cashUpsToSettle": 0,
	}
}

type previewStatusTotal struct {
	Status      *string         `json:"status"`
	TotalOrders int64           `json:"total_orders"`
	TotalAmount numeric.Decimal `json:"total_amount"`
}

type previewProductTotal struct {
	ProductName   string          `json:"product_name"`
	OrderCount    int64           `json:"order_count"`
	TotalQuantity int64           `json:"total_quantity"`
	TotalRevenue  numeric.Decimal `json:"total_revenue"`
}

type previewSheetMetadata struct {
	Merchant  string  `json:"merchant"`
	SheetID   *string `json:"sheet_id"`
	SheetName string  `json:"sheet_name"`
}

type previewUser struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Email *string `json:"email"`
}
