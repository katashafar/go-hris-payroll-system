package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"go-hris-payroll-system/payroll"
)

type CLIApp struct {
	hris   *payroll.HRIS
	reader *bufio.Reader
}

func NewCLIApp(hris *payroll.HRIS) *CLIApp {
	return &CLIApp{
		hris:   hris,
		reader: bufio.NewReader(os.Stdin),
	}
}

func (app *CLIApp) Run() {
	for {
		app.printMenu()
		choice := app.readLine("Pilih menu: ")

		fmt.Println()

		switch choice {
		case "1":
			app.createEmployee()
		case "2":
			app.listEmployees()
		case "3":
			app.showEmployeeDetail()
		case "4":
			app.updateEmployee()
		case "5":
			app.deleteEmployee()
		case "6":
			app.hris.PrintPayrollReport()
		case "7":
			fmt.Printf("Total Anggaran Gaji: %s\n", payroll.FormatRupiah(app.hris.CalculateTotalPayout()))
		case "8":
			app.waitForExit()
			return
		default:
			fmt.Println("Pilihan menu tidak valid.")
		}

		fmt.Println()
	}
}

func (app *CLIApp) printMenu() {
	fmt.Println("=== Sistem HRIS & Payroll ===")
	fmt.Println("1. Tambah karyawan")
	fmt.Println("2. Lihat daftar karyawan")
	fmt.Println("3. Lihat detail karyawan")
	fmt.Println("4. Ubah karyawan")
	fmt.Println("5. Hapus karyawan")
	fmt.Println("6. Cetak laporan payroll")
	fmt.Println("7. Lihat total anggaran gaji")
	fmt.Println("8. Keluar")
}

func (app *CLIApp) createEmployee() {
	fmt.Println("=== Tambah Karyawan ===")

	id := app.readLine("Masukkan ID karyawan: ")
	name := app.readLine("Masukkan nama karyawan: ")
	payrollCalculator, err := app.readPayroll(nil, false)
	if err != nil {
		fmt.Printf("Gagal membaca payroll: %v\n", err)
		return
	}

	if err := app.hris.RegisterEmployee(id, name, payrollCalculator); err != nil {
		fmt.Printf("Gagal menambah karyawan: %v\n", err)
		return
	}

	fmt.Println("Karyawan berhasil ditambahkan.")
}

