package model

import "strings"

// Account is where an expense was paid from: a bank account, e-wallet, cash,
// or one of the dedicated Jago pockets.
type Account string

const (
	AccountJagoMain    Account = "Jago Main"
	AccountGoPay       Account = "GoPay"
	AccountBRI         Account = "BRI"
	AccountCash        Account = "Cash"
	AccountDate        Account = "Date"
	AccountBills       Account = "Bills"
	AccountEducation   Account = "Education"
	AccountOrthodental Account = "Orthodental"
	AccountNikahCard   Account = "Nikah Card"
)

var allAccounts = []Account{
	AccountJagoMain,
	AccountGoPay,
	AccountBRI,
	AccountCash,
	AccountDate,
	AccountBills,
	AccountEducation,
	AccountOrthodental,
	AccountNikahCard,
}

// AllAccounts returns a copy of the fixed account list.
func AllAccounts() []Account {
	result := make([]Account, len(allAccounts))
	copy(result, allAccounts)
	return result
}

// MatchAccount matches s to an Account ignoring case and spaces ("jago" means
// Jago Main). It returns Jago Main and false when s matches nothing.
func MatchAccount(s string) (Account, bool) {
	key := strings.ToLower(strings.ReplaceAll(s, " ", ""))
	if key == "jago" {
		return AccountJagoMain, true
	}
	for _, a := range allAccounts {
		if key == strings.ToLower(strings.ReplaceAll(string(a), " ", "")) {
			return a, true
		}
	}
	return AccountJagoMain, false
}

// Person is who an expense belongs to.
type Person string

const (
	PersonDiky  Person = "Diky"
	PersonWife  Person = "Wife"
	PersonJoint Person = "Joint"
)

var allPersons = []Person{PersonDiky, PersonWife, PersonJoint}

// AllPersons returns a copy of the fixed person list.
func AllPersons() []Person { return append([]Person(nil), allPersons...) }
