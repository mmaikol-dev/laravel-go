package routes

import (
	"strings"
	"time"

	"app/models"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"
)

func statsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	filters := map[string]string{
		"date_range": r.URL.Query().Get("date_range"),
		"date_field": r.URL.Query().Get("date_field"),
		"date_from":  r.URL.Query().Get("date_from"),
		"date_to":    r.URL.Query().Get("date_to"),
		"cc_email":   r.URL.Query().Get("cc_email"),
		"merchant":   r.URL.Query().Get("merchant"),
		"status":     r.URL.Query().Get("status"),
		"country":    r.URL.Query().Get("country"),
		"product":    r.URL.Query().Get("product"),
	}
	if filters["date_range"] == "" {
		filters["date_range"] = "all_time"
	}
	if filters["date_range"] == "custom" {
		_, fromErr := time.Parse("2006-01-02", filters["date_from"])
		_, toErr := time.Parse("2006-01-02", filters["date_to"])
		if filters["date_from"] == "" || filters["date_to"] == "" || fromErr != nil || toErr != nil {
			filters["date_range"] = "all_time"
			filters["date_from"] = ""
			filters["date_to"] = ""
		}
	}
	switch filters["date_range"] {
	case "all_time", "custom", "today", "yesterday", "last_30_days", "last_90_days",
		"this_month", "last_month", "this_year", "this_week", "last_week":
	default:
		filters["date_range"] = "all_time"
	}
	if filters["date_field"] != "delivery_date" {
		filters["date_field"] = "order_date"
	}

	type previewStatsMonth struct {
		Month  string `json:"month"`
		Orders int64  `json:"orders"`
	}

	type previewStatsTrend struct {
		Date      string          `json:"date"`
		Orders    int64           `json:"orders"`
		Revenue   numeric.Decimal `json:"revenue"`
		Delivered int64           `json:"delivered"`
	}

	query, err := filteredStatsOrderQuery(r, user, filters)
	if err != nil {
		return nil, err
	}
	totalOrders, err := query.Count(r)
	if err != nil {
		return nil, err
	}
	totalRevenue, err := query.Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return nil, err
	}
	totalQuantity, err := query.Sum[int64](r, "quantity")
	if err != nil {
		return nil, err
	}
	statusRows, err := query.
		Select("status").
		SelectRaw("COUNT(*) AS total, SUM(COALESCE(amount, 0)) AS revenue").
		GroupBy("status").
		OrderByDesc("total").
		Get[previewStatsStatus](r)
	if err != nil {
		return nil, err
	}
	ordersByStatus := make([]map[string]any, 0, len(statusRows))
	statusCounts := map[string]int64{}
	for _, row := range statusRows {
		status := valueOrEmpty(row.Status)
		if status == "" {
			status = "Unknown"
		}
		statusCounts[strings.ToLower(strings.TrimSpace(status))] = row.Total
		ordersByStatus = append(ordersByStatus, map[string]any{
			"status": status, "total": row.Total, "revenue": row.Revenue.Float64(),
			"percentage": rate(row.Total, int64(totalOrders)),
		})
	}
	rates := statsRates(statusCounts, int64(totalOrders))

	agents, err := query.
		WhereNotNull("cc_email").
		Where("cc_email", "!=", "").
		Select("cc_email").
		SelectRaw(
			"COUNT(*) AS total_orders, SUM(COALESCE(amount, 0)) AS total_revenue, " +
				"SUM(CASE WHEN LOWER(status) IN ('delivered', 'completed') THEN 1 ELSE 0 END) AS delivered_orders, " +
				"SUM(CASE WHEN LOWER(status) IN ('cancelled', 'canceled') THEN 1 ELSE 0 END) AS cancelled_orders, " +
				"SUM(CASE WHEN LOWER(status) = 'pending' THEN 1 ELSE 0 END) AS pending_orders, " +
				"SUM(CASE WHEN LOWER(status) = 'scheduled' THEN 1 ELSE 0 END) AS scheduled_orders, " +
				"AVG(amount) AS avg_order_value",
		).
		GroupBy("cc_email").
		OrderByDesc("total_orders").
		Limit(12).
		Get[previewStatsAgent](r)
	if err != nil {
		return nil, err
	}
	agentPerformance := make([]map[string]any, 0, len(agents))
	for _, agent := range agents {
		agentPerformance = append(agentPerformance, map[string]any{
			"cc_email": agent.Email, "total_orders": agent.TotalOrders, "total_revenue": agent.TotalRevenue.Float64(),
			"delivered_orders": agent.DeliveredOrders, "cancelled_orders": agent.CancelledOrders,
			"pending_orders": agent.PendingOrders, "scheduled_orders": agent.ScheduledOrders,
			"avg_order_value": agent.AverageOrderValue.Float64(),
			"delivery_rate":   rate(agent.DeliveredOrders, agent.TotalOrders),
			"schedule_rate":   rate(agent.ScheduledOrders, agent.TotalOrders),
		})
	}

	merchants, err := query.
		WhereNotNull("merchant").
		Where("merchant", "!=", "").
		Select("merchant").
		SelectRaw("COUNT(*) AS total, SUM(COALESCE(amount, 0)) AS revenue").
		GroupBy("merchant").
		OrderByDesc("total").
		Limit(8).
		Get[previewStatsMerchant](r)
	if err != nil {
		return nil, err
	}
	ordersByMerchant := make([]map[string]any, 0, len(merchants))
	for _, merchant := range merchants {
		ordersByMerchant = append(ordersByMerchant, map[string]any{
			"merchant": merchant.Merchant, "total": merchant.Total, "revenue": merchant.Revenue.Float64(),
		})
	}
	countries, err := query.
		WhereNotNull("country").
		Where("country", "!=", "").
		Select("country").
		SelectRaw("COUNT(*) AS total, SUM(COALESCE(amount, 0)) AS revenue").
		GroupBy("country").
		OrderByDesc("total").
		Limit(8).
		Get[previewStatsCountry](r)
	if err != nil {
		return nil, err
	}
	ordersByCountry := make([]map[string]any, 0, len(countries))
	for _, country := range countries {
		ordersByCountry = append(ordersByCountry, map[string]any{
			"country": country.Country, "total": country.Total, "revenue": country.Revenue.Float64(),
		})
	}
	products, err := query.
		WhereNotNull("product_name").
		Where("product_name", "!=", "").
		Select("product_name").
		SelectRaw("COUNT(*) AS total, SUM(COALESCE(quantity, 0)) AS quantity, SUM(COALESCE(amount, 0)) AS revenue").
		GroupBy("product_name").
		OrderByDesc("total").
		Limit(8).
		Get[previewStatsProduct](r)
	if err != nil {
		return nil, err
	}
	topProducts := make([]map[string]any, 0, len(products))
	for _, product := range products {
		topProducts = append(topProducts, map[string]any{
			"product_name": product.Name, "total": product.Total,
			"quantity": product.Quantity, "revenue": product.Revenue.Float64(),
		})
	}
	dateField := filters["date_field"]
	monthlyQuery := query.WhereNotNull(dateField)
	if filters["date_range"] == "all_time" {
		start := date.Now(r).AddDate(0, -11, 0)
		monthlyQuery = monthlyQuery.WhereDate(dateField, ">=", time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, start.Location()))
	}
	monthlyRows, err := monthlyQuery.
		SelectRaw("DATE_FORMAT("+dateField+", '%Y-%m') AS month, COUNT(*) AS orders").
		GroupBy("month").
		OrderBy("month").
		Get[previewStatsMonth](r)
	if err != nil {
		return nil, err
	}
	ordersByMonth := make([]map[string]any, 0, len(monthlyRows))
	for _, row := range monthlyRows {
		ordersByMonth = append(ordersByMonth, map[string]any{"month": row.Month, "orders": row.Orders})
	}
	trendQuery, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	if filters["date_range"] == "all_time" {
		trendQuery = trendQuery.WhereDate(dateField, ">=", date.Now(r).AddDate(0, 0, -30))
	} else {
		start, end, err := statsDateRange(r, filters)
		if err != nil {
			return nil, err
		}
		if start != "" {
			trendQuery = trendQuery.WhereDate(dateField, ">=", start)
		}
		if end != "" {
			trendQuery = trendQuery.WhereDate(dateField, "<=", end)
		}
	}
	trendRows, err := trendQuery.
		SelectRaw(
			"DATE("+dateField+") AS date, COUNT(*) AS orders, SUM(COALESCE(amount, 0)) AS revenue, "+
				"SUM(CASE WHEN LOWER(status) IN ('delivered', 'completed') THEN 1 ELSE 0 END) AS delivered",
		).
		GroupBy("date").
		OrderBy("date").
		Get[previewStatsTrend](r)
	if err != nil {
		return nil, err
	}
	dailyTrend := make([]map[string]any, 0, len(trendRows))
	for _, row := range trendRows {
		dailyTrend = append(dailyTrend, map[string]any{
			"date": row.Date, "orders": row.Orders, "revenue": row.Revenue.Float64(), "delivered": row.Delivered,
		})
	}
	recent, err := query.
		Select(
			"id", "order_no", "order_date", "client_name", "amount", "quantity", "status",
			"cc_email", "merchant", "product_name", "country", "city",
		).
		OrderByDesc("order_date").
		Limit(12).
		Get[models.SheetOrder](r)
	if err != nil {
		return nil, err
	}
	recentOrders := make([]map[string]any, 0, len(recent))
	for _, order := range recent {
		recentOrders = append(recentOrders, map[string]any{
			"id": order.ID, "order_no": order.OrderNo, "order_date": order.OrderDate,
			"client_name": order.ClientName, "amount": decimalValue(order.Amount),
			"quantity": intPointerValue(order.Quantity), "status": order.Status,
			"cc_email": order.CCEmail, "merchant": order.Merchant, "product_name": order.ProductName,
			"country": order.Country, "city": order.City,
		})
	}

	filterOptions, err := statsFilterOptions(r, user)
	if err != nil {
		return nil, err
	}
	now := date.Now(r)
	overdueScheduled, overdueScheduledSummary, err := overdueStats(r, user, "scheduled", "delivery_date", now)
	if err != nil {
		return nil, err
	}
	overduePending, overduePendingSummary, err := overdueStats(r, user, "pending", "order_date", now)
	if err != nil {
		return nil, err
	}

	average := 0.0
	if totalOrders > 0 {
		average = totalRevenue.Float64() / float64(totalOrders)
	}
	props["statsReport"] = map[string]any{
		"summary": map[string]any{
			"totalOrders": totalOrders, "totalRevenue": totalRevenue.Float64(),
			"averageOrderValue": average, "totalQuantity": totalQuantity,
		},
		"ordersByStatus": ordersByStatus, "rates": rates, "agentPerformance": agentPerformance,
		"overdueScheduled": overdueScheduled, "overdueScheduledSummary": overdueScheduledSummary,
		"overduePending": overduePending, "overduePendingSummary": overduePendingSummary,
		"ordersByMerchant": ordersByMerchant, "ordersByMonth": ordersByMonth, "dailyTrend": dailyTrend,
		"topProducts": topProducts, "ordersByCountry": ordersByCountry, "recentOrders": recentOrders,
		"filterOptions": filterOptions, "filters": filters,
	}
	return props, nil
}

