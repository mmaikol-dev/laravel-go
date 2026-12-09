package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/models"
)

// WatchOrders broadcasts a change whenever the shared sheet_orders table
// gains a row or an existing row is edited.
type WatchOrders struct{}

type orderFingerprint struct {
	MaxID      int64 `db:"max_id"`
	MaxUpdated int64 `db:"max_updated"`
	MaxEdited  int64 `db:"max_edited"`
}

func (*WatchOrders) Name() string        { return "orders:watch" }
func (*WatchOrders) Description() string { return "Broadcast sheet order changes to the live board" }
func (*WatchOrders) LongRunning() bool   { return true }

func (*WatchOrders) Run(ctx context.Context, c *console.Console) error {
	previous, err := currentFingerprint(ctx)
	if err != nil {
		return err
	}

	c.Infof("Watching sheet_orders for changes (latest id %d)...", previous.MaxID)

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-ticker.C:
			current, err := currentFingerprint(ctx)
			if err != nil {
				c.Errorf("Could not read sheet_orders: %v", err)
				continue
			}

			if current == previous {
				continue
			}

			previous = current

			changed := events.OrderBoardChanged{ChangedAt: date.Now(ctx).Format(time.RFC3339)}
			if latest, err := db.Table("sheet_orders").OrderByDesc("id").First[models.SheetOrder](ctx); err == nil {
				changed.OrderID = latest.ID
				changed.OrderNo = latest.OrderNo
				if latest.Status != nil {
					changed.Status = *latest.Status
				}
			}

			if err := event.Dispatch(ctx, changed); err != nil {
				c.Errorf("Could not broadcast the order change: %v", err)
				continue
			}

			c.Successf("Broadcast order change (latest id %d, order %s)", changed.OrderID, changed.OrderNo)
		}
	}
}

func currentFingerprint(ctx context.Context) (orderFingerprint, error) {
	return db.Table("sheet_orders").
		SelectRaw("COALESCE(MAX(id), 0) AS max_id, COALESCE(MAX(UNIX_TIMESTAMP(updated_at)), 0) AS max_updated, COALESCE(MAX(UNIX_TIMESTAMP(edited_at)), 0) AS max_edited").
		First[orderFingerprint](ctx)
}
