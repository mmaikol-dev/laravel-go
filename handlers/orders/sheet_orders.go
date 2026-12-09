package orders

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type OrderFilters struct {
	OrderNo      string `json:"order_no"`
	ClientName   string `json:"client_name"`
	ProductName  string `json:"product_name"`
	Address      string `json:"address"`
	City         string `json:"city"`
	Phone        string `json:"phone"`
	AltNo        string `json:"alt_no"`
	Status       string `json:"status"`
	DeliveryDate string `json:"delivery_date"`
	OrderType    string `json:"order_type"`
	Instructions string `json:"instructions"`
	Code         string `json:"code"`
	Merchant     string `json:"merchant"`
	CCEmail      string `json:"cc_email"`
	Country      string `json:"country"`
	FromDate     string `json:"from_date"`
	ToDate       string `json:"to_date"`
}

type SheetMetadata struct {
	Merchant  string  `json:"merchant"`
	SheetID   *string `json:"sheet_id"`
	SheetName string  `json:"sheet_name"`
	Country   *string `json:"country"`
}

type CreateSheetOption struct {
	Country    string   `json:"country"`
	Merchant   string   `json:"merchant"`
	SheetID    string   `json:"sheet_id"`
	SheetNames []string `json:"sheet_names"`
}

type CreateOrder struct {
	OrderDate    string  `json:"order_date"`
	Amount       string  `json:"amount"`
	Quantity     string  `json:"quantity"`
	ClientName   string  `json:"client_name"`
	City         *string `json:"city"`
	Phone        *string `json:"phone"`
	Address      *string `json:"address"`
	ProductName  *string `json:"product_name"`
	Country      *string `json:"country"`
	Merchant     *string `json:"merchant"`
	SheetID      *string `json:"sheet_id"`
	SheetName    *string `json:"sheet_name"`
	DeliveryDate *string `json:"delivery_date"`
	OrderType    *string `json:"order_type"`
	Status       *string `json:"status"`
	Instructions *string `json:"instructions"`
}

func (f *CreateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.Amount, rule.Required, rule.Numeric, rule.Min(0)),
		rule.Field(&f.Quantity, rule.Required, rule.Integer, rule.Min(1)),
		rule.Field(&f.ClientName, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.ProductName, rule.Max(255)),
		rule.Field(&f.Country, rule.Max(255)),
		rule.Field(&f.Merchant, rule.Max(255)),
		rule.Field(&f.SheetID, rule.Max(255)),
		rule.Field(&f.SheetName, rule.Max(255)),
		rule.Field(&f.DeliveryDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.OrderType, rule.In("inbound", "outbound")),
		rule.Field(&f.Status, rule.Max(50)),
	)
}

type UpdateOrder struct {
	OrderNo      validation.Sometimes[string]  `json:"order_no"`
	Amount       validation.Sometimes[string]  `json:"amount"`
	Quantity     validation.Sometimes[string]  `json:"quantity"`
	ClientName   validation.Sometimes[*string] `json:"client_name"`
	ProductName  validation.Sometimes[*string] `json:"product_name"`
	Address      validation.Sometimes[*string] `json:"address"`
	City         validation.Sometimes[*string] `json:"city"`
	Phone        validation.Sometimes[*string] `json:"phone"`
	AltNo        validation.Sometimes[*string] `json:"alt_no"`
	Status       validation.Sometimes[*string] `json:"status"`
	DeliveryDate validation.Sometimes[*string] `json:"delivery_date"`
	OrderType    validation.Sometimes[*string] `json:"order_type"`
	Instructions validation.Sometimes[*string] `json:"instructions"`
	Code         validation.Sometimes[*string] `json:"code"`
	CCEmail      validation.Sometimes[*string] `json:"cc_email"`
	Merchant     validation.Sometimes[string]  `json:"merchant"`
}

func (f *UpdateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderNo, rule.Required, rule.Max(255)),
		rule.Field(&f.Amount, rule.Required, rule.Numeric, rule.Min(0)),
		rule.Field(&f.Quantity, rule.Required, rule.Integer, rule.Min(0)),
		rule.Field(&f.ClientName, rule.Max(255)),
		rule.Field(&f.ProductName, rule.Max(255)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.AltNo, rule.Max(255)),
		rule.Field(&f.Status, rule.Max(50)),
		rule.Field(&f.DeliveryDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.OrderType, rule.In("inbound", "outbound")),
		rule.Field(&f.Instructions),
		rule.Field(&f.Code, rule.Max(255)),
		rule.Field(&f.CCEmail, rule.Max(255)),
		rule.Field(&f.Merchant, rule.Required, rule.Max(255)),
	)
}

