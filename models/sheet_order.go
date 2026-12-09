package models

import (
	"time"

	"go.laravel.com/numeric"
)

// SheetOrder mirrors a row of the sheet_orders table owned by the existing
// Laravel application.
type SheetOrder struct {
	ID              int64            `json:"id"`
	OrderNo         string           `json:"order_no"`
	OrderDate       *time.Time       `json:"order_date"`
	Amount          *numeric.Decimal `json:"amount"`
	Quantity        *int64           `json:"quantity"`
	Item            *string          `json:"item" db:"-"`
	DeliveryDate    *time.Time       `json:"delivery_date"`
	ClientName      *string          `json:"client_name"`
	Address         *string          `json:"address"`
	ProductName     *string          `json:"product_name"`
	City            *string          `json:"city"`
	Country         *string          `json:"country"`
	Phone           *string          `json:"phone"`
	Confirmed       *bool            `json:"confirmed"`
	Comments        *string          `json:"comments"`
	Agent           *string          `json:"agent"`
	AgentID         *int64           `json:"agent_id"`
	AssignedAt      *time.Time       `json:"assigned_at"`
	StoreName       *string          `json:"store_name"`
	Status          *string          `json:"status"`
	Code            *string          `json:"code"`
	OrderType       *string          `json:"order_type"`
	AltNo           *string          `json:"alt_no"`
	Merchant        string           `json:"merchant"`
	CCEmail         *string          `json:"cc_email"`
	Instructions    *string          `json:"instructions"`
	InvoiceCode     *string          `json:"invoice_code" db:"-"`
	SheetID         *string          `json:"sheet_id"`
	SheetName       string           `json:"sheet_name"`
	ClearanceStatus *string          `json:"clearance_status"`
	ClearanceNote   *string          `json:"clearance_note"`
	CreatedAt       *time.Time       `json:"created_at"`
	UpdatedAt       *time.Time       `json:"updated_at"`
	EditedAt        *time.Time       `json:"edited_at"`
}

func (SheetOrder) TableName() string {
	return "sheet_orders"
}
