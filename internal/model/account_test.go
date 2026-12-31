package model_test

import (
	"testing"

	"github.com/dikyayodihamzah/expense-tracer/internal/model"
)

func TestMatchAccount(t *testing.T) {
	tests := []struct {
		in     string
		want   model.Account
		wantOK bool
	}{
		{"GoPay", model.AccountGoPay, true},
		{"gopay", model.AccountGoPay, true},
		{"Jago Main", model.AccountJagoMain, true},
		{"jagomain", model.AccountJagoMain, true},
		{"jago", model.AccountJagoMain, true},
		{" bri ", model.AccountBRI, true},
		{"date", model.AccountDate, true},
		{"nikahcard", model.AccountNikahCard, true},
		{"", model.AccountJagoMain, false},
		{"dana", model.AccountJagoMain, false},
	}
	for _, tt := range tests {
		got, ok := model.MatchAccount(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("MatchAccount(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestMatchCategory_Health(t *testing.T) {
	if got := model.MatchCategory("health"); got != model.CategoryHealth {
		t.Errorf("MatchCategory(health) = %q", got)
	}
}