func SheetOrders(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	filters, err := r.Query[OrderFilters]()
	if err != nil {
		return web.Fail(err)
	}

	visible, err := visibleOrders(r, user)
	if err != nil {
		return web.Fail(err)
	}
	query, err := applyOrderFilters(visible, filters, user.Role())
	if err != nil {
		return web.Invalid("from_date", "The date range is invalid.")
	}

	metadata, err := visible.
		Select("merchant", "sheet_id", "sheet_name", "country").
		WhereNotNull("merchant").
		WhereNotNull("sheet_id").
		WhereNotNull("sheet_name").
		Distinct().
		OrderBy("merchant").
		OrderBy("sheet_name").
		Get[SheetMetadata](r)
	if err != nil {
		return web.Fail(err)
	}

	merchantUsers, merchantData, sheetOptions := sheetOptions(metadata, user)
	ccUsers, err := visible.
		WhereNotNull("cc_email").
		WhereRaw("TRIM(cc_email) <> ''").
		Distinct().
		OrderBy("cc_email").
		Pluck[string](r, "cc_email")
	if err != nil {
		return web.Fail(err)
	}

	orderResults := inertia.Defer(func(ctx context.Context) (any, error) {
		page, err := query.
			OrderByDesc("created_at").
			OrderByDesc("id").
			Paginate[models.SheetOrder](ctx, r.Page(50))
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"orders":      page.WithQueryString(),
			"totalOrders": page.Total(),
		}, nil
	}).Live(events.OrderBoardChanged{})

	return inertia.Render("sheetorders/index", inertia.Props{
		"orderResults":       orderResults,
		"filters":            filterProps(filters),
		"merchantUsers":      merchantUsers,
		"ccUsers":            ccUsers,
		"merchantData":       merchantData,
		"createSheetOptions": sheetOptions,
		"canDelete":          user.Role() == "g.o.d",
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	form, err := r.Validate[CreateOrder]()
	if err != nil {
		return web.Fail(err)
	}

	amount, err := numeric.Parse(form.Amount)
	if err != nil {
		return web.Invalid("amount", "The amount field must be a number.")
	}
	quantity, err := strconv.ParseInt(form.Quantity, 10, 64)
	if err != nil {
		return web.Invalid("quantity", "The quantity field must be a whole number.")
	}

	now := date.Now(r)
	orderDate, err := parseOptionalDate(form.OrderDate, now.Location())
	if err != nil {
		return web.Invalid("order_date", "The order date must be a valid date.")
	}
	if orderDate == nil {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		orderDate = &today
	}
	deliveryDate, err := parseOptionalDate(pointerValue(form.DeliveryDate), now.Location())
	if err != nil {
		return web.Invalid("delivery_date", "The delivery date must be a valid date.")
	}
	merchant := form.Merchant
	if user.Role() == "merchant" {
		merchant = &user.Name
	}

	if (user.Role() == "merchant" || user.Role() == "g.o.d") &&
		(form.Country == nil || strings.TrimSpace(*form.Country) == "") {
		return web.Invalid("country", "Choose a country.")
	}
	country, err := countryForWrite(r, user, form.Country)
	if err != nil {
		return web.Fail(err)
	}
	if user.Role() != "g.o.d" && country == nil {
		return web.Abort(http.StatusForbidden)
	}
	sheetID := form.SheetID
	sheetName := form.SheetName
	if user.Role() == "merchant" || user.Role() == "g.o.d" {
		identity, err := findSheetOrderIdentity(r, merchant, sheetID, sheetName, country)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return web.Invalid("sheet_name", "Choose a sheet available for this merchant and country.")
			}
			return web.Fail(err)
		}
		merchant = &identity.Merchant
		sheetID = identity.SheetID
		sheetName = &identity.SheetName
		country = identity.Country
	}

	if merchant == nil || strings.TrimSpace(*merchant) == "" {
		return web.Invalid("merchant", "Choose a merchant.")
	}

	orderNo, err := nextOrderNumber(r, pointerValue(sheetName), sheetID)
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("sheet_orders").InsertGetID(r, db.Values{
		"order_no":      orderNo,
		"order_date":    orderDate,
		"amount":        amount,
		"quantity":      quantity,
		"client_name":   form.ClientName,
		"city":          nullableString(form.City),
		"phone":         nullableString(form.Phone),
		"address":       nullableString(form.Address),
		"product_name":  nullableString(form.ProductName),
		"country":       country,
		"merchant":      *merchant,
		"sheet_id":      sheetID,
		"sheet_name":    pointerValue(sheetName),
		"delivery_date": deliveryDate,
		"order_type":    nullableString(form.OrderType),
		"status":        nullableString(form.Status),
		"instructions":  nullableString(form.Instructions),
		"created_at":    now,
		"updated_at":    nil,
		"edited_at":     now,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Order created successfully.")

	return web.Redirect("/sheetorders")
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	order, err := model.FromRoute[models.SheetOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canAccessOrder(r, user, &order)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateOrder]()
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	changes, err := updateValues(form, now.Location())
	if err != nil {
		return web.Invalid("order", "The update contains an invalid value.")
	}
	if len(changes) != 1 {
		return web.Invalid("order", "Update one field at a time.")
	}
	if _, ok := changes["merchant"]; ok && user.Role() != "g.o.d" {
		return web.Abort(http.StatusForbidden)
	}

	field, value := firstChange(changes)
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := db.Table("sheet_orders").WhereEq("id", order.ID).First[models.SheetOrder](ctx)
		if err != nil {
			return err
		}

		oldValue := orderFieldValue(current, field)
		newValue := valueString(value)
		if sameValue(oldValue, newValue) {
			return nil
		}

		values := db.Values{
			field:        value,
			"edited_at":  now,
			"updated_at": nil,
		}
		if _, err := db.Table("sheet_orders").WhereEq("id", order.ID).Update(ctx, values); err != nil {
			return err
		}

		var userID *int64
		userID = &user.ID
		return db.Table("order_histories").Insert(ctx, db.Values{
			"order_id":   order.ID,
			"user_id":    userID,
			"attribute":  field,
			"old_value":  oldValue,
			"new_value":  newValue,
			"created_at": now,
			"updated_at": now,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Order updated successfully.")

	return web.Redirect("/sheetorders")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if user.Role() != "g.o.d" {
		return web.Abort(http.StatusForbidden)
	}

	order, err := model.FromRoute[models.SheetOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("sheet_orders").WhereEq("id", order.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Order deleted successfully.")

	return web.Redirect("/sheetorders")
}

func Histories(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	order, err := model.FromRoute[models.SheetOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canAccessOrder(r, user, &order)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}

	type historyRow struct {
		ID        int64      `json:"id"`
		Attribute string     `json:"attribute"`
		OldValue  *string    `json:"old_value"`
		NewValue  *string    `json:"new_value"`
		CreatedAt *time.Time `json:"created_at"`
		UserName  *string    `json:"user_name"`
	}

	rows, err := db.Table("order_histories").
		LeftJoin("users", "users.id", "=", "order_histories.user_id").
		WhereEq("order_histories.order_id", order.ID).
		Select(
			"order_histories.id",
			"order_histories.attribute",
			"order_histories.old_value",
			"order_histories.new_value",
			"order_histories.created_at",
			"users.name as user_name",
		).
		OrderByDesc("order_histories.created_at").
		Get[historyRow](r)
	if err != nil {
		return web.Fail(err)
	}

	histories := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		var historyUser any
		if row.UserName != nil {
			historyUser = map[string]string{"name": *row.UserName}
		}
		histories = append(histories, map[string]any{
			"id":         row.ID,
			"attribute":  row.Attribute,
			"old_value":  row.OldValue,
			"new_value":  row.NewValue,
			"created_at": row.CreatedAt,
			"user":       historyUser,
		})
	}

	return web.JSON(map[string]any{"histories": histories})
}

func visibleOrders(r *web.Request, user *models.User) (*db.Query, error) {
	query := db.Table("sheet_orders")
	switch user.Role() {
	case "g.o.d":
		return query, nil
	case "merchant":
		return query.WhereEq("merchant", user.Name), nil
	default:
		country, err := userCountry(r, user)
		if err != nil {
			return nil, err
		}
		if country == "" {
			return query.WhereRaw("1 = 0"), nil
		}
		return query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country)), nil
	}
}

func VisibleOrderQuery(r *web.Request, user *models.User) (*db.Query, error) {
	return visibleOrders(r, user)
}

func applyOrderFilters(query *db.Query, filters OrderFilters, role string) (*db.Query, error) {
	for _, filter := range []struct {
		column string
		value  string
	}{
		{"order_no", filters.OrderNo},
		{"client_name", filters.ClientName},
		{"product_name", filters.ProductName},
		{"address", filters.Address},
		{"city", filters.City},
		{"phone", filters.Phone},
		{"alt_no", filters.AltNo},
		{"delivery_date", filters.DeliveryDate},
		{"order_type", filters.OrderType},
		{"instructions", filters.Instructions},
		{"code", filters.Code},
	} {
		if value := strings.TrimSpace(filter.value); value != "" {
			query = query.WhereLike(filter.column, "%"+value+"%", false)
		}
	}

	statuses := splitValues(filters.Status)
	if len(statuses) > 0 {
		includeNew := false
		otherStatuses := make([]string, 0, len(statuses))
		for _, status := range statuses {
			if strings.EqualFold(status, "New Orders") {
				includeNew = true
				continue
			}
			otherStatuses = append(otherStatuses, status)
		}
		switch {
		case includeNew && len(otherStatuses) > 0:
			query = query.WhereRaw("(status = ? OR status IN (?) OR status IS NULL OR TRIM(status) = '')", "New Orders", db.In(otherStatuses))
		case includeNew:
			query = query.WhereRaw("(status = ? OR status IS NULL OR TRIM(status) = '')", "New Orders")
		default:
			query = query.WhereIn("status", otherStatuses)
		}
	}

	if role != "merchant" {
		if merchants := splitValues(filters.Merchant); len(merchants) > 0 {
			query = query.WhereIn("merchant", merchants)
		}
	}
	if emails := splitValues(filters.CCEmail); len(emails) > 0 {
		query = query.WhereIn("cc_email", emails)
	}
	if country := strings.TrimSpace(filters.Country); country != "" {
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country))
	}

	if filters.FromDate != "" || filters.ToDate != "" {
		from, err := parseDateFilter(filters.FromDate)
		if err != nil {
			return nil, fmt.Errorf("invalid from_date: %w", err)
		}
		to, err := parseDateFilter(filters.ToDate)
		if err != nil {
			return nil, fmt.Errorf("invalid to_date: %w", err)
		}
		if from != "" {
			query = query.Where("delivery_date", ">=", from+" 00:00:00")
		}
		if to != "" {
			query = query.Where("delivery_date", "<=", to+" 23:59:59")
		}
	}

	return query, nil
}

