package routes

import (
	"strings"
	"time"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func warehousePreviewProps(r *web.Request, props inertia.Props) (inertia.Props, error) {
	user := models.CurrentUser(r)
	productsQuery, err := visibleProductsQuery(r, user)
	if err != nil {
		return nil, err
	}
	totalProducts, err := productsQuery.Count(r)
	if err != nil {
		return nil, err
	}
	totalStock, err := productsQuery.Sum[int64](r, "quantity")
	if err != nil {
		return nil, err
	}
	products, err := productsQuery.
		Select("id", "name", "quantity", "quantity_alert").
		OrderBy("name").
		Get[previewWarehouseProduct](r)
	if err != nil {
		return nil, err
	}

	productIDs := make([]int64, 0, len(products))
	for _, product := range products {
		productIDs = append(productIDs, product.ID)
	}
	totalBarcodes := 0
	var recentScans []previewBarcode
	if len(productIDs) > 0 {
		totalBarcodes, err = db.Table("barcodes").WhereIn("product_id", productIDs).Count(r)
		if err != nil {
			return nil, err
		}
		recentScans, err = db.Table("barcodes").
			WhereIn("product_id", productIDs).
			Select("id", "product_name", "barcode", "operation_type", "scanned_by", "scanned_at").
			OrderByDesc("created_at").
			Limit(10).
			Get[previewBarcode](r)
		if err != nil {
			return nil, err
		}
	}

	transfersQuery := db.Table("transfers")
	if user.Role() != "g.o.d" {
		country, err := previewCountryName(r, user)
		if err != nil {
			return nil, err
		}
		if country == "" {
			transfersQuery = transfersQuery.WhereRaw("1 = 0")
		} else {
			transfersQuery = transfersQuery.WhereRaw("LOWER(TRIM(country)) = ?", strings.ToLower(country))
		}
	}
	if user.Role() == "merchant" {
		transfersQuery = transfersQuery.WhereEq("merchant", user.Name)
	}
	totalTransfers, err := transfersQuery.Count(r)
	if err != nil {
		return nil, err
	}
	transferRegions, err := transfersQuery.
		Select("region").
		SelectRaw("SUM(quantity) AS total").
		GroupBy("region").
		OrderByDesc("total").
		Get[previewTransferRegion](r)
	if err != nil {
		return nil, err
	}
	transfersByRegion := make([]map[string]any, 0, len(transferRegions))
	for _, region := range transferRegions {
		transfersByRegion = append(transfersByRegion, map[string]any{"region": valueOrEmpty(region.Region), "total": region.Total})
	}

	depletedProducts := make([]map[string]any, 0)
	nearDepletedProducts := make([]map[string]any, 0)
	for _, product := range products {
		if product.Quantity <= 0 {
			depletedProducts = append(depletedProducts, map[string]any{
				"id": product.ID, "name": product.Name, "quantity": product.Quantity,
			})
		} else if product.QuantityAlert != nil && product.Quantity <= *product.QuantityAlert {
			nearDepletedProducts = append(nearDepletedProducts, map[string]any{
				"id": product.ID, "name": product.Name, "quantity": product.Quantity, "quantity_alert": *product.QuantityAlert,
			})
		}
	}
	if len(depletedProducts) > 20 {
		depletedProducts = depletedProducts[:20]
	}
	if len(nearDepletedProducts) > 20 {
		nearDepletedProducts = nearDepletedProducts[:20]
	}

	inDelivery := map[int64]int64{}
	delivered := map[int64]int64{}
	if len(productIDs) > 0 {
		orderQuery, err := orderQueryForPreview(r, user)
		if err != nil {
			return nil, err
		}
		deliveryRows, err := orderQuery.
			WhereIn("inventory_product_id", productIDs).
			WhereIn("status", []string{"Scheduled", "Dispatched"}).
			Select("inventory_product_id").
			SelectRaw("SUM(quantity) AS total_quantity").
			GroupBy("inventory_product_id").
			Get[previewProductDeliveryTotal](r)
		if err != nil {
			return nil, err
		}
		for _, row := range deliveryRows {
			inDelivery[row.ProductID] = row.Quantity
		}
		deliveredRows, err := orderQuery.
			WhereIn("inventory_product_id", productIDs).
			WhereEq("status", "Delivered").
			Select("inventory_product_id").
			SelectRaw("SUM(quantity) AS total_quantity").
			GroupBy("inventory_product_id").
			Get[previewProductDeliveryTotal](r)
		if err != nil {
			return nil, err
		}
		for _, row := range deliveredRows {
			delivered[row.ProductID] = row.Quantity
		}
	}

	productReport := make([]map[string]any, 0, len(products))
	for _, product := range products {
		inDeliveryQuantity := inDelivery[product.ID]
		productReport = append(productReport, map[string]any{
			"name": product.Name, "current": product.Quantity,
			"available":  max(product.Quantity-inDeliveryQuantity, 0),
			"inDelivery": inDeliveryQuantity, "totalDelivered": delivered[product.ID],
		})
	}

	props["userName"] = user.Name
	props["warehouseReport"] = map[string]any{
		"summary": map[string]any{
			"totalProducts": totalProducts, "totalBarcodes": totalBarcodes,
			"totalTransfers": totalTransfers, "totalStock": totalStock,
		},
		"depletedProducts": depletedProducts, "nearDepletedProducts": nearDepletedProducts,
		"transfersByRegion": transfersByRegion, "recentScans": recentScans, "products": productReport,
	}
	return props, nil
}

type previewWarehouseProduct struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Quantity      int64  `json:"quantity"`
	QuantityAlert *int64 `json:"quantity_alert"`
}

type previewBarcode struct {
	ID            int64      `json:"id"`
	ProductName   string     `json:"product_name"`
	Barcode       string     `json:"barcode"`
	OperationType string     `json:"operation_type"`
	ScannedBy     *string    `json:"scanned_by"`
	ScannedAt     *time.Time `json:"scanned_at"`
}

type previewTransferRegion struct {
	Region *string `json:"region"`
	Total  int64   `json:"total"`
}

type previewProductDeliveryTotal struct {
	ProductID int64 `json:"inventory_product_id"`
	Quantity  int64 `json:"total_quantity"`
}
