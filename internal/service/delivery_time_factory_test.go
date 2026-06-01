package service

import (
	"testing"
	"time"
)

func TestDeliveryTimeFactory_Deadline(t *testing.T) {
	factory := NewDeliveryTimeFactory()
	now := time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		transportType string
		wantDeadline  time.Time
		wantErr       bool
	}{
		{
			name:          "on foot",
			transportType: "on_foot",
			wantDeadline:  now.Add(30 * time.Minute),
			wantErr:       false,
		},
		{
			name:          "scooter",
			transportType: "scooter",
			wantDeadline:  now.Add(15 * time.Minute),
			wantErr:       false,
		},
		{
			name:          "car",
			transportType: "car",
			wantDeadline:  now.Add(5 * time.Minute),
			wantErr:       false,
		},
		{
			name:          "unknown transport type",
			transportType: "plane",
			wantDeadline:  time.Time{},
			wantErr:       true,
		},
		{
			name:          "empty transport type",
			transportType: "",
			wantDeadline:  time.Time{},
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := factory.Deadline(tt.transportType, now)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			if !got.Equal(tt.wantDeadline) {
				t.Fatalf("expected deadline %v, got %v", tt.wantDeadline, got)
			}
		})
	}
}