func ApplyOrderFilters(query *db.Query, filters OrderFilters, role string) (*db.Query, error) {
	return applyOrderFilters(query, filters, role)
}

func sheetOptions(metadata []SheetMetadata, user *models.User) ([]string, map[string]any, []CreateSheetOption) {
	merchants := map[string]struct{}{}
	type optionKey struct {
		country  string
		merchant string
		sheetID  string
	}
	options := map[optionKey]map[string]struct{}{}
	merchantInfo := map[string]map[string]any{}

	for _, row := range metadata {
		if row.Merchant == "" || row.SheetID == nil || row.SheetName == "" {
			continue
		}
		merchants[row.Merchant] = struct{}{}
		country := pointerValue(row.Country)
		key := optionKey{country: country, merchant: row.Merchant, sheetID: *row.SheetID}
		if options[key] == nil {
			options[key] = map[string]struct{}{}
		}
		options[key][row.SheetName] = struct{}{}

		if merchantInfo[row.Merchant] == nil {
			merchantInfo[row.Merchant] = map[string]any{
				"sheet_id":    *row.SheetID,
				"sheet_names": []string{},
			}
		}
		names, _ := merchantInfo[row.Merchant]["sheet_names"].([]string)
		merchantInfo[row.Merchant]["sheet_names"] = append(names, row.SheetName)
	}

	merchantUsers := sortedKeys(merchants)
	if user.Role() == "merchant" {
		merchantUsers = []string{user.Name}
	}

	sheetOptions := make([]CreateSheetOption, 0, len(options))
	for key, names := range options {
		sheetOptions = append(sheetOptions, CreateSheetOption{
			Country:    key.country,
			Merchant:   key.merchant,
			SheetID:    key.sheetID,
			SheetNames: sortedKeys(names),
		})
	}

	merchantData := make(map[string]any, len(merchantInfo))
	for merchant, data := range merchantInfo {
		if names, ok := data["sheet_names"].([]string); ok {
			data["sheet_names"] = uniqueSorted(names)
		}
		merchantData[merchant] = data
	}

	return merchantUsers, merchantData, sheetOptions
}

