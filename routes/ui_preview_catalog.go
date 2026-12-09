package routes

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"
)

func usersPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query := db.Table("users").
		LeftJoin("countries", "countries.id", "=", "users.country_id").
		Select(
			"users.id", "users.username", "users.name", "users.email", "users.email_verified_at",
			"users.store_name", "users.store_address", "users.store_phone", "users.store_email",
			"users.roles", "users.country_id", "users.photo", "users.created_at", "users.updated_at",
			"countries.id as related_country_id", "countries.name as related_country_name",
		)
	if user.Role() != "g.o.d" {
		if user.CountryID == nil {
			query = query.WhereRaw("1 = 0")
		} else {
			query = query.WhereEq("users.country_id", *user.CountryID)
		}
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(users.name LIKE ? OR users.username LIKE ? OR users.email LIKE ? OR users.roles LIKE ?)", like, like, like, like)
	}
	roleFilter := strings.TrimSpace(r.URL.Query().Get("role"))
	if roleFilter != "" {
		query = query.WhereEq("users.roles", roleFilter)
	}
	countryFilter := strings.TrimSpace(r.URL.Query().Get("country_id"))
	if countryFilter != "" {
		countryID, err := strconv.ParseInt(countryFilter, 10, 64)
		if err != nil {
			return nil, err
		}
		query = query.WhereEq("users.country_id", countryID)
	}

	users, err := query.
		OrderByDesc("users.created_at").
		Paginate[previewUserListRow](r, r.Page(20))
	if err != nil {
		return nil, err
	}
	countriesQuery := db.Table("countries").Select("id", "name").OrderBy("name")
	if user.Role() != "g.o.d" {
		if user.CountryID == nil {
			countriesQuery = countriesQuery.WhereRaw("1 = 0")
		} else {
			countriesQuery = countriesQuery.WhereEq("id", *user.CountryID)
		}
	}
	countries, err := countriesQuery.Get[previewCountry](r)
	if err != nil {
		return nil, err
	}
	userProps := users.Map(func(row previewUserListRow) map[string]any {
		var country any
		if row.RelatedCountryID != nil && row.RelatedCountryName != nil {
			country = map[string]any{"id": *row.RelatedCountryID, "name": *row.RelatedCountryName}
		}
		return map[string]any{
			"id": row.ID, "username": row.Username, "name": row.Name, "email": row.Email,
			"email_verified_at": row.EmailVerifiedAt, "store_name": row.StoreName, "store_address": row.StoreAddress,
			"store_phone": row.StorePhone, "store_email": row.StoreEmail, "roles": row.Roles,
			"country_id": row.CountryID, "country": country, "photo": row.Photo,
			"created_at": row.CreatedAt, "updated_at": row.UpdatedAt,
		}
	})
	props["users"] = userProps.WithQueryString()
	props["search"] = search
	props["roleFilter"] = roleFilter
	props["countryFilter"] = countryFilter
	props["countries"] = countries
	return props, nil
}

func categoriesPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	categories, err := db.Table("categories").
		Select("id", "user_id", "name", "slug", "created_at", "updated_at").
		OrderBy("name").
		Get[previewCategory](r)
	if err != nil {
		return nil, err
	}
	props["categories"] = categories
	return props, nil
}

func requisitionCategoriesPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	categories, err := db.Table("requisition_categories").
		LeftJoin("requisitions", "requisitions.category_id", "=", "requisition_categories.id").
		Select(
			"requisition_categories.id", "requisition_categories.name", "requisition_categories.description",
			"requisition_categories.is_active", "requisition_categories.created_at", "requisition_categories.updated_at",
		).
		SelectRaw("COUNT(requisitions.id) AS requisitions_count").
		GroupBy(
			"requisition_categories.id", "requisition_categories.name", "requisition_categories.description",
			"requisition_categories.is_active", "requisition_categories.created_at", "requisition_categories.updated_at",
		).
		OrderBy("requisition_categories.name").
		Get[previewRequisitionCategory](r)
	if err != nil {
		return nil, err
	}
	props["categories"] = categories
	return props, nil
}

func unitsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	units, err := db.Table("units").
		Select("id", "name", "slug", "short_code", "created_at", "updated_at").
		OrderBy("name").
		Get[previewUnit](r)
	if err != nil {
		return nil, err
	}
	props["units"] = units
	return props, nil
}

func sheetsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	query, err := visibleSheetsQuery(r, user)
	if err != nil {
		return nil, err
	}
	country := strings.TrimSpace(r.URL.Query().Get("country"))
	if user.Role() == "g.o.d" && country != "" && country != "all" {
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country))
	}
	sheets, err := query.
		Select(
			"id", "sheet_id", "sheet_name", "store_name", "shopify_name", "country",
			"cc_agents", "sku", "auto_pickup_enabled", "auto_pickup_tabs",
		).
		WhereNotNull("sheet_name").
		Where("sheet_name", "!=", "").
		OrderBy("sheet_name").
		Get[previewSheet](r)
	if err != nil {
		return nil, err
	}
	ccUsers, err := previewUsers(r, user, "callcenter1")
	if err != nil {
		return nil, err
	}
	ccEmails := make([]string, 0, len(ccUsers))
	for _, cc := range ccUsers {
		if cc.Email != nil && strings.TrimSpace(*cc.Email) != "" {
			ccEmails = append(ccEmails, *cc.Email)
		}
	}

	props["sheets"] = sheets
	props["ccUsers"] = ccEmails
	props["filters"] = queryValues(r, "country")
	return props, nil
}

func importPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	sheetQuery, err := visibleSheetsQuery(r, user)
	if err != nil {
		return nil, err
	}
	sheets, err := sheetQuery.
		Select("id", "sheet_id", "sheet_name", "store_name", "shopify_name", "country", "cc_agents", "sku", "auto_pickup_enabled", "auto_pickup_tabs").
		WhereNotNull("sheet_name").
		Where("sheet_name", "!=", "").
		OrderBy("sheet_name").
		Get[previewSheet](r)
	if err != nil {
		return nil, err
	}
	countriesQuery := db.Table("countries").Select("id", "name").OrderBy("name")
	if user.Role() != "g.o.d" {
		if user.CountryID == nil {
			countriesQuery = countriesQuery.WhereRaw("1 = 0")
		} else {
			countriesQuery = countriesQuery.WhereEq("id", *user.CountryID)
		}
	}
	countries, err := countriesQuery.Get[previewCountry](r)
	if err != nil {
		return nil, err
	}
	props["sheets"] = sheets
	props["countries"] = countries
	return props, nil
}

func productsPreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	countryFilter := strings.TrimSpace(r.URL.Query().Get("country"))
	perPage := 10
	if value := r.URL.Query().Get("per_page"); value != "" {
		size, err := strconv.Atoi(value)
		if err != nil {
			return nil, err
		}
		switch size {
		case 10, 20, 50, 100:
			perPage = size
		}
	}

	query, err := visibleProductsQuery(r, user)
	if err != nil {
		return nil, err
	}
	if countryFilter != "" && countryFilter != "all" && user.Role() != "agent" && user.Role() != "warehouse" {
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(countryFilter))
	}
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.WhereRaw("(LOWER(name) LIKE ? OR LOWER(merchant) LIKE ? OR LOWER(store_name) LIKE ? OR LOWER(code) LIKE ?)", like, like, like, like)
	}

	products, err := query.
		Select(
			"id", "user_id", "name", "store_name", "merchant", "country", "slug", "code", "quantity",
			"buying_price", "selling_price", "quantity_alert", "tax", "tax_type", "notes",
			"product_image", "category_id", "unit_id", "created_at",
		).
		OrderByDesc("created_at").
		Paginate[previewProductRow](r, r.Page(perPage))
	if err != nil {
		return nil, err
	}

	productRows := products.Items()
	userIDs := make([]int64, 0, len(productRows))
	codes := make([]string, 0, len(productRows))
	for _, product := range productRows {
		if product.UserID != nil {
			userIDs = append(userIDs, *product.UserID)
		}
		if product.Code != "" {
			codes = append(codes, product.Code)
		}
	}
	usersByID := map[int64]previewProductUser{}
	if len(userIDs) > 0 {
		productUsers, err := db.Table("users").
			WhereIn("id", userIDs).
			Select("id", "name", "store_address").
			Get[previewProductUser](r)
		if err != nil {
			return nil, err
		}
		for _, productUser := range productUsers {
			usersByID[productUser.ID] = productUser
		}
	}
	inventoryByCode := map[string]previewInventoryTotals{}
	if len(codes) > 0 {
		totals, err := db.Table("inventory_logs").
			WhereIn("product_code", codes).
			Select("product_code").
			SelectRaw("SUM(CASE WHEN quantity_added > 0 THEN quantity_added ELSE 0 END) AS total_stock_added, SUM(CASE WHEN quantity_added < 0 THEN ABS(quantity_added) ELSE 0 END) AS total_stock_deducted").
			GroupBy("product_code").
			Get[previewInventoryTotals](r)
		if err != nil {
			return nil, err
		}
		for _, total := range totals {
			inventoryByCode[total.ProductCode] = total
		}
	}
	inboundByProduct := map[int64]int64{}
	productIDs := make([]int64, 0, len(productRows))
	for _, product := range productRows {
		productIDs = append(productIDs, product.ID)
	}
	if len(productIDs) > 0 {
		inbound, err := db.Table("shipment_items").
			Join("shipments", "shipments.id", "=", "shipment_items.shipment_id").
			WhereIn("shipments.status", []string{"EXPECTED", "ARRIVED", "RECEIVING"}).
			WhereIn("shipment_items.product_id", productIDs).
			Select("shipment_items.product_id").
			SelectRaw("SUM(shipment_items.expected_quantity) AS inbound_quantity").
			GroupBy("shipment_items.product_id").
			Get[previewInboundTotal](r)
		if err != nil {
			return nil, err
		}
		for _, total := range inbound {
			inboundByProduct[total.ProductID] = total.Quantity
		}
	}

	productProps := products.Map(func(product previewProductRow) map[string]any {
		var relatedUser any
		if product.UserID != nil {
			if related, ok := usersByID[*product.UserID]; ok {
				relatedUser = map[string]any{"id": related.ID, "name": related.Name, "store_address": related.StoreAddress}
			}
		}
		inventory := inventoryByCode[product.Code]
		return map[string]any{
			"id": product.ID, "name": product.Name, "store_name": product.StoreName, "merchant": product.Merchant,
			"country": product.Country, "slug": product.Slug, "code": product.Code, "quantity": product.Quantity,
			"buying_price": product.BuyingPrice, "selling_price": product.SellingPrice,
			"total_stock_added": inventory.TotalAdded, "total_stock_deducted": inventory.TotalDeducted,
			"inbound_quantity": inboundByProduct[product.ID], "quantity_alert": product.QuantityAlert,
			"tax": product.Tax, "tax_type": product.TaxType, "notes": product.Notes,
			"product_image": product.ProductImage, "category_id": product.CategoryID, "unit_id": product.UnitID,
			"user": relatedUser,
		}
	})

	categories, err := db.Table("categories").Select("id", "name").OrderBy("name").Get[previewCategory](r)
	if err != nil {
		return nil, err
	}
	units, err := db.Table("units").Select("id", "name", "short_code").OrderBy("name").Get[previewUnit](r)
	if err != nil {
		return nil, err
	}
	sheetQuery, err := visibleSheetsQuery(r, user)
	if err != nil {
		return nil, err
	}
	sheetQuery = sheetQuery.
		WhereNotNull("sheet_name").
		Where("sheet_name", "!=", "").
		Distinct().
		OrderBy("sheet_name")
	merchantNames, err := sheetQuery.Pluck[string](r, "sheet_name")
	if err != nil {
		return nil, err
	}
	merchantUsers := make([]map[string]any, 0, len(merchantNames))
	seenMerchants := map[string]struct{}{}
	for _, name := range merchantNames {
		if _, ok := seenMerchants[name]; ok {
			continue
		}
		seenMerchants[name] = struct{}{}
		merchantUsers = append(merchantUsers, map[string]any{"id": len(merchantUsers) + 1, "name": name})
	}

	props["products"] = productProps.WithQueryString()
	props["categories"] = categories
	props["units"] = units
	props["merchantUsers"] = merchantUsers
	props["filters"] = queryValues(r, "country", "search", "per_page")
	props["selectedCountry"] = countryFilter
	return props, nil
}

