package payroll

import (
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

func TestSalaryCalculation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		payroll PayrollCalculator
		want    float64
	}{
		{
			name: "full time",
			payroll: FullTimeEmployee{
				BaseSalary: 10000000,
				Allowance:  2000000,
				TaxRate:    0.05,
			},
			want: 11400000,
		},
		{
			name: "contract",
			payroll: ContractEmployee{
				MonthlyRate:      8000000,
				PerformanceBonus: 1500000,
			},
			want: 9500000,
		},
		{
			name: "freelance",
			payroll: Freelancer{
				HourlyRate:  200000,
				HoursWorked: 80,
			},
			want: 16000000,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := testCase.payroll.CalculateSalary()
			if err != nil {
				t.Fatalf("CalculateSalary() returned error: %v", err)
			}

			assertFloatEqual(t, got, testCase.want)
		})
	}
}

func TestRegisterEmployeeValidation(t *testing.T) {
	t.Parallel()

	t.Run("duplicate id", func(t *testing.T) {
		t.Parallel()

		hris := NewHRIS()
		payroll := ContractEmployee{MonthlyRate: 7000000, PerformanceBonus: 500000}

		if err := hris.RegisterEmployee("EMP001", "Rina", payroll); err != nil {
			t.Fatalf("RegisterEmployee() unexpected error: %v", err)
		}

		err := hris.RegisterEmployee("EMP001", "Budi", payroll)
		if !errors.Is(err, ErrDuplicateEmployeeID) {
			t.Fatalf("expected ErrDuplicateEmployeeID, got %v", err)
		}
	})

	t.Run("empty name", func(t *testing.T) {
		t.Parallel()

		hris := NewHRIS()
		err := hris.RegisterEmployee("EMP002", "   ", ContractEmployee{MonthlyRate: 7000000})
		if !errors.Is(err, ErrEmptyEmployeeName) {
			t.Fatalf("expected ErrEmptyEmployeeName, got %v", err)
		}
	})

	t.Run("negative financial value", func(t *testing.T) {
		t.Parallel()

		hris := NewHRIS()
		err := hris.RegisterEmployee("EMP003", "Dina", FullTimeEmployee{
			BaseSalary: -1,
			Allowance:  500000,
			TaxRate:    0.05,
		})
		if !errors.Is(err, ErrNegativeValue) {
			t.Fatalf("expected ErrNegativeValue, got %v", err)
		}
	})
}

func TestCalculateTotalPayout(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()

	employees := []struct {
		id      string
		name    string
		payroll PayrollCalculator
	}{
		{
			id:   "EMP001",
			name: "Andi",
			payroll: FullTimeEmployee{
				BaseSalary: 10000000,
				Allowance:  1000000,
				TaxRate:    0.10,
			},
		},
		{
			id:   "EMP002",
			name: "Sari",
			payroll: ContractEmployee{
				MonthlyRate:      7000000,
				PerformanceBonus: 750000,
			},
		},
		{
			id:   "EMP003",
			name: "Bayu",
			payroll: Freelancer{
				HourlyRate:  125000,
				HoursWorked: 60,
			},
		},
	}

	for _, employee := range employees {
		if err := hris.RegisterEmployee(employee.id, employee.name, employee.payroll); err != nil {
			t.Fatalf("RegisterEmployee() unexpected error: %v", err)
		}
	}

	want := 9900000.0 + 7750000.0 + 7500000.0
	got := hris.CalculateTotalPayout()

	assertFloatEqual(t, got, want)
}

func TestGetEmployee(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()
	expectedPayroll := FullTimeEmployee{
		BaseSalary: 8000000,
		Allowance:  1000000,
		TaxRate:    0.05,
	}

	if err := hris.RegisterEmployee("EMP005", "Nadia", expectedPayroll); err != nil {
		t.Fatalf("RegisterEmployee() unexpected error: %v", err)
	}

	record, err := hris.GetEmployee("EMP005")
	if err != nil {
		t.Fatalf("GetEmployee() unexpected error: %v", err)
	}

	if record.ID != "EMP005" {
		t.Fatalf("record.ID = %q, want %q", record.ID, "EMP005")
	}

	if record.Name != "Nadia" {
		t.Fatalf("record.Name = %q, want %q", record.Name, "Nadia")
	}

	if record.Payroll.GetEmployeeType() != "FullTime" {
		t.Fatalf("record.Payroll.GetEmployeeType() = %q, want %q", record.Payroll.GetEmployeeType(), "FullTime")
	}
}

