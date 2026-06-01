//go:build integration

package repository

import (
	"context"
	"service-courier/internal/model"
	"service-courier/internal/testutil"
	"testing"
)

func TestCourierRepository_CreateAndGetByID(t *testing.T) {
	testutil.RunMigrations(t)

	pool := testutil.NewTestPool(t)
	testutil.TruncateTables(t, pool)

	repo := NewCourierRepository(pool)

	created, err := repo.CreateCourier(context.Background(), model.Courier{
		Name:          "Anton",
		Phone:         "+37444111223",
		Status:        "available",
		TransportType: "scooter",
	})
	if err != nil {
		t.Fatalf("create courier: %v", err)
	}

	got, err := repo.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get courier by id: %v", err)
	}

	if got.ID != created.ID {
		t.Fatalf("expected id %d, got %d", created.ID, got.ID)
	}

	if got.Name != created.Name {
		t.Fatalf("expected name %q, got %q", created.Name, got.Name)
	}

	if got.Phone != created.Phone {
		t.Fatalf("expected phone %q, got %q", created.Phone, got.Phone)
	}

	if got.Status != created.Status {
		t.Fatalf("expected status %q, got %q", created.Status, got.Status)
	}

	if got.TransportType != created.TransportType {
		t.Fatalf("expected transport type %q, got %q", created.TransportType, got.TransportType)
	}
}
