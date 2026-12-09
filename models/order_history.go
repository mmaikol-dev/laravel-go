package models

import "time"

type OrderHistory struct {
	ID        int64      `json:"id"`
	OrderID   int64      `json:"order_id"`
	UserID    *int64     `json:"user_id"`
	Attribute string     `json:"attribute"`
	OldValue  *string    `json:"old_value"`
	NewValue  *string    `json:"new_value"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (OrderHistory) TableName() string {
	return "order_histories"
}
