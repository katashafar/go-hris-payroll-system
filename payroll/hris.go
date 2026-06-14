package payroll

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// HRIS menyimpan data karyawan dan kontrak payroll-nya.
type HRIS struct {
	Employees map[string]string
	Payrolls  map[string]PayrollCalculator
}

// EmployeeRecord merepresentasikan gabungan data master dan payroll karyawan.
type EmployeeRecord struct {
	ID      string
	Name    string
	Payroll PayrollCalculator
}

// NewHRIS membuat instance HRIS dengan map yang siap digunakan.
func NewHRIS() *HRIS {
	return &HRIS{
		Employees: make(map[string]string),
		Payrolls:  make(map[string]PayrollCalculator),
	}
}

// RegisterEmployee mendaftarkan karyawan baru beserta kontrak payroll-nya.
func (h *HRIS) RegisterEmployee(id string, name string, payroll PayrollCalculator) error {
	id, name, err := validateEmployeeInput(id, name, payroll)
	if err != nil {
		return err
	}

	h.ensureMaps()

	if _, exists := h.Employees[id]; exists {
		return ErrDuplicateEmployeeID
	}

	h.Employees[id] = name
	h.Payrolls[id] = payroll
	return nil
}

// GetEmployee mengambil data satu karyawan berdasarkan ID.
func (h *HRIS) GetEmployee(id string) (EmployeeRecord, error) {
	h.ensureMaps()

	id = strings.TrimSpace(id)
	name, exists := h.Employees[id]
	if !exists {
		return EmployeeRecord{}, ErrEmployeeNotFound
	}

	payroll, exists := h.Payrolls[id]
	if !exists || isNilPayroll(payroll) {
		return EmployeeRecord{}, ErrEmployeeNotFound
	}

	return EmployeeRecord{
		ID:      id,
		Name:    name,
		Payroll: payroll,
	}, nil
}

// ListEmployees mengembalikan daftar karyawan aktif secara terurut berdasarkan ID.
func (h *HRIS) ListEmployees() []EmployeeRecord {
	h.ensureMaps()

	records := make([]EmployeeRecord, 0, len(h.Employees))
	for _, id := range h.sortedEmployeeIDs() {
		record, err := h.GetEmployee(id)
		if err != nil {
			continue
		}

		records = append(records, record)
	}

	return records
}

// UpdateEmployee memperbarui nama dan kontrak payroll karyawan yang sudah terdaftar.
func (h *HRIS) UpdateEmployee(id string, name string, payroll PayrollCalculator) error {
	id, name, err := validateEmployeeInput(id, name, payroll)
	if err != nil {
		return err
	}

	h.ensureMaps()

	if _, exists := h.Employees[id]; !exists {
		return ErrEmployeeNotFound
	}

	h.Employees[id] = name
	h.Payrolls[id] = payroll
	return nil
}

// DeleteEmployee menghapus data karyawan dari master dan payroll.
func (h *HRIS) DeleteEmployee(id string) error {
	h.ensureMaps()

	id = strings.TrimSpace(id)
	if _, exists := h.Employees[id]; !exists {
		return ErrEmployeeNotFound
	}

	delete(h.Employees, id)
	delete(h.Payrolls, id)
	return nil
}

// CalculateTotalPayout menghitung total anggaran payroll seluruh karyawan aktif.
func (h *HRIS) CalculateTotalPayout() float64 {
	total := 0.0

	for employeeID, payroll := range h.Payrolls {
		if _, exists := h.Employees[employeeID]; !exists {
			continue
		}

		salary, err := payroll.CalculateSalary()
		if err != nil {
			continue
		}

		total += salary
	}

	return total
}