func filterProps(filters OrderFilters) map[string]any {
	props := map[string]any{}
	for key, value := range map[string]string{
		"order_no": filters.OrderNo, "client_name": filters.ClientName,
		"product_name": filters.ProductName, "address": filters.Address,
		"city": filters.City, "phone": filters.Phone, "alt_no": filters.AltNo,
		"delivery_date": filters.DeliveryDate, "order_type": filters.OrderType,
		"instructions": filters.Instructions, "code": filters.Code,
		"country": filters.Country, "from_date": filters.FromDate, "to_date": filters.ToDate,
	} {
		if value != "" {
			props[key] = value
		}
	}
	for key, value := range map[string]string{"status": filters.Status, "merchant": filters.Merchant, "cc_email": filters.CCEmail} {
		if values := splitValues(value); len(values) > 0 {
			props[key] = values
		}
	}
	return props
}

func userCountry(ctx context.Context, user *models.User) (string, error) {
	if user.StoreAddress != nil && strings.TrimSpace(*user.StoreAddress) != "" {
		return strings.TrimSpace(*user.StoreAddress), nil
	}
	if user.CountryID == nil {
		return "", nil
	}

	country, err := db.Table("countries").WhereEq("id", *user.CountryID).First[models.Country](ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return "", nil
		}
		return "", err
	}

	return strings.TrimSpace(country.Name), nil
}

