//go:build integration

package service

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"service-courier/internal/model"
	"service-courier/internal/repository"
	"service-courier/internal/testutil"
	"testing"
)

func TestDeliveryService_AssignAndUnassign(t *testing.T) {
	testutil.RunMigrations(t)

	pool := testutil.NewTestPool(t)
	testutil.TruncateTables(t, pool)

	courierRepo := repository.NewCourierRepository(pool)
	deliveryRepo := repository.NewDeliveryRepository(pool)
	deliveryFactory := NewDeliveryTimeFactory()
	deliveryService := NewDeliveryService(deliveryRepo, deliveryFactory)

	courier, err := courierRepo.CreateCourier(context.Background(), model.Courier{
		Name:          "Anton",
		Phone:         "+37444111224",
		Status:        "available",
		TransportType: "scooter",
	})
	if err != nil {
		t.Fatalf("create courier: %v", err)
	}

	const orderID = "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c"

	assignment, err := deliveryService.Assign(context.Background(), orderID)
	if err != nil {
		t.Fatalf("assign delivery: %v", err)
	}

	if assignment.CourierID != courier.ID {
		t.Fatalf("expected courier id %d, got %d", courier.ID, assignment.CourierID)
	}

	if assignment.OrderID != orderID {
		t.Fatalf("expected order id %q, got %q", orderID, assignment.OrderID)
	}

	if assignment.TransportType != "scooter" {
		t.Fatalf("expected transport type %q, got %q", "scooter", assignment.TransportType)
	}

	assignedCourier, err := courierRepo.GetByID(context.Background(), courier.ID)
	if err != nil {
		t.Fatalf("get assigned courier: %v", err)
	}

	if assignedCourier.Status != "busy" {
		t.Fatalf("expected courier status %q after assign, got %q", "busy", assignedCourier.Status)
	}

	unassignment, err := deliveryService.Unassign(context.Background(), orderID)
	if err != nil {
		t.Fatalf("unassign delivery: %v", err)
	}

	if unassignment.CourierID != courier.ID {
		t.Fatalf("expected unassigned courier id %d, got %d", courier.ID, unassignment.CourierID)
	}

	if unassignment.OrderID != orderID {
		t.Fatalf("expected unassigned order id %q, got %q", orderID, unassignment.OrderID)
	}

	releasedCourier, err := courierRepo.GetByID(context.Background(), courier.ID)
	if err != nil {
		t.Fatalf("get released courier: %v", err)
	}

	if releasedCourier.Status != "available" {
		t.Fatalf("expected courier status %q after unassign, got %q", "available", releasedCourier.Status)
	}
}

func TestDeliveryService_AssignNoAvailableCouriers(t *testing.T) {
	testutil.RunMigrations(t)

	pool := testutil.NewTestPool(t)
	testutil.TruncateTables(t, pool)

	deliveryRepo := repository.NewDeliveryRepository(pool)
	deliveryFactory := NewDeliveryTimeFactory()
	deliveryService := NewDeliveryService(deliveryRepo, deliveryFactory)

	const orderID = "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c"

	_, err := deliveryService.Assign(context.Background(), orderID)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestDeliveryService_ReleaseExpiredDeliveries(t *testing.T) {
	testutil.RunMigrations(t)

	pool := testutil.NewTestPool(t)
	testutil.TruncateTables(t, pool)

	courierRepo := repository.NewCourierRepository(pool)
	deliveryRepo := repository.NewDeliveryRepository(pool)
	deliveryFactory := NewDeliveryTimeFactory()
	deliveryService := NewDeliveryService(deliveryRepo, deliveryFactory)

	courier, err := courierRepo.CreateCourier(context.Background(), model.Courier{
		Name:          "Anton",
		Phone:         "+37444111225",
		Status:        "busy",
		TransportType: "car",
	})
	if err != nil {
		t.Fatalf("create courier: %v", err)
	}

	_, err = pool.Exec(context.Background(), `
		INSERT INTO delivery (courier_id, order_id, deadline)
		VALUES ($1, $2, now() - interval '1 minute')
	`, courier.ID, "expired-order")
	if err != nil {
		t.Fatalf("insert expired delivery: %v", err)
	}

	released, err := deliveryService.ReleaseExpiredDeliveries(context.Background())
	if err != nil {
		t.Fatalf("release expired deliveries: %v", err)
	}

	if released != 1 {
		t.Fatalf("expected released couriers %d, got %d", 1, released)
	}

	got, err := courierRepo.GetByID(context.Background(), courier.ID)
	if err != nil {
		t.Fatalf("get courier: %v", err)
	}

	if got.Status != "available" {
		t.Fatalf("expected courier status %q, got %q", "available", got.Status)
	}

	var deliveryCount int
	err = pool.QueryRow(context.Background(), `
		SELECT COUNT(*)
		FROM delivery
		WHERE order_id = $1
	`, "expired-order").Scan(&deliveryCount)
	if err != nil {
		t.Fatalf("count delivery rows: %v", err)
	}

	if deliveryCount != 0 {
		t.Fatalf("expected expired delivery to be deleted, got rows %d", deliveryCount)
	}
}