func filteredStatsOrderQuery(r *web.Request, user *models.User, filters map[string]string) (*db.Query, error) {
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	dateField := filters["date_field"]
	if dateField != "delivery_date" {
		dateField = "order_date"
	}
	start, end, err := statsDateRange(r, filters)
	if err != nil {
		return nil, err
	}
	if start != "" {
		query = query.WhereDate(dateField, ">=", start)
	}
	if end != "" {
		query = query.WhereDate(dateField, "<=", end)
	}
	for _, filter := range []struct {
		key    string
		column string
	}{
		{"cc_email", "cc_email"},
		{"status", "status"},
		{"country", "country"},
	} {
		if value := strings.TrimSpace(filters[filter.key]); value != "" {
			query = query.WhereEq(filter.column, value)
		}
	}
	if user.Role() != "merchant" {
		if merchant := strings.TrimSpace(filters["merchant"]); merchant != "" {
			query = query.WhereEq("merchant", merchant)
		}
	}
	if product := strings.TrimSpace(filters["product"]); product != "" {
		query = query.WhereRaw("LOWER(TRIM(product_name)) = ?", strings.ToLower(product))
	}
	return query, nil
}

func statsDateRange(r *web.Request, filters map[string]string) (string, string, error) {
	rangeName := filters["date_range"]
	if rangeName == "" || rangeName == "all_time" {
		return "", "", nil
	}
	if rangeName == "custom" {
		from, to := filters["date_from"], filters["date_to"]
		if from == "" || to == "" {
			return "", "", nil
		}
		return from, to, nil
	}
	now := date.Now(r)
	today := now.Format("2006-01-02")
	switch rangeName {
	case "today":
		return today, today, nil
	case "yesterday":
		yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
		return yesterday, yesterday, nil
	case "last_30_days":
		return now.AddDate(0, 0, -30).Format("2006-01-02"), today, nil
	case "last_90_days":
		return now.AddDate(0, 0, -90).Format("2006-01-02"), today, nil
	case "this_month":
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return first.Format("2006-01-02"), first.AddDate(0, 1, -1).Format("2006-01-02"), nil
	case "last_month":
		firstThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		lastMonth := firstThisMonth.AddDate(0, -1, 0)
		return lastMonth.Format("2006-01-02"), firstThisMonth.AddDate(0, 0, -1).Format("2006-01-02"), nil
	case "this_year":
		return time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"),
			time.Date(now.Year(), 12, 31, 0, 0, 0, 0, now.Location()).Format("2006-01-02"), nil
	case "this_week", "last_week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		monday := now.AddDate(0, 0, -(weekday - 1))
		if rangeName == "last_week" {
			monday = monday.AddDate(0, 0, -7)
			return monday.Format("2006-01-02"), monday.AddDate(0, 0, 6).Format("2006-01-02"), nil
		}
		return monday.Format("2006-01-02"), monday.AddDate(0, 0, 6).Format("2006-01-02"), nil
	default:
		return "", "", nil
	}
}

