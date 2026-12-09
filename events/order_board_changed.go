package events

import "go.laravel.com/broadcast"

// OrderBoardChanged tells every open orders board that sheet_orders changed in
// the shared database, so its live props fetch the latest rows.
type OrderBoardChanged struct {
	OrderID   int64  `json:"order_id"`
	OrderNo   string `json:"order_no"`
	Status    string `json:"status"`
	ChangedAt string `json:"changed_at"`
}

func (OrderBoardChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("orders")}
}

func (OrderBoardChanged) BroadcastAs() string {
	return "OrderBoardChanged"
}

func (OrderBoardChanged) BroadcastNow() bool {
	return true
}
