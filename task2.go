package main

import "fmt"

// константа — значение нельзя изменить
const MaxLoanDays = 30

func main() {
	// 1. блок var с явными типами
	var (
		title  string = "The Gopher's Handbook"
		author string = "A. Gopher"
		year   int    = 2026
	)

	// 2. короткое объявление := (типы Go выводит сам: int, float64, bool)
	pages := 352
	price := 7490.50
	available := true

	// 3. без значений — получают нулевые значения: "" и 0
	var borrower string
	var copies int

	// 4. время чтения: 40 страниц в час
	readingHours := float64(pages) / 40 // 8.8 (без float64 было бы 8)
	fullHours := int(readingHours)      // 8, int() отбрасывает дробную часть

	// 5. вывод через Printf
	fmt.Println("=== Book card ===")
	fmt.Printf("Title:     %s\n", title)
	fmt.Printf("Author:    %s\n", author)
	fmt.Printf("Year:      %d\n", year)
	fmt.Printf("Pages:     %d\n", pages)
	fmt.Printf("Price:     %.2f KZT\n", price)
	fmt.Printf("Available: %t\n", available)
	fmt.Printf("Borrower:  %q\n", borrower)
	fmt.Printf("Copies:    %d\n", copies)
	fmt.Printf("Max loan:  %d days\n", MaxLoanDays)
	fmt.Printf("Reading time: %.1f h (%d full hours)\n", readingHours, fullHours)
	fmt.Printf("Types: %T %T %T %T\n", title, pages, price, available)
}