func (app *CLIApp) listEmployees() {
	fmt.Println("=== Daftar Karyawan ===")

	records := app.hris.ListEmployees()
	if len(records) == 0 {
		fmt.Println("Belum ada data karyawan.")
		return
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNama\tTipe\tGaji Bersih")
	for _, record := range records {
		salary, err := record.Payroll.CalculateSalary()
		if err != nil {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", record.ID, record.Name, record.Payroll.GetEmployeeType(), "invalid")
			continue
		}

		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", record.ID, record.Name, record.Payroll.GetEmployeeType(), payroll.FormatRupiah(salary))
	}

	_ = writer.Flush()
}

func (app *CLIApp) showEmployeeDetail() {
	fmt.Println("=== Detail Karyawan ===")

	id := app.readLine("Masukkan ID karyawan: ")
	record, err := app.hris.GetEmployee(id)
	if err != nil {
		fmt.Printf("Gagal mengambil data karyawan: %v\n", err)
		return
	}

	app.printEmployeeRecord(record)
}

func (app *CLIApp) updateEmployee() {
	fmt.Println("=== Ubah Karyawan ===")

	id := app.readLine("Masukkan ID karyawan yang akan diubah: ")
	record, err := app.hris.GetEmployee(id)
	if err != nil {
		fmt.Printf("Gagal mengambil data karyawan: %v\n", err)
		return
	}

	fmt.Printf("Nama saat ini   : %s\n", record.Name)
	fmt.Printf("Tipe saat ini   : %s\n", record.Payroll.GetEmployeeType())

	name := app.readLine("Masukkan nama baru (kosongkan untuk tetap): ")
	if strings.TrimSpace(name) == "" {
		name = record.Name
	}

	payrollCalculator, err := app.readPayroll(record.Payroll, true)
	if err != nil {
		fmt.Printf("Gagal membaca payroll: %v\n", err)
		return
	}

	if err := app.hris.UpdateEmployee(id, name, payrollCalculator); err != nil {
		fmt.Printf("Gagal mengubah karyawan: %v\n", err)
		return
	}

	fmt.Println("Data karyawan berhasil diubah.")
}

func (app *CLIApp) deleteEmployee() {
	fmt.Println("=== Hapus Karyawan ===")

	id := app.readLine("Masukkan ID karyawan yang akan dihapus: ")
	if err := app.hris.DeleteEmployee(id); err != nil {
		fmt.Printf("Gagal menghapus karyawan: %v\n", err)
		return
	}

	fmt.Println("Karyawan berhasil dihapus.")
}

func (app *CLIApp) printEmployeeRecord(record payroll.EmployeeRecord) {
	salary, err := record.Payroll.CalculateSalary()
	if err != nil {
		fmt.Printf("Gagal menghitung gaji: %v\n", err)
		return
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("ID Karyawan   : %s\n", record.ID)
	fmt.Printf("Nama          : %s\n", record.Name)
	fmt.Printf("Tipe          : %s\n", record.Payroll.GetEmployeeType())

	switch employee := record.Payroll.(type) {
	case payroll.FullTimeEmployee:
		fmt.Printf("Gaji Pokok    : %s\n", payroll.FormatRupiah(employee.BaseSalary))
		fmt.Printf("Tunjangan     : %s\n", payroll.FormatRupiah(employee.Allowance))
		fmt.Printf("Pajak         : %.2f%%\n", employee.TaxRate*100)
	case payroll.ContractEmployee:
		fmt.Printf("Rate Bulanan  : %s\n", payroll.FormatRupiah(employee.MonthlyRate))
		fmt.Printf("Bonus Kinerja : %s\n", payroll.FormatRupiah(employee.PerformanceBonus))
	case payroll.Freelancer:
		fmt.Printf("Rate per Jam  : %s\n", payroll.FormatRupiah(employee.HourlyRate))
		fmt.Printf("Jam Kerja     : %d jam\n", employee.HoursWorked)
	default:
		fmt.Println("Detail        : tipe payroll tidak dikenali")
	}

	fmt.Printf("Gaji Bersih   : %s\n", payroll.FormatRupiah(salary))
	fmt.Println("----------------------------------------")
}

func (app *CLIApp) readPayroll(existing payroll.PayrollCalculator, allowKeep bool) (payroll.PayrollCalculator, error) {
	for {
		fmt.Println("Pilih tipe payroll:")
		fmt.Println("1. FullTime")
		fmt.Println("2. Contract")
		fmt.Println("3. Freelance")
		if allowKeep && existing != nil {
			fmt.Printf("Kosongkan input untuk tetap memakai tipe %s.\n", existing.GetEmployeeType())
		}

		choice := app.readLine("Masukkan pilihan tipe payroll: ")
		if allowKeep && strings.TrimSpace(choice) == "" && existing != nil {
			return existing, nil
		}

		switch choice {
		case "1":
			return app.readFullTimeEmployee()
		case "2":
			return app.readContractEmployee()
		case "3":
			return app.readFreelancer()
		default:
			fmt.Println("Pilihan tipe payroll tidak valid.")
		}
	}
}

func (app *CLIApp) readFullTimeEmployee() (payroll.PayrollCalculator, error) {
	baseSalary, err := app.readMoney("Masukkan gaji pokok: ")
	if err != nil {
		return nil, err
	}

	allowance, err := app.readMoney("Masukkan tunjangan: ")
	if err != nil {
		return nil, err
	}

	taxRate, err := app.readRate("Masukkan tax rate (contoh 0.05 atau 0,05): ")
	if err != nil {
		return nil, err
	}

	return payroll.FullTimeEmployee{
		BaseSalary: baseSalary,
		Allowance:  allowance,
		TaxRate:    taxRate,
	}, nil
}

func (app *CLIApp) readContractEmployee() (payroll.PayrollCalculator, error) {
	monthlyRate, err := app.readMoney("Masukkan rate bulanan: ")
	if err != nil {
		return nil, err
	}

	performanceBonus, err := app.readMoney("Masukkan bonus kinerja: ")
	if err != nil {
		return nil, err
	}

	return payroll.ContractEmployee{
		MonthlyRate:      monthlyRate,
		PerformanceBonus: performanceBonus,
	}, nil
}

func (app *CLIApp) readFreelancer() (payroll.PayrollCalculator, error) {
	hourlyRate, err := app.readMoney("Masukkan rate per jam: ")
	if err != nil {
		return nil, err
	}

	hoursWorked, err := app.readInt("Masukkan jumlah jam kerja: ")
	if err != nil {
		return nil, err
	}

	return payroll.Freelancer{
		HourlyRate:  hourlyRate,
		HoursWorked: hoursWorked,
	}, nil
}

func (app *CLIApp) readMoney(prompt string) (float64, error) {
	for {
		input := app.readLine(prompt)
		amount, err := parseMoneyInput(input)
		if err == nil {
			return amount, nil
		}

		fmt.Printf("Input nominal tidak valid: %v\n", err)
	}
}

func (app *CLIApp) readRate(prompt string) (float64, error) {
	for {
		input := strings.TrimSpace(app.readLine(prompt))
		if input == "" {
			fmt.Println("Tax rate tidak boleh kosong.")
			continue
		}

		normalized := strings.ReplaceAll(input, ",", ".")
		rate, err := strconv.ParseFloat(normalized, 64)
		if err == nil {
			return rate, nil
		}

		fmt.Printf("Input tax rate tidak valid: %v\n", err)
	}
}

func (app *CLIApp) readInt(prompt string) (int, error) {
	for {
		input := strings.TrimSpace(app.readLine(prompt))
		if input == "" {
			fmt.Println("Input angka tidak boleh kosong.")
			continue
		}

		value, err := strconv.Atoi(input)
		if err == nil {
			return value, nil
		}

		fmt.Printf("Input angka tidak valid: %v\n", err)
	}
}

func (app *CLIApp) readLine(prompt string) string {
	fmt.Print(prompt)
	input, err := app.reader.ReadString('\n')
	if err != nil {
		return strings.TrimSpace(input)
	}

	return strings.TrimSpace(input)
}

func (app *CLIApp) waitForExit() {
	fmt.Print("\nTekan Enter untuk keluar...")
	_, _ = app.reader.ReadString('\n')
}

func parseMoneyInput(input string) (float64, error) {
	normalized := strings.TrimSpace(input)
	if normalized == "" {
		return 0, fmt.Errorf("nominal tidak boleh kosong")
	}

	replacer := strings.NewReplacer("Rp", "", "rp", "", " ", "")
	normalized = replacer.Replace(normalized)

	switch {
	case strings.Count(normalized, ",") > 1:
		return 0, fmt.Errorf("terlalu banyak tanda koma")
	case strings.Count(normalized, ",") == 1:
		normalized = strings.ReplaceAll(normalized, ".", "")
		normalized = strings.ReplaceAll(normalized, ",", ".")
	case strings.Count(normalized, ".") > 1:
		normalized = strings.ReplaceAll(normalized, ".", "")
	case strings.Count(normalized, ".") == 1:
		parts := strings.Split(normalized, ".")
		if len(parts) != 2 {
			return 0, fmt.Errorf("format nominal tidak valid")
		}

		if len(parts[1]) == 3 && isDigits(parts[0]) && isDigits(parts[1]) {
			normalized = parts[0] + parts[1]
		}
	}

	amount, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, err
	}

	return amount, nil
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}

	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
