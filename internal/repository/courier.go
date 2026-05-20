package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"service-courier/internal/model"
)

type CourierRepository struct {
	pool *pgxpool.Pool
}

func NewCourierRepository(pool *pgxpool.Pool) *CourierRepository {
	return &CourierRepository{pool: pool}
}

func (r *CourierRepository) GetByID(ctx context.Context, id int64) (model.Courier, error) {
	query := `SELECT id, name, phone, status 
				FROM couriers 
				WHERE id = $1`

	var courier model.Courier

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&courier.Status,
	)
	if err != nil {
		return model.Courier{}, err
	}
	return courier, nil
}

func (r *CourierRepository) GetAllCouriers(ctx context.Context) ([]model.Courier, error) {
	query := `SELECT id, name, phone, status 
				FROM couriers 
				ORDER BY id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	couriers := make([]model.Courier, 0)
	for rows.Next() {
		var courier model.Courier

		err := rows.Scan(
			&courier.ID,
			&courier.Name,
			&courier.Phone,
			&courier.Status,
		)
		if err != nil {
			return nil, err
		}

		couriers = append(couriers, courier)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return couriers, nil
}

func (r *CourierRepository) CreateCourier(ctx context.Context, courier model.Courier) (model.Courier, error) {
	query := `INSERT INTO couriers (name, phone, status) 
				VALUES ($1,$2,$3) 
				RETURNING id, name, phone, status`

	var created model.Courier

	err := r.pool.QueryRow(
		ctx,
		query,
		courier.Name,
		courier.Phone,
		courier.Status,
	).Scan(
		&created.ID,
		&created.Name,
		&created.Phone,
		&created.Status,
	)
	if err != nil {
		return model.Courier{}, err
	}
	return created, nil
}

func (r *CourierRepository) UpdateCourier(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
	query := `UPDATE couriers
				SET name = COALESCE($2, name), 
				    phone = COALESCE($3, phone), 
				    status = COALESCE($4, status), 
				    updated_at = now() 
				WHERE id = $1 RETURNING id, name, phone, status`

	var updated model.Courier

	err := r.pool.QueryRow(
		ctx,
		query,
		courier.ID,
		courier.Name,
		courier.Phone,
		courier.Status,
	).Scan(
		&updated.ID,
		&updated.Name,
		&updated.Phone,
		&updated.Status,
	)
	if err != nil {
		return model.Courier{}, err
	}
	return updated, nil
}