func statsFilterOptions(r *web.Request, user *models.User) (map[string]any, error) {
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, err
	}
	ccQuery := db.Table("users").
		WhereRaw("LOWER(TRIM(roles)) = ?", "callcenter1").
		WhereNotNull("username").
		Where("username", "!=", "")
	if user.Role() != "g.o.d" {
		if user.CountryID == nil {
			ccQuery = ccQuery.WhereRaw("1 = 0")
		} else {
			ccQuery = ccQuery.WhereEq("country_id", *user.CountryID)
		}
	}
	ccEmails, err := ccQuery.OrderBy("username").Pluck[string](r, "username")
	if err != nil {
		return nil, err
	}
	merchants := []string{}
	if user.Role() == "merchant" {
		merchants = []string{user.Name}
	} else {
		merchantQuery := db.Table("users").
			WhereRaw("LOWER(TRIM(roles)) = ?", "merchant").
			WhereNotNull("username").
			Where("username", "!=", "")
		if user.Role() != "g.o.d" {
			if user.CountryID == nil {
				merchantQuery = merchantQuery.WhereRaw("1 = 0")
			} else {
				merchantQuery = merchantQuery.WhereEq("country_id", *user.CountryID)
			}
		}
		merchants, err = merchantQuery.OrderBy("username").Pluck[string](r, "username")
	}
	if err != nil {
		return nil, err
	}
	statuses, err := query.WhereNotNull("status").Where("status", "!=", "").Distinct().OrderBy("status").Pluck[string](r, "status")
	if err != nil {
		return nil, err
	}
	countries, err := query.WhereNotNull("country").Where("country", "!=", "").Distinct().OrderBy("country").Pluck[string](r, "country")
	if err != nil {
		return nil, err
	}
	productOptions, err := query.WhereNotNull("product_name").Where("product_name", "!=", "").Distinct().OrderBy("product_name").Pluck[string](r, "product_name")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ccEmails": ccEmails, "merchants": merchants, "statuses": statuses,
		"countries": countries, "productOptions": productOptions,
	}, nil
}