// PrintPayrollReport mencetak laporan payroll rinci untuk seluruh karyawan aktif.
func (h *HRIS) PrintPayrollReport() {
	fmt.Println("=== Laporan Payroll Karyawan ===")

	if len(h.Payrolls) == 0 {
		fmt.Println("Belum ada data karyawan.")
		return
	}

	for _, id := range h.sortedEmployeeIDs() {
		name, exists := h.Employees[id]
		if !exists {
			continue
		}

		payroll := h.Payrolls[id]
		salary, err := payroll.CalculateSalary()

		fmt.Println("----------------------------------------")
		fmt.Printf("ID Karyawan   : %s\n", id)
		fmt.Printf("Nama          : %s\n", name)
		fmt.Printf("Tipe          : %s\n", payroll.GetEmployeeType())

		if err != nil {
			fmt.Printf("Status        : gagal menghitung gaji (%v)\n", err)
			continue
		}

		h.printPayrollDetails(payroll)
		fmt.Printf("Gaji Bersih   : %s\n", FormatRupiah(salary))
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("Total Anggaran Gaji: %s\n", FormatRupiah(h.CalculateTotalPayout()))
}

func (h *HRIS) ensureMaps() {
	if h.Employees == nil {
		h.Employees = make(map[string]string)
	}

	if h.Payrolls == nil {
		h.Payrolls = make(map[string]PayrollCalculator)
	}
}

func (h *HRIS) printPayrollDetails(payroll PayrollCalculator) {
	switch employee := payroll.(type) {
	case FullTimeEmployee:
		printFullTimeDetails(employee)
	case *FullTimeEmployee:
		printFullTimeDetails(*employee)
	case ContractEmployee:
		printContractDetails(employee)
	case *ContractEmployee:
		printContractDetails(*employee)
	case Freelancer:
		printFreelancerDetails(employee)
	case *Freelancer:
		printFreelancerDetails(*employee)
	default:
		fmt.Println("Detail        : tipe payroll tidak dikenali")
	}
}

func printFullTimeDetails(employee FullTimeEmployee) {
	fmt.Printf("Gaji Pokok    : %s\n", FormatRupiah(employee.BaseSalary))
	fmt.Printf("Tunjangan     : %s\n", FormatRupiah(employee.Allowance))
	fmt.Printf("Pajak         : %.2f%%\n", employee.TaxRate*100)
}

func printContractDetails(employee ContractEmployee) {
	fmt.Printf("Rate Bulanan  : %s\n", FormatRupiah(employee.MonthlyRate))
	fmt.Printf("Bonus Kinerja : %s\n", FormatRupiah(employee.PerformanceBonus))
}

func printFreelancerDetails(employee Freelancer) {
	fmt.Printf("Rate per Jam  : %s\n", FormatRupiah(employee.HourlyRate))
	fmt.Printf("Jam Kerja     : %d jam\n", employee.HoursWorked)
}

func validateEmployeeInput(id string, name string, payroll PayrollCalculator) (string, string, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)

	if id == "" {
		return "", "", ErrEmptyEmployeeID
	}

	if name == "" {
		return "", "", ErrEmptyEmployeeName
	}

	if isNilPayroll(payroll) {
		return "", "", ErrNilPayroll
	}

	if _, err := payroll.CalculateSalary(); err != nil {
		return "", "", err
	}

	return id, name, nil
}

func (h *HRIS) sortedEmployeeIDs() []string {
	h.ensureMaps()

	ids := make([]string, 0, len(h.Employees))
	for employeeID := range h.Employees {
		if _, exists := h.Payrolls[employeeID]; !exists {
			continue
		}

		ids = append(ids, employeeID)
	}

	sort.Strings(ids)
	return ids
}

func FormatRupiah(amount float64) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = math.Abs(amount)
	}

	rounded := math.Round(amount*100) / 100
	integerPart := int64(rounded)
	fractionalPart := int(math.Round((rounded - float64(integerPart)) * 100))

	if fractionalPart == 100 {
		integerPart++
		fractionalPart = 0
	}

	integerString := strconv.FormatInt(integerPart, 10)
	if len(integerString) <= 3 {
		return fmt.Sprintf("%sRp%s,%02d", sign, integerString, fractionalPart)
	}

	var builder strings.Builder
	prefixLength := len(integerString) % 3
	if prefixLength == 0 {
		prefixLength = 3
	}

	builder.WriteString(integerString[:prefixLength])
	for i := prefixLength; i < len(integerString); i += 3 {
		builder.WriteByte('.')
		builder.WriteString(integerString[i : i+3])
	}

	return fmt.Sprintf("%sRp%s,%02d", sign, builder.String(), fractionalPart)
}