func TestListEmployeesSorted(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()

	employees := []struct {
		id      string
		name    string
		payroll PayrollCalculator
	}{
		{
			id:      "EMP003",
			name:    "Citra",
			payroll: ContractEmployee{MonthlyRate: 5000000},
		},
		{
			id:      "EMP001",
			name:    "Adit",
			payroll: Freelancer{HourlyRate: 100000, HoursWorked: 30},
		},
		{
			id:      "EMP002",
			name:    "Bela",
			payroll: FullTimeEmployee{BaseSalary: 7000000, Allowance: 500000, TaxRate: 0.05},
		},
	}

	for _, employee := range employees {
		if err := hris.RegisterEmployee(employee.id, employee.name, employee.payroll); err != nil {
			t.Fatalf("RegisterEmployee() unexpected error: %v", err)
		}
	}

	records := hris.ListEmployees()
	if len(records) != 3 {
		t.Fatalf("len(records) = %d, want %d", len(records), 3)
	}

	expectedIDs := []string{"EMP001", "EMP002", "EMP003"}
	for index, expectedID := range expectedIDs {
		if records[index].ID != expectedID {
			t.Fatalf("records[%d].ID = %q, want %q", index, records[index].ID, expectedID)
		}
	}
}

func TestUpdateEmployee(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()
	if err := hris.RegisterEmployee("EMP010", "Rafi", ContractEmployee{
		MonthlyRate:      6000000,
		PerformanceBonus: 500000,
	}); err != nil {
		t.Fatalf("RegisterEmployee() unexpected error: %v", err)
	}

	updatedPayroll := Freelancer{
		HourlyRate:  180000,
		HoursWorked: 50,
	}
	if err := hris.UpdateEmployee("EMP010", "Rafi Ahmad", updatedPayroll); err != nil {
		t.Fatalf("UpdateEmployee() unexpected error: %v", err)
	}

	record, err := hris.GetEmployee("EMP010")
	if err != nil {
		t.Fatalf("GetEmployee() unexpected error: %v", err)
	}

	if record.Name != "Rafi Ahmad" {
		t.Fatalf("record.Name = %q, want %q", record.Name, "Rafi Ahmad")
	}

	if record.Payroll.GetEmployeeType() != "Freelance" {
		t.Fatalf("record.Payroll.GetEmployeeType() = %q, want %q", record.Payroll.GetEmployeeType(), "Freelance")
	}

	salary, err := record.Payroll.CalculateSalary()
	if err != nil {
		t.Fatalf("CalculateSalary() unexpected error: %v", err)
	}

	assertFloatEqual(t, salary, 9000000)
}

func TestDeleteEmployee(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()
	if err := hris.RegisterEmployee("EMP011", "Laras", Freelancer{
		HourlyRate:  150000,
		HoursWorked: 20,
	}); err != nil {
		t.Fatalf("RegisterEmployee() unexpected error: %v", err)
	}

	if err := hris.DeleteEmployee("EMP011"); err != nil {
		t.Fatalf("DeleteEmployee() unexpected error: %v", err)
	}

	if _, err := hris.GetEmployee("EMP011"); !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("expected ErrEmployeeNotFound, got %v", err)
	}

	if len(hris.Employees) != 0 || len(hris.Payrolls) != 0 {
		t.Fatalf("employee data was not deleted completely")
	}
}

func TestPrintPayrollReport(t *testing.T) {
	t.Parallel()

	hris := NewHRIS()

	if err := hris.RegisterEmployee("EMP001", "Ayu", FullTimeEmployee{
		BaseSalary: 9000000,
		Allowance:  1000000,
		TaxRate:    0.05,
	}); err != nil {
		t.Fatalf("RegisterEmployee() unexpected error: %v", err)
	}

	if err := hris.RegisterEmployee("EMP002", "Dimas", Freelancer{
		HourlyRate:  175000,
		HoursWorked: 40,
	}); err != nil {
		t.Fatalf("RegisterEmployee() unexpected error: %v", err)
	}

	output := captureStdout(t, hris.PrintPayrollReport)

	for _, expected := range []string{
		"Laporan Payroll Karyawan",
		"Pajak",
		"Jam Kerja",
		"Rp9.000.000,00",
		"Rp1.000.000,00",
		"Rp175.000,00",
		"Rp9.500.000,00",
		"Rp16.500.000,00",
		"Total Anggaran Gaji",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("report output does not contain %q\noutput:\n%s", expected, output)
		}
	}
}

func TestFormatRupiah(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		amount float64
		want   string
	}{
		{
			name:   "whole number",
			amount: 12000000,
			want:   "Rp12.000.000,00",
		},
		{
			name:   "decimal number",
			amount: 1234567.89,
			want:   "Rp1.234.567,89",
		},
		{
			name:   "negative number",
			amount: -50000.5,
			want:   "-Rp50.000,50",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := FormatRupiah(testCase.amount)
			if got != testCase.want {
				t.Fatalf("FormatRupiah(%v) = %q, want %q", testCase.amount, got, testCase.want)
			}
		})
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() failed: %v", err)
	}

	os.Stdout = writer
	defer func() {
		os.Stdout = originalStdout
	}()

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() failed: %v", err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("io.ReadAll() failed: %v", err)
	}

	return string(output)
}

func assertFloatEqual(t *testing.T, got float64, want float64) {
	t.Helper()

	if math.Abs(got-want) > 0.000001 {
		t.Fatalf("got %.2f, want %.2f", got, want)
	}
}