func visibleProductsQuery(r *web.Request, user *models.User) (*db.Query, error) {
	query := db.Table("products")
	if user.Role() == "merchant" {
		return query.WhereEq("merchant", user.Name), nil
	}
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

func visibleSheetsQuery(r *web.Request, user *models.User) (*db.Query, error) {
	query := db.Table("sheets")
	if user.Role() != "g.o.d" {
		country, err := previewCountryName(r, user)
		if err != nil {
			return nil, err
		}
		if country == "" {
			return query.WhereRaw("1 = 0"), nil
		}
		query = query.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country))
	}
	return query, nil
}

func previewCountryName(r *web.Request, user *models.User) (string, error) {
	if user.StoreAddress != nil && strings.TrimSpace(*user.StoreAddress) != "" {
		return strings.TrimSpace(*user.StoreAddress), nil
	}
	if user.CountryID == nil {
		return "", nil
	}
	country, err := db.Table("countries").WhereEq("id", *user.CountryID).First[models.Country](r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(country.Name), nil
}

type previewUserListRow struct {
	ID                 int64      `json:"id"`
	Username           *string    `json:"username"`
	Name               string     `json:"name"`
	Email              string     `json:"email"`
	EmailVerifiedAt    *time.Time `json:"email_verified_at"`
	StoreName          *string    `json:"store_name"`
	StoreAddress       *string    `json:"store_address"`
	StorePhone         *string    `json:"store_phone"`
	StoreEmail         *string    `json:"store_email"`
	Roles              *string    `json:"roles"`
	CountryID          *int64     `json:"country_id"`
	Photo              *string    `json:"photo"`
	CreatedAt          *time.Time `json:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at"`
	RelatedCountryID   *int64     `json:"related_country_id"`
	RelatedCountryName *string    `json:"related_country_name"`
}

type previewCountry struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type previewCategory struct {
	ID        int64      `json:"id"`
	UserID    *int64     `json:"user_id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type previewUnit struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	ShortCode string     `json:"short_code"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type previewRequisitionCategory struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Description       *string    `json:"description"`
	IsActive          bool       `json:"is_active"`
	RequisitionsCount int64      `json:"requisitions_count"`
	CreatedAt         *time.Time `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at"`
}

type previewSheet struct {
	ID                int64           `json:"id"`
	SheetID           string          `json:"sheet_id"`
	SheetName         string          `json:"sheet_name"`
	StoreName         *string         `json:"store_name"`
	ShopifyName       *string         `json:"shopify_name"`
	Country           *string         `json:"country"`
	CCAgents          *string         `json:"cc_agents"`
	SKU               *string         `json:"sku"`
	AutoPickupEnabled bool            `json:"auto_pickup_enabled"`
	AutoPickupTabs    json.RawMessage `json:"auto_pickup_tabs"`
}

type previewProductRow struct {
	ID            int64            `json:"id"`
	UserID        *int64           `json:"user_id"`
	Name          string           `json:"name"`
	StoreName     string           `json:"store_name"`
	Merchant      *string          `json:"merchant"`
	Country       *string          `json:"country"`
	Slug          string           `json:"slug"`
	Code          string           `json:"code"`
	Quantity      int64            `json:"quantity"`
	BuyingPrice   *numeric.Decimal `json:"buying_price"`
	SellingPrice  *numeric.Decimal `json:"selling_price"`
	QuantityAlert int64            `json:"quantity_alert"`
	Tax           *numeric.Decimal `json:"tax"`
	TaxType       string           `json:"tax_type"`
	Notes         *string          `json:"notes"`
	ProductImage  *string          `json:"product_image"`
	CategoryID    int64            `json:"category_id"`
	UnitID        int64            `json:"unit_id"`
	CreatedAt     *time.Time       `json:"created_at"`
}

type previewProductUser struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	StoreAddress *string `json:"store_address"`
}

type previewInventoryTotals struct {
	ProductCode   string `json:"product_code"`
	TotalAdded    int64  `json:"total_stock_added"`
	TotalDeducted int64  `json:"total_stock_deducted"`
}

type previewInboundTotal struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"inbound_quantity"`
}
