package models

import (
	"testing"
	"time"
)

func TestBankTransaction_IsCredit(t *testing.T) {
	tests := []struct {
		name string
		amount   float64
		direction string
		want bool
	}{
		{
			name: "positive amount",
			amount: 100.0,
			direction: "",
			want: true,
		},
		{
			name: "negative amount",
			amount: -50.0,
			direction: "",
			want: false,
		},
		{
			name: "zero amount",
			amount: 0,
			direction: "",
			want: false,
		},
		{
			name: "explicit credit direction",
			amount: -50.0,
			direction: "credit",
			want: true,
		},
		{
			name: "explicit debit direction",
			amount: 100.0,
			direction: "debit",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &BankTransaction{
				Amount: tt.amount,
				Direction: tt.direction,
			}
			if got := tr.IsCredit(); got != tt.want {
				t.Errorf("BankTransaction.IsCredit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankTransaction_IsDebit(t *testing.T) {
	tests := []struct {
		name string
		amount   float64
		direction string
		want bool
	}{
		{
			name: "negative amount",
			amount: -100.0,
			direction: "",
			want: true,
		},
		{
			name: "positive amount",
			amount: 50.0,
			direction: "",
			want: false,
		},
		{
			name: "zero amount",
			amount: 0,
			direction: "",
			want: false,
		},
		{
			name: "explicit debit direction",
			amount: 100.0,
			direction: "debit",
			want: true,
		},
		{
			name: "explicit credit direction",
			amount: -50.0,
			direction: "credit",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &BankTransaction{
				Amount: tt.amount,
				Direction: tt.direction,
			}
			if got := tr.IsDebit(); got != tt.want {
				t.Errorf("BankTransaction.IsDebit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankTransaction_GetAmount(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
		want   float64
	}{
		{"positive amount", 100.50, 100.50},
		{"negative amount", -50.25, 50.25},
		{"zero amount", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &BankTransaction{Amount: tt.amount}
			if got := tr.GetAmount(); got != tt.want {
				t.Errorf("BankTransaction.GetAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankStatement_ValidatePeriod(t *testing.T) {
	tests := []struct {
		name      string
		startDate time.Time
		endDate   time.Time
		wantErr   bool
	}{
		{
			name:      "valid period",
			startDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			endDate:   time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
			wantErr:   false,
		},
		{
			name:      "end before start",
			startDate: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC),
			endDate:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			wantErr:   true,
		},
		{
			name:      "same day",
			startDate: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
			endDate:   time.Date(2026, 1, 15, 23, 59, 59, 0, time.UTC),
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt := &BankStatement{
				StartDate: tt.startDate,
				EndDate:   tt.endDate,
			}
			err := stmt.ValidatePeriod()
			if (err != nil) != tt.wantErr {
				t.Errorf("BankStatement.ValidatePeriod() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
