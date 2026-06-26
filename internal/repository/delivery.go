package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/model"
)

type DeliveryRepository struct {
	pool *pgxpool.Pool
}

func NewDeliveryRepository(pool *pgxpool.Pool) *DeliveryRepository {
	return &DeliveryRepository{pool: pool}
}

func (r *DeliveryRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *DeliveryRepository) TakeAvailableCourier(ctx context.Context, tx pgx.Tx) (model.AssignedCourier, error) {
	query := `
		UPDATE couriers
		SET status = 'busy', updated_at = now()
		WHERE id = (
			SELECT c.id
			FROM couriers c
			LEFT JOIN (
				SELECT courier_id, COUNT(*) AS delivery_count
				FROM delivery
				GROUP BY courier_id
			) d ON d.courier_id = c.id
			WHERE c.status = 'available'
			ORDER BY COALESCE(d.delivery_count, 0), c.id
			LIMIT 1
			FOR UPDATE OF c SKIP LOCKED
		)
		RETURNING id, transport_type
	`

	var courier model.AssignedCourier

	err := tx.QueryRow(ctx, query).Scan(
		&courier.ID,
		&courier.TransportType,
	)
	if err != nil {
		return model.AssignedCourier{}, err
	}
	return courier, nil
}

func (r *DeliveryRepository) CreateDelivery(ctx context.Context, tx pgx.Tx, courierID int64, orderID string, deadline time.Time) (model.DeliveryAssignment, error) {
	query := `
		INSERT INTO delivery (courier_id, order_id, deadline)
		VALUES ($1, $2, $3)
		RETURNING courier_id, order_id, deadline
	`

	var assignment model.DeliveryAssignment

	err := tx.QueryRow(ctx, query, courierID, orderID, deadline).Scan(
		&assignment.CourierID,
		&assignment.OrderID,
		&assignment.Deadline,
	)
	if err != nil {
		return model.DeliveryAssignment{}, err
	}

	return assignment, nil
}

func (r *DeliveryRepository) FindDeliveryForUpdate(ctx context.Context, tx pgx.Tx, orderID string) (model.DeliveryOrderLink, error) {
	query := `
		SELECT courier_id, order_id
		FROM delivery
		WHERE order_id = $1
		FOR UPDATE
	`

	var link model.DeliveryOrderLink

	err := tx.QueryRow(ctx, query, orderID).Scan(
		&link.CourierID,
		&link.OrderID,
	)
	if err != nil {
		return model.DeliveryOrderLink{}, err
	}

	return link, nil
}

func (r *DeliveryRepository) FindDeliveryAssignmentByOrderID(
	ctx context.Context,
	tx pgx.Tx,
	orderID string,
) (model.DeliveryAssignment, error) {
	query := `
		SELECT d.courier_id, d.order_id, c.transport_type, d.deadline
		FROM delivery d
		JOIN couriers c ON c.id = d.courier_id
		WHERE d.order_id = $1
		FOR UPDATE
	`

	var assignment model.DeliveryAssignment

	err := tx.QueryRow(ctx, query, orderID).Scan(
		&assignment.CourierID,
		&assignment.OrderID,
		&assignment.TransportType,
		&assignment.Deadline,
	)
	if err != nil {
		return model.DeliveryAssignment{}, err
	}

	return assignment, nil
}

func (r *DeliveryRepository) DeleteDelivery(ctx context.Context, tx pgx.Tx, orderID string) error {
	query := `
		DELETE FROM delivery
		WHERE order_id = $1
	`

	_, err := tx.Exec(ctx, query, orderID)
	return err
}

func (r *DeliveryRepository) MarkCourierAvailable(ctx context.Context, tx pgx.Tx, courierID int64) error {
	query := `
		UPDATE couriers
		SET status = 'available', updated_at = now()
		WHERE id = $1
	`

	_, err := tx.Exec(ctx, query, courierID)
	return err
}

func (r *DeliveryRepository) ReleaseExpiredDeliveries(ctx context.Context) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	updateQuery := `
		UPDATE couriers
		SET status = 'available', updated_at = now()
		WHERE status = 'busy'
			AND id IN (
				SELECT courier_id
				FROM delivery
				WHERE deadline < now()
			)
	`

	tag, err := tx.Exec(ctx, updateQuery)
	if err != nil {
		return 0, err
	}

	deleteQuery := `
		DELETE FROM delivery
		WHERE deadline < now()
	`

	if _, err := tx.Exec(ctx, deleteQuery); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}

func (r *DeliveryRepository) LockOrder(ctx context.Context, tx pgx.Tx, orderID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, orderID)
	return err
}
