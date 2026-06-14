package payroll

import (
	"errors"
	"reflect"
)

var (
	ErrDuplicateEmployeeID = errors.New("karyawan dengan ID tersebut sudah terdaftar")
	ErrEmployeeNotFound    = errors.New("karyawan dengan ID tersebut tidak ditemukan")
	ErrEmptyEmployeeName   = errors.New("nama karyawan tidak boleh kosong")
	ErrEmptyEmployeeID     = errors.New("id karyawan tidak boleh kosong")
	ErrNilPayroll          = errors.New("data payroll tidak boleh nil")
	ErrNegativeValue       = errors.New("nilai keuangan tidak boleh negatif")
	ErrInvalidHoursWorked  = errors.New("jam kerja tidak boleh negatif")
	ErrInvalidTaxRate      = errors.New("tax rate harus berada di antara 0 dan 1")
)

// PayrollCalculator mendefinisikan kontrak perhitungan payroll karyawan.
type PayrollCalculator interface {
	CalculateSalary() (float64, error)
	GetEmployeeType() string
}

// FullTimeEmployee merepresentasikan payroll karyawan tetap.
type FullTimeEmployee struct {
	BaseSalary float64
	Allowance  float64
	TaxRate    float64
}

func (e FullTimeEmployee) CalculateSalary() (float64, error) {
	if e.BaseSalary < 0 || e.Allowance < 0 {
		return 0, ErrNegativeValue
	}

	if e.TaxRate < 0 || e.TaxRate > 1 {
		return 0, ErrInvalidTaxRate
	}

	grossSalary := e.BaseSalary + e.Allowance
	return grossSalary * (1 - e.TaxRate), nil
}

func (e FullTimeEmployee) GetEmployeeType() string {
	return "FullTime"
}

// ContractEmployee merepresentasikan payroll karyawan kontrak.
type ContractEmployee struct {
	MonthlyRate      float64
	PerformanceBonus float64
}

func (e ContractEmployee) CalculateSalary() (float64, error) {
	if e.MonthlyRate < 0 || e.PerformanceBonus < 0 {
		return 0, ErrNegativeValue
	}

	return e.MonthlyRate + e.PerformanceBonus, nil
}

func (e ContractEmployee) GetEmployeeType() string {
	return "Contract"
}

// Freelancer merepresentasikan payroll pekerja lepas.
type Freelancer struct {
	HourlyRate  float64
	HoursWorked int
}

func (e Freelancer) CalculateSalary() (float64, error) {
	if e.HourlyRate < 0 {
		return 0, ErrNegativeValue
	}

	if e.HoursWorked < 0 {
		return 0, ErrInvalidHoursWorked
	}

	return e.HourlyRate * float64(e.HoursWorked), nil
}

func (e Freelancer) GetEmployeeType() string {
	return "Freelance"
}

func isNilPayroll(payroll PayrollCalculator) bool {
	if payroll == nil {
		return true
	}

	value := reflect.ValueOf(payroll)
	return value.Kind() == reflect.Ptr && value.IsNil()
}
