package main

import (
	"log"

	"go-hris-payroll-system/payroll"
)

func main() {
	hris := payroll.NewHRIS()
	if err := seedEmployees(hris); err != nil {
		log.Fatalf("gagal melakukan seed data awal: %v", err)
	}

	app := NewCLIApp(hris)
	app.Run()
}

func seedEmployees(hris *payroll.HRIS) error {
	employees := []struct {
		id      string
		name    string
		payroll payroll.PayrollCalculator
	}{
		{
			id:   "EMP001",
			name: "Andi Pratama",
			payroll: payroll.FullTimeEmployee{
				BaseSalary: 12000000,
				Allowance:  2000000,
				TaxRate:    0.05,
			},
		},
		{
			id:   "EMP002",
			name: "Sinta Lestari",
			payroll: payroll.ContractEmployee{
				MonthlyRate:      9000000,
				PerformanceBonus: 1500000,
			},
		},
		{
			id:   "EMP003",
			name: "Bima Saputra",
			payroll: payroll.Freelancer{
				HourlyRate:  150000,
				HoursWorked: 100,
			},
		},
	}

	for _, employee := range employees {
		if err := hris.RegisterEmployee(employee.id, employee.name, employee.payroll); err != nil {
			return err
		}
	}

	return nil
}
