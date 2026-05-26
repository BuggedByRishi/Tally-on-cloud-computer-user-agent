package main

import (
	"tally-master-creator/accountingmodels"
	"tally-master-creator/inventorymodels"
	"tally-master-creator/payrollmodels"
)

func main() {

	accountingmodels.LedgerMain()

	accountingmodels.GroupMain()

	accountingmodels.VoucherMain()

	accountingmodels.BudgetMain()

	accountingmodels.ScenarioMain()

	// -------------------------------------------- // Inventory Masters

	inventorymodels.StockGroupMain()

	inventorymodels.StockItemMain()

	inventorymodels.StockCategoryMain()

	inventorymodels.UnitMain()

	inventorymodels.GodownMain()

	// -------------------------------------------- // Payroll Masters

	payrollmodels.CostCategoryMain()

	payrollmodels.EmployeeGroupMain()

	payrollmodels.EmployeeMain()

	payrollmodels.AttendanceTypeMain()

	payrollmodels.PayHeadMain()
}
