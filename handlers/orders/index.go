package orders

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Board struct {
	Orders    []models.SheetOrder `json:"orders"`
	Total     int                 `json:"total"`
	FetchedAt string              `json:"fetched_at"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	query, err := visibleOrders(r, user)
	if err != nil {
		return web.Fail(err)
	}
	orders, err := query.
		OrderByRaw(`GREATEST(
			COALESCE(edited_at, created_at, '1970-01-01'),
			COALESCE(updated_at, created_at, '1970-01-01'),
			COALESCE(created_at, '1970-01-01')
		) DESC, id DESC`).
		Limit(100).
		Get[models.SheetOrder](r)
	if err != nil {
		return web.Fail(err)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	board := Board{
		Orders:    orders,
		Total:     total,
		FetchedAt: date.Now(r).Format(time.RFC3339),
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"board": inertia.Live(board, events.OrderBoardChanged{}),
	})
}
