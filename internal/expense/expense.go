package expense

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dikyayodihamzah/expense-tracer/internal/model"
	"github.com/dikyayodihamzah/expense-tracer/internal/pkg/utils"
)

// ParseAddCommand parses "/add <description> <nominal> <category> [@account] [DD/MM/YYYY]" args.
// A trailing date is optional; without it Date stays empty and means today.
// The account is optional too; when omitted it stays empty and the caller picks
// the sender's default (typed-in expenses are usually paid in cash).
func ParseAddCommand(args string) (*model.Expense, error) {
	const usage = "usage: /add <description> <nominal> <category> [@account] [DD/MM/YYYY]"
	parts := strings.Fields(args)

	var date string
	// No category or nominal contains "/", so a trailing "/" token is the date.
	if n := len(parts); n > 0 && strings.Contains(parts[n-1], "/") {
		t, err := time.Parse("2/1/2006", parts[n-1])
		if err != nil {
			return nil, fmt.Errorf("invalid date %q (expected DD/MM/YYYY)", parts[n-1])
		}
		date = t.Format("02/01/2006")
		parts = parts[:n-1]
	}
	var account model.Account
	if n := len(parts); n > 0 && strings.HasPrefix(parts[n-1], "@") {
		a, ok := model.MatchAccount(strings.TrimPrefix(parts[n-1], "@"))
		if !ok {
			return nil, fmt.Errorf("unknown account %q (use one of: %s)", parts[n-1], accountList())
		}
		account = a
		parts = parts[:n-1]
	}
	if len(parts) < 3 {
		return nil, fmt.Errorf(usage)
	}

	// The nominal is the last numeric token: the description is everything
	// before it and the category, which may span several words, everything after.
	i := len(parts) - 1
	var nominal int64
	for ; i >= 0; i-- {
		n, err := strconv.ParseInt(parts[i], 10, 64)
		if err == nil {
			nominal = n
			break
		}
	}
	if i < 0 {
		return nil, fmt.Errorf("nominal must be a number")
	}
	if i == 0 || i == len(parts)-1 {
		return nil, fmt.Errorf(usage)
	}

	return &model.Expense{
		Date:        date,
		Description: strings.Join(parts[:i], " "),
		Nominal:     nominal,
		Category:    model.MatchCategory(strings.Join(parts[i+1:], " ")),
		Account:     account,
	}, nil
}

func accountList() string {
	var names []string
	for _, a := range model.AllAccounts() {
		names = append(names, "@"+strings.ToLower(strings.ReplaceAll(string(a), " ", "")))
	}
	return strings.Join(names, ", ")
}

// FillExpenseMeta sets Date (if empty) and Month from the given time.
func FillExpenseMeta(e *model.Expense, now time.Time) error {
	if e.Date == "" {
		e.Date = now.Format("02/01/2006")
	}
	month, err := MonthFromDate(e.Date)
	if err != nil {
		return err
	}
	e.Month = month
	return nil
}

// MonthFromDate returns the full month name from a DD/MM/YYYY date string.
func MonthFromDate(date string) (string, error) {
	t, err := time.Parse("02/01/2006", date)
	if err != nil {
		return "", fmt.Errorf("invalid date %q (expected DD/MM/YYYY): %w", date, err)
	}
	return t.Format("January"), nil
}

// FormatConfirmation formats a parsed expense for user confirmation.
func FormatConfirmation(e *model.Expense) string {
	return fmt.Sprintf(
		"📋 *Expense Details*\n\n📅 Date: %s\n💳 Account: %s\n👤 Person: %s\n🗂 Category: %s\n📝 Description: %s\n💰 Nominal: Rp %s\n\nSave this expense?",
		e.Date,
		accountOf(e),
		personOf(e),
		string(e.Category),
		e.Description,
		utils.FormatNominal(e.Nominal),
	)
}

