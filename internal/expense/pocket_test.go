package expense_test

import (
	"strings"
	"testing"

	"github.com/dikyayodihamzah/expense-tracer/internal/expense"
	"github.com/dikyayodihamzah/expense-tracer/internal/model"
)

func TestParseAddCommand_Account(t *testing.T) {
	e, err := expense.ParseAddCommand("ojek 8000 Transportation @gopay 17/10/2026")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.Account != model.AccountGoPay || e.Category != model.CategoryTransportation || e.Nominal != 8000 || e.Date != "17/10/2026" {
		t.Errorf("got %+v", e)
	}

	e, err = expense.ParseAddCommand("nasi 15000 Eating Out")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.Account != "" {
		t.Errorf("omitted account = %q, want empty (caller applies the default)", e.Account)
	}

	if _, err := expense.ParseAddCommand("nasi 15000 Eating Out @dana"); err == nil || !strings.Contains(err.Error(), "unknown account") {
		t.Errorf("want unknown account error, got %v", err)
	}
}

func TestFormatConfirmations_ShowsAccount(t *testing.T) {
	one := []*model.Expense{{Date: "14/05/2026", Category: model.CategoryEatingOut, Description: "lunch", Nominal: 35000, Account: model.AccountGoPay}}
	many := []*model.Expense{
		{Date: "14/05/2026", Category: model.CategoryGroceries, Description: "milk", Nominal: 25000, Account: model.AccountBRI},
		{Date: "14/05/2026", Category: model.CategoryShopping, Description: "soap", Nominal: 20000, Account: model.AccountBRI},
	}
	if out := expense.FormatConfirmations(one); !strings.Contains(out, "Account: GoPay") {
		t.Errorf("single: %s", out)
	}
	if out := expense.FormatConfirmations(many); !strings.Contains(out, "Account: BRI") {
		t.Errorf("multi: %s", out)
	}
}

func TestFormatPockets(t *testing.T) {
	rows := [][]any{
		{"BRI"},
		{"", "BRI Main", "", float64(254750), float64(100000), float64(154750)},
		{"", "Cash", float64(6000), float64(150000), float64(46000), float64(110000)},
		{"Jago"},
		{"", "Bills", "", float64(2280000), float64(2287000), float64(-7000)},
		{"Total", "", float64(6000), float64(2684750), float64(2433000), float64(257750)},
		{"", "after total", "", float64(1), float64(1), float64(1)},
	}
	out := expense.FormatPockets(rows)
	for _, want := range []string{
		"*BRI*",
		"BRI Main: Rp 154.750 left (used Rp 100.000 of Rp 254.750, 39%)",
		"Cash: Rp 110.000 left (used Rp 46.000 of Rp 156.000, 29%)",
		"*Jago*",
		"⚠️ Bills: Rp -7.000 left",
		"Total left: Rp 257.750",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "after total") {
		t.Errorf("rows after Total must be ignored:\n%s", out)
	}
	if got := expense.FormatPockets(nil); !strings.Contains(got, "No pocket data") {
		t.Errorf("empty: %s", got)
	}
}
