package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// === 1 ===

const appName = "GoFundamentals"

var globalCounter int = 0

// === 2 ===

type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string {
	return fmt.Sprintf("halo nama saya %s berumur %d tahun", p.Name, p.Age)
}

func (p *Person) HaveBirthday() {
	p.Age++
}

// === 3 ===
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("pembagian oleh nol tidak diperbolehkan")
	}
	return a / b, nil
}

// === 4 ===
func UpdateValue(ptr *int, newValue int) {
	*ptr = newValue
}

// === 5 ===
func ProcessNumbers(nums []int) (sum int, avg float64) {
	if len(nums) == 0 {
		return 0, 0
	}

	for _, v := range nums {
		sum += v
	}

	avg = float64(sum) / float64(len(nums))
	return
}

func CountFruits(fruits []string) map[string]int {
	count := make(map[string]int)
	for _, fruit := range fruits {
		count[fruit]++
	}
	return count
}

// === 6 ===
func PrintWithDelay(msg string, delay time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(delay)
	fmt.Println(msg)
}

// === 7 ===
func SafeDivision(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic terjadi: %v", r)
		}
	}()

	if b == 0 {
		panic("pembagi nol menyebabkan panic")
	}

	result = a / b
	return
}

func fundamentals_lvl12() {
	fmt.Printf("=== %s ===\n\n", appName)

	// === 1 ===
	var x int = 10
	y := "hello"
	globalCounter = 5
	fmt.Printf("x=%d, y=%s, globalCounter=%d\n", x, y, globalCounter)

	// === 2 ===
	arr := [3]int{1, 2, 3}
	slice := []int{4, 5, 6}
	slice = append(slice, 7)
	fmt.Printf("Array: %v, Slice: %v\n", arr, slice)

	// === 3 ===
	fruits := []string{"apel", "pisang", "apel", "jeruk", "pisang", "apel"}
	fruitCount := CountFruits(fruits)
	fmt.Printf("Frekuensi buah: %v\n", fruitCount)

	// === 4 ===
	p := Person{Name: "teddy", Age: 45}
	fmt.Printf(p.Greet())
	p.HaveBirthday()
	fmt.Printf("\nsetelah ulang tahun: %s berumur %d", p.Name, p.Age)

	// === 5 ===
	if res, err := Divide(10, 2); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("\n10 / 2 = %.2f\n", res)
	}

	if _, err := Divide(5, 0); err != nil {
		fmt.Println("Error (diharapkan):", err)
	}

	// === 6 ===
	val := 100
	fmt.Printf("sebelum updatevalue: %d\n", val)
	UpdateValue(&val, 200)
	fmt.Printf("sesudah updatevalue: %d\n", val)

	// === 7 ===
	nums := []int{2, 4, 6, 8}
	sum, avg := ProcessNumbers(nums)
	fmt.Printf("Jumlah: %d, Rata-rata: %.2f\n", sum, avg)

	// === 8 ===
	var wg sync.WaitGroup
	wg.Add(2)
	go PrintWithDelay("goroutine 1 selesai", 200*time.Millisecond, &wg)
	go PrintWithDelay("goroutine 1 selesai", 200*time.Millisecond, &wg)
	wg.Wait()
	fmt.Println("Semua goroutine selesai")

	// === 9 ===
	fmt.Println("\n=== Demonstrasi SafeDivision ===")
	if res, err := SafeDivision(10, 2); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10/2 = %d\n", res)
	}

	if res, err := SafeDivision(5, 0); err != nil {
		fmt.Println("error (panic tertangani):", err)
	} else {
		fmt.Printf("5/0 = %d\n", res)
	}

	// === 10 ===
	fmt.Println("\n=== Loop dan Switch ===")
	for i := 1; i <= 3; i++ {
		switch i {
		case 1:
			fmt.Println("satu")
		case 2:
			fmt.Println("dua")
		default:
			fmt.Println("lainnya")
		}
	}

	fmt.Println("\nProgam selesai")
}
