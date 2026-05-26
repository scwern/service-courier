package repository

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"service-courier/internal/model"
	"time"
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
            SELECT id
            FROM couriers
            WHERE status = 'available'
            ORDER BY id
            LIMIT 1
            FOR UPDATE SKIP LOCKED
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

func (r *DeliveryRepository) FindDeliveryForUpdate(ctx context.Context, tx pgx.Tx, orderID string) (model.DeliveryUnassignment, error) {
	query := `
		SELECT courier_id, order_id
		FROM delivery
		WHERE order_id = $1
		FOR UPDATE
	`

	var unassignment model.DeliveryUnassignment

	err := tx.QueryRow(ctx, query, orderID).Scan(
		&unassignment.CourierID,
		&unassignment.OrderID,
	)
	if err != nil {
		return model.DeliveryUnassignment{}, err
	}

	return unassignment, nil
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
