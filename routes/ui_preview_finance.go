package routes

import (
	"strings"
	"time"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"
)

func budgetsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := visibleBudgetsQuery(r, user)
	if err != nil {
		return nil, err
	}
	if from := r.URL.Query().Get("date_from"); from != "" {
		query = query.WhereDate("budget_date", ">=", from)
	}
	if to := r.URL.Query().Get("date_to"); to != "" {
		query = query.WhereDate("budget_date", "<=", to)
	}
	budgets, err := query.
		OrderByDesc("budget_date").
		Get[previewBudget](r)
	if err != nil {
		return nil, err
	}

	props["budgets"] = budgets
	return props, nil
}

func budgetShowPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	id, err := r.PathInt("budget")
	if err != nil {
		return nil, err
	}
	query, err := visibleBudgetsQuery(r, user)
	if err != nil {
		return nil, err
	}
	budget, err := query.WhereEq("daily_budgets.id", id).First[previewBudget](r)
	if err != nil {
		return nil, err
	}
	transactions, err := db.Table("budget_transactions").
		WhereEq("daily_budget_id", id).
		LeftJoin("users", "users.id", "=", "budget_transactions.created_by").
		Select(
			"budget_transactions.id", "budget_transactions.type", "budget_transactions.amount",
			"budget_transactions.balance_before", "budget_transactions.balance_after",
			"budget_transactions.description", "budget_transactions.created_at", "users.name as creator_name",
		).
		OrderByDesc("budget_transactions.created_at").
		Get[previewBudgetTransaction](r)
	if err != nil {
		return nil, err
	}
	topUps, err := db.Table("budget_top_ups").
		WhereEq("daily_budget_id", id).
		LeftJoin("users", "users.id", "=", "budget_top_ups.added_by").
		Select(
			"budget_top_ups.id", "budget_top_ups.amount", "budget_top_ups.reason",
			"budget_top_ups.created_at", "users.name as added_by_name",
		).
		OrderByDesc("budget_top_ups.created_at").
		Get[previewBudgetTopUp](r)
	if err != nil {
		return nil, err
	}
	requisitions, err := db.Table("requisitions").
		WhereEq("daily_budget_id", id).
		Select("id", "requisition_number", "title", "status", "total_amount", "requisition_date").
		OrderByDesc("created_at").
		Get[previewBudgetRequisition](r)
	if err != nil {
		return nil, err
	}

	props["budget"] = map[string]any{
		"id": budget.ID, "budget_date": budget.BudgetDate, "country": budget.Country,
		"initial_amount": budget.InitialAmount, "spent_amount": budget.SpentAmount,
		"current_amount": budget.CurrentAmount, "transactions": transactions,
		"top_ups": topUps, "requisitions": requisitions,
	}
	return props, nil
}

func requisitionsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := visibleRequisitionsQuery(r, user)
	if err != nil {
		return nil, err
	}
	for _, filter := range []struct {
		key    string
		column string
	}{
		{"status", "status"},
		{"category_id", "category_id"},
		{"priority", "priority"},
	} {
		if value := strings.TrimSpace(r.URL.Query().Get(filter.key)); value != "" {
			query = query.WhereEq(filter.column, value)
		}
	}
	if from := r.URL.Query().Get("date_from"); from != "" {
		query = query.WhereDate("requisition_date", ">=", from)
	}
	if to := r.URL.Query().Get("date_to"); to != "" {
		query = query.WhereDate("requisition_date", "<=", to)
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(title LIKE ? OR requisition_number LIKE ? OR description LIKE ?)", like, like, like)
	}
	requisitions, err := query.
		Select(
			"id", "requisition_number", "category_id", "user_id", "title", "description",
			"total_amount", "status", "requisition_date", "daily_budget_id", "priority", "created_at",
		).
		OrderByDesc("created_at").
		Paginate[previewRequisition](r, r.Page(15))
	if err != nil {
		return nil, err
	}
	categories, err := db.Table("requisition_categories").
		Select("id", "name", "description", "is_active").
		OrderBy("name").
		Get[previewRequisitionCategory](r)
	if err != nil {
		return nil, err
	}
	users, err := previewUsers(r, user, "")
	if err != nil {
		return nil, err
	}

	props["requisitions"] = requisitions.WithQueryString()
	props["categories"] = categories
	props["users"] = users
	props["filters"] = queryValues(r, "status", "category_id", "date_from", "date_to", "priority", "search")
	return props, nil
}

func requisitionShowPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	id, err := r.PathInt("requisition")
	if err != nil {
		return nil, err
	}
	query, err := visibleRequisitionsQuery(r, user)
	if err != nil {
		return nil, err
	}
	requisition, err := query.WhereEq("requisitions.id", id).First[previewRequisition](r)
	if err != nil {
		return nil, err
	}
	items, err := db.Table("requisition_items").
		WhereEq("requisition_id", id).
		Select("id", "item_name", "description", "quantity", "unit_price", "total_price").
		OrderBy("id").
		Get[previewRequisitionItem](r)
	if err != nil {
		return nil, err
	}
	category, err := db.Table("requisition_categories").
		WhereEq("id", requisition.CategoryID).
		Select("id", "name", "description", "is_active").
		First[previewRequisitionCategory](r)
	if err != nil {
		return nil, err
	}
	requester, err := db.Table("users").
		WhereEq("id", requisition.UserID).
		Select("id", "name", "email").
		First[previewUser](r)
	if err != nil {
		return nil, err
	}

	props["requisition"] = map[string]any{
		"id": requisition.ID, "requisition_number": requisition.RequisitionNumber,
		"title": requisition.Title, "description": requisition.Description, "status": requisition.Status,
		"total_amount": requisition.TotalAmount, "requisition_date": requisition.RequisitionDate,
		"priority": requisition.Priority, "country": requisition.Country, "items": items,
		"category": category, "user": requester,
	}
	props["duplicateItemsByName"] = map[string]any{}
	return props, nil
}

func visibleBudgetsQuery(r *web.Request, user *models.User) (*db.Query, error) {
	query := db.Table("daily_budgets")
	if user.Role() == "g.o.d" {
		return query, nil
	}
	country, err := previewCountryName(r, user)
	if err != nil {
		return nil, err
	}
	if country == "" {
		return query.WhereRaw("1 = 0"), nil
	}
	return query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country)), nil
}

func visibleRequisitionsQuery(r *web.Request, user *models.User) (*db.Query, error) {
	query := db.Table("requisitions")
	if user.Role() == "g.o.d" {
		return query, nil
	}
	country, err := previewCountryName(r, user)
	if err != nil {
		return nil, err
	}
	if country == "" {
		return query.WhereRaw("1 = 0"), nil
	}
	return query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country)), nil
}

type previewBudget struct {
	ID            int64           `json:"id"`
	BudgetDate    time.Time       `json:"budget_date"`
	Country       string          `json:"country"`
	InitialAmount numeric.Decimal `json:"initial_amount"`
	SpentAmount   numeric.Decimal `json:"spent_amount"`
	CurrentAmount numeric.Decimal `json:"current_amount"`
}

type previewBudgetTransaction struct {
	ID            int64           `json:"id"`
	Type          string          `json:"type"`
	Amount        numeric.Decimal `json:"amount"`
	BalanceBefore numeric.Decimal `json:"balance_before"`
	BalanceAfter  numeric.Decimal `json:"balance_after"`
	Description   *string         `json:"description"`
	CreatedAt     *time.Time      `json:"created_at"`
	CreatorName   *string         `json:"creator_name"`
}

type previewBudgetTopUp struct {
	ID          int64           `json:"id"`
	Amount      numeric.Decimal `json:"amount"`
	Reason      *string         `json:"reason"`
	CreatedAt   *time.Time      `json:"created_at"`
	AddedByName *string         `json:"added_by_name"`
}

type previewBudgetRequisition struct {
	ID                int64           `json:"id"`
	RequisitionNumber string          `json:"requisition_number"`
	Title             string          `json:"title"`
	Status            string          `json:"status"`
	TotalAmount       numeric.Decimal `json:"total_amount"`
	RequisitionDate   *time.Time      `json:"requisition_date"`
}

type previewRequisition struct {
	ID                int64           `json:"id"`
	RequisitionNumber string          `json:"requisition_number"`
	CategoryID        int64           `json:"category_id"`
	UserID            int64           `json:"user_id"`
	Title             string          `json:"title"`
	Description       *string         `json:"description"`
	TotalAmount       numeric.Decimal `json:"total_amount"`
	Status            string          `json:"status"`
	RequisitionDate   *time.Time      `json:"requisition_date"`
	DailyBudgetID     *int64          `json:"daily_budget_id"`
	Priority          *string         `json:"priority"`
	Country           *string         `json:"country"`
	CreatedAt         *time.Time      `json:"created_at"`
}

type previewRequisitionItem struct {
	ID          int64           `json:"id"`
	ItemName    string          `json:"item_name"`
	Description *string         `json:"description"`
	Quantity    int64           `json:"quantity"`
	UnitPrice   numeric.Decimal `json:"unit_price"`
	TotalPrice  numeric.Decimal `json:"total_price"`
}