func countryForWrite(ctx context.Context, user *models.User, requested *string) (*string, error) {
	if user.Role() == "g.o.d" || user.Role() == "merchant" {
		if requested == nil || strings.TrimSpace(*requested) == "" {
			return nil, nil
		}
		country := strings.TrimSpace(*requested)
		return &country, nil
	}

	country, err := userCountry(ctx, user)
	if err != nil {
		return nil, err
	}
	if country == "" {
		return nil, nil
	}

	return &country, nil
}

func findSheetOrderIdentity(ctx context.Context, merchant, sheetID, sheetName, country *string) (SheetMetadata, error) {
	query := db.Table("sheet_orders").
		WhereEq("merchant", pointerValue(merchant)).
		WhereEq("sheet_name", pointerValue(sheetName))
	if sheetID != nil {
		query = query.WhereEq("sheet_id", *sheetID)
	}
	if country != nil {
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(strings.TrimSpace(*country)))
	}

	return query.First[SheetMetadata](ctx)
}

func nextOrderNumber(ctx context.Context, sheetName string, sheetID *string) (string, error) {
	query := db.Table("sheet_orders").
		SelectRaw(`MAX(CAST(SUBSTRING(order_no, LENGTH(REGEXP_SUBSTR(order_no, "^[A-Z]+")) + 1) AS UNSIGNED)) AS max_number, REGEXP_SUBSTR(order_no, "^[A-Z]+") AS prefix`).
		WhereRaw(`order_no REGEXP "^[A-Z]+[0-9]+$"`).
		WhereEq("sheet_name", sheetName)
	if sheetID != nil {
		query = query.WhereEq("sheet_id", *sheetID)
	}

	type orderNumber struct {
		MaxNumber *int64  `json:"max_number"`
		Prefix    *string `json:"prefix"`
	}
	last, err := query.GroupBy("prefix").OrderByDesc("max_number").First[orderNumber](ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return "ORD1", nil
		}
		return "", err
	}

	prefix := "ORD"
	next := int64(1)
	if last.Prefix != nil && *last.Prefix != "" {
		prefix = *last.Prefix
	}
	if last.MaxNumber != nil {
		next = *last.MaxNumber + 1
	}

	return prefix + strconv.FormatInt(next, 10), nil
}

