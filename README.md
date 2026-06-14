# Go HRIS Payroll System

Project ini mengimplementasikan studi kasus backend core untuk:

- registrasi data karyawan ke dalam HRIS berbasis `map`
- operasi CRUD karyawan melalui menu terminal
- perhitungan payroll bulanan bersih berdasarkan tipe karyawan
- rekap total anggaran gaji perusahaan
- pencetakan laporan payroll rinci menggunakan type switch

## Struktur

```text
.
|-- go.mod
|-- cli.go
|-- main.go
|-- payroll
|   |-- hris.go
|   |-- hris_test.go
|   `-- payroll.go
```

## Formula Payroll

- `FullTimeEmployee`: `(BaseSalary + Allowance) * (1.0 - TaxRate)`
- `ContractEmployee`: `MonthlyRate + PerformanceBonus`
- `Freelancer`: `HourlyRate * float64(HoursWorked)`

## Menjalankan Project

```bash
go run .
```

Setelah dijalankan, aplikasi akan menampilkan menu:

- tambah karyawan
- lihat daftar karyawan
- lihat detail karyawan
- ubah karyawan
- hapus karyawan
- cetak laporan payroll
- lihat total anggaran gaji

## Menjalankan Test

```bash
go test ./...
```
