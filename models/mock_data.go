package models

var MockLedgers = []Ledger{
	{Name: "John Doe", Parent: "Sundry Debtors", Opening: "50000"},
	{Name: "Jane Smith", Parent: "Sundry Creditors", Opening: "30000"},
	{Name: "Acme Corp", Parent: "Sundry Debtors", Opening: "120000"},
	{Name: "Bob Accountant", Parent: "Expenses", Opening: "0"},
}