func overdueStats(r *web.Request, user *models.User, status, dateField string, now time.Time) ([]map[string]any, []map[string]any, error) {
	query, err := orderQueryForPreview(r, user)
	if err != nil {
		return nil, nil, err
	}
	query = query.
		WhereNotNull("cc_email").
		Where("cc_email", "!=", "").
		WhereNotNull(dateField).
		Where(dateField, "<", now).
		WhereRaw("LOWER(status) = ?", status)
	if status == "scheduled" {
		query = query.WhereNull("code")
	} else {
		query = query.WhereRaw("DATEDIFF(?, order_date) >= 2", now)
	}
	rows, err := query.
		Select("cc_email", "merchant", "order_no", "client_name", "delivery_date", "order_date").
		OrderByDesc(dateField).
		Limit(30).
		Get[previewOverdueOrder](r)
	if err != nil {
		return nil, nil, err
	}
	orders := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		days := int64(0)
		selectedDate := row.DeliveryDate
		if status == "pending" {
			selectedDate = row.OrderDate
		}
		if selectedDate != nil {
			days = int64(now.Sub(*selectedDate).Hours() / 24)
		}
		orders = append(orders, map[string]any{
			"cc_email": row.CCEmail, "merchant": row.Merchant, "order_no": row.OrderNo,
			"client_name": row.ClientName, dateField: selectedDate, "days_overdue": days, "days_pending": days,
		})
	}
	summaryRows, err := query.
		Select("cc_email").
		SelectRaw("COUNT(*) AS overdue_count, AVG(DATEDIFF(?, "+dateField+")) AS average_days", now).
		GroupBy("cc_email").
		OrderByDesc("overdue_count").
		Limit(10).
		Get[previewOverdueSummary](r)
	if err != nil {
		return nil, nil, err
	}
	summaries := make([]map[string]any, 0, len(summaryRows))
	for _, summary := range summaryRows {
		key := "avg_days_overdue"
		if status == "pending" {
			key = "avg_days_pending"
		}
		summaries = append(summaries, map[string]any{
			"cc_email": summary.CCEmail, "overdue_count": summary.Count, key: summary.AverageDays,
		})
	}
	return orders, summaries, nil
}