func canAccessOrder(ctx context.Context, user *models.User, order *models.SheetOrder) (bool, error) {
	switch user.Role() {
	case "g.o.d":
		return true, nil
	case "merchant":
		return strings.EqualFold(order.Merchant, user.Name), nil
	default:
		country, err := userCountry(ctx, user)
		if err != nil {
			return false, err
		}
		return country != "" && order.Country != nil && strings.EqualFold(country, strings.TrimSpace(*order.Country)), nil
	}
}

func updateValues(form UpdateOrder, location *time.Location) (db.Values, error) {
	values := db.Values{}
	addString := func(name string, field validation.Sometimes[*string]) {
		if field.Present {
			values[name] = nullableString(field.Value)
		}
	}

	if form.OrderNo.Present {
		values["order_no"] = form.OrderNo.Value
	}
	if form.Amount.Present {
		amount, err := numeric.Parse(form.Amount.Value)
		if err != nil {
			return nil, fmt.Errorf("invalid amount: %w", err)
		}
		values["amount"] = amount
	}
	if form.Quantity.Present {
		quantity, err := strconv.ParseInt(form.Quantity.Value, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid quantity: %w", err)
		}
		values["quantity"] = quantity
	}
	addString("client_name", form.ClientName)
	addString("product_name", form.ProductName)
	addString("address", form.Address)
	addString("city", form.City)
	addString("phone", form.Phone)
	addString("alt_no", form.AltNo)
	addString("status", form.Status)
	addString("order_type", form.OrderType)
	addString("instructions", form.Instructions)
	addString("code", form.Code)
	addString("cc_email", form.CCEmail)
	if form.DeliveryDate.Present {
		if form.DeliveryDate.Value == nil {
			values["delivery_date"] = nil
		} else {
			parsed, err := parseOptionalDate(*form.DeliveryDate.Value, location)
			if err != nil {
				return nil, fmt.Errorf("invalid delivery date: %w", err)
			}
			values["delivery_date"] = parsed
		}
	}
	if form.Merchant.Present {
		values["merchant"] = form.Merchant.Value
	}
	return values, nil
}

func firstChange(changes db.Values) (string, any) {
	for key, value := range changes {
		return key, value
	}
	return "", nil
}

func orderFieldValue(order models.SheetOrder, field string) *string {
	switch field {
	case "order_no":
		return &order.OrderNo
	case "amount":
		if order.Amount != nil {
			value := order.Amount.String()
			return &value
		}
	case "quantity":
		if order.Quantity != nil {
			value := strconv.FormatInt(*order.Quantity, 10)
			return &value
		}
	case "client_name":
		return order.ClientName
	case "product_name":
		return order.ProductName
	case "address":
		return order.Address
	case "city":
		return order.City
	case "phone":
		return order.Phone
	case "alt_no":
		return order.AltNo
	case "status":
		return order.Status
	case "delivery_date":
		if order.DeliveryDate != nil {
			value := order.DeliveryDate.Format("2006-01-02")
			return &value
		}
	case "order_type":
		return order.OrderType
	case "instructions":
		return order.Instructions
	case "code":
		return order.Code
	case "cc_email":
		return order.CCEmail
	case "merchant":
		return &order.Merchant
	}
	return nil
}

func valueString(value any) *string {
	if value == nil {
		return nil
	}
	var result string
	switch typed := value.(type) {
	case string:
		result = typed
	case *string:
		if typed == nil {
			return nil
		}
		result = *typed
	case time.Time:
		result = typed.Format("2006-01-02")
	case numeric.Decimal:
		result = typed.String()
	default:
		result = fmt.Sprint(typed)
	}
	return &result
}

func sameValue(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func parseOptionalDate(value string, location *time.Location) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, location)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseDateFilter(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", err
	}
	return parsed.Format("2006-01-02"), nil
}

func pointerValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func splitValues(value string) []string {
	values := strings.Split(value, ",")
	unique := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, item := range values {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, exists := unique[item]; exists {
			continue
		}
		unique[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func sortedKeys(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func uniqueSorted(values []string) []string {
	unique := make(map[string]struct{}, len(values))
	for _, value := range values {
		unique[value] = struct{}{}
	}
	return sortedKeys(unique)
}