// FormatConfirmations formats one or more parsed expenses (same date) for user confirmation.
func FormatConfirmations(es []*model.Expense) string {
	if len(es) == 1 {
		return FormatConfirmation(es[0])
	}
	var lines []string
	var total int64
	for i, e := range es {
		total += e.Nominal
		lines = append(lines, fmt.Sprintf("%d. 🗂 %s — %s — Rp %s", i+1, e.Category, e.Description, utils.FormatNominal(e.Nominal)))
	}
	return fmt.Sprintf(
		"📋 *Expense Details*\n\n📅 Date: %s\n💳 Account: %s\n👤 Person: %s\n%s\n\n💰 Total: Rp %s\n\nSave these %d expenses?",
		es[0].Date, accountOf(es[0]), personOf(es[0]), strings.Join(lines, "\n"), utils.FormatNominal(total), len(es),
	)
}

func accountOf(e *model.Expense) model.Account {
	if e.Account == "" {
		return model.AccountJagoMain
	}
	return e.Account
}

func personOf(e *model.Expense) model.Person {
	if e.Person == "" {
		return model.PersonDiky
	}
	return e.Person
}

// FormatSaved formats the confirmation sent after expenses were written to the sheet.
func FormatSaved(es []*model.Expense) string {
	if len(es) == 1 {
		return fmt.Sprintf("✅ Saved: %s — Rp %s", es[0].Description, utils.FormatNominal(es[0].Nominal))
	}
	var total int64
	for _, e := range es {
		total += e.Nominal
	}
	return fmt.Sprintf("✅ Saved %d expenses — Rp %s", len(es), utils.FormatNominal(total))
}

// FormatToday formats today's expenses as a message.
func FormatToday(rows [][]any, today string) string {
	var lines []string
	var total int64

	for _, row := range rows {
		if len(row) < 6 {
			continue
		}
		if row[1] != today {
			continue
		}
		desc, _ := row[4].(string)
		nomStr, _ := row[5].(string)
		nom, _ := strconv.ParseInt(nomStr, 10, 64)
		total += nom
		lines = append(lines, fmt.Sprintf("• %s — Rp %s", desc, utils.FormatNominal(nom)))
	}

	if len(lines) == 0 {
		return "No expenses recorded today."
	}
	return fmt.Sprintf("*Today (%s)*\n\n%s\n\n*Total: Rp %s*", today, strings.Join(lines, "\n"), utils.FormatNominal(total))
}

// FormatSummary formats a monthly category breakdown.
func FormatSummary(rows [][]any, month string) string {
	totals := make(map[string]int64)
	var grandTotal int64

	for _, row := range rows {
		if len(row) < 6 {
			continue
		}
		if row[2] != month {
			continue
		}
		cat, _ := row[3].(string)
		nomStr, _ := row[5].(string)
		nom, _ := strconv.ParseInt(nomStr, 10, 64)
		totals[cat] += nom
		grandTotal += nom
	}

	if len(totals) == 0 {
		return fmt.Sprintf("No expenses found for %s.", month)
	}

	var lines []string
	for _, c := range model.AllCategories() {
		if v, ok := totals[string(c)]; ok {
			lines = append(lines, fmt.Sprintf("• %s: Rp %s", c, utils.FormatNominal(v)))
		}
	}
	return fmt.Sprintf("*%s Summary*\n\n%s\n\n*Total: Rp %s*", month, strings.Join(lines, "\n"), utils.FormatNominal(grandTotal))
}

// FormatBudget formats the monthly budget progress for the given day.
func FormatBudget(rows [][]any, now time.Time) string {
	if len(rows) < 2 {
		return "No budget data available."
	}

	todayDay := strconv.Itoa(now.Day())

	for _, row := range rows[1:] {
		if len(row) < 4 {
			continue
		}
		d, _ := row[0].(string)
		if d != todayDay {
			continue
		}
		dailyExp := utils.FormatNominalFromStr(row[1].(string))
		cumExp := utils.FormatNominalFromStr(row[2].(string))
		cumBudget := utils.FormatNominalFromStr(row[3].(string))
		return fmt.Sprintf(
			"*Budget Progress (Day %s)*\n\n📆 Today's Expense: %s\n📊 Cumulative Expense: %s\n🎯 Cumulative Budget: %s",
			d, dailyExp, cumExp, cumBudget,
		)
	}

	return fmt.Sprintf("No budget data found for day %s.", todayDay)
}
