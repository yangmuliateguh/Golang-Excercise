package main

import "fmt"

func fundamentals_lvl1() {
	// 1. Hello World
	fmt.Println("Hello, World")

	// 2. Variabel dengan tipe eksplisit
	var nama string = "Budi"
	var umur int = 17
	var tinggiMeter float64 = 1.75
	var isStudent bool = true

	// 3. Variabel tanpa tipe (type inference)
	var alamat = "jakarta"
	sekolah := "SMA Negeri 1"

	// 4. Print dengan format
	fmt.Println("=== data diri ===")
	fmt.Println("Nama: ", nama)
	fmt.Println("Umur: ", umur)
	fmt.Println("Tinggi: ", tinggiMeter, " Meter")
	fmt.Println("Pelajar: ", isStudent)
	fmt.Println("Alamat: ", alamat)
	fmt.Println("Sekolah: ", sekolah)

	// 5. Print dengan printf (format string)
	fmt.Printf("\n=== Format Lain ===\n")
	fmt.Printf("Nama: %s, umur: %d tahun\n", nama, umur)
	fmt.Printf("Tinggi: %.2fm\n", tinggiMeter)

	// 6. Konstanta
	const pi = 3.14
	const appVersion = "1.0"
	fmt.Printf("Pi: %.2f, versi App: %s\n", pi, appVersion)

	// 7. Multiple variabel
	var x, y, z int = 1, 2, 3
	a, b := "halo", "dunia"
	fmt.Println("multiple vars: ", x, y, z, a, b)

	// 8. Zero values (nilai default)
	var defaultInt int
	var defaultString string
	var defaultBool bool
	fmt.Println("=== zero values ===")
	fmt.Printf("int: %d, string: %s, bool: %t\n", defaultInt, defaultString, defaultBool)

	// 9. Input sederhana dari user (opsional - jika ingin interaktif)
	fmt.Println("\n=== input sederhana ===")
	var inputNama string
	fmt.Print("Masukan nama Anda: ")
	fmt.Scanln(&inputNama)
	fmt.Println("Halo ", inputNama, "Selamat belajar cokk!")

}