func statsRates(statuses map[string]int64, total int64) map[string]any {
	groups := map[string][]string{
		"delivered": {"delivered", "completed"}, "cancelled": {"cancelled", "canceled"},
		"scheduled": {"scheduled"}, "pending": {"pending", "new orders", "pending, followup", "follow up", "followup"},
		"dispatched": {"dispatched"}, "returned": {"return", "returned"},
		"expired": {"expired", "out of stock", "outofstock"}, "duplicate": {"duplicate", "dublicate"},
		"incomplete": {"incomplete contact", "incomplete number", "wrong contact", "wrong number", "wrongcontact"},
		"foreign":    {"foreign contact"}, "messages": {"messages"}, "rescheduled": {"rescheduled"},
	}
	rates := map[string]any{"totalOrders": total}
	recognized := int64(0)
	for group, values := range groups {
		var count int64
		for _, value := range values {
			count += statuses[value]
		}
		recognized += count
		rates[group+"Count"] = count
		rates[group+"Rate"] = rate(count, total)
	}
	others := max(total-recognized, 0)
	rates["othersCount"] = others
	rates["othersRate"] = rate(others, total)
	return rates
}

func rate(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

func decimalValue(value *numeric.Decimal) float64 {
	if value == nil {
		return 0
	}
	return value.Float64()
}

func intPointerValue(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

type previewStatsStatus struct {
	Status  *string         `json:"status"`
	Total   int64           `json:"total"`
	Revenue numeric.Decimal `json:"revenue"`
}

type previewStatsAgent struct {
	Email             string          `json:"cc_email"`
	TotalOrders       int64           `json:"total_orders"`
	TotalRevenue      numeric.Decimal `json:"total_revenue"`
	DeliveredOrders   int64           `json:"delivered_orders"`
	CancelledOrders   int64           `json:"cancelled_orders"`
	PendingOrders     int64           `json:"pending_orders"`
	ScheduledOrders   int64           `json:"scheduled_orders"`
	AverageOrderValue numeric.Decimal `json:"avg_order_value"`
}

type previewStatsMerchant struct {
	Merchant string          `json:"merchant"`
	Total    int64           `json:"total"`
	Revenue  numeric.Decimal `json:"revenue"`
}

type previewStatsCountry struct {
	Country string          `json:"country"`
	Total   int64           `json:"total"`
	Revenue numeric.Decimal `json:"revenue"`
}

type previewStatsProduct struct {
	Name     string          `json:"product_name"`
	Total    int64           `json:"total"`
	Quantity int64           `json:"quantity"`
	Revenue  numeric.Decimal `json:"revenue"`
}

type previewOverdueOrder struct {
	CCEmail      string     `json:"cc_email"`
	Merchant     string     `json:"merchant"`
	OrderNo      string     `json:"order_no"`
	ClientName   *string    `json:"client_name"`
	DeliveryDate *time.Time `json:"delivery_date"`
	OrderDate    *time.Time `json:"order_date"`
}

type previewOverdueSummary struct {
	CCEmail     string  `json:"cc_email"`
	Count       int64   `json:"overdue_count"`
	AverageDays float64 `json:"average_days"`
}
