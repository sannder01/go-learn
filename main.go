package main

import "fmt"

func main() {
	// переменные
	name := "Go"
	year := 2026
	fmt.Println("Привет,", name, "! Сейчас", year, "год")

	// цикл
	for i := 1; i <= 3; i++ {
		fmt.Println("шаг", i)
	}

	// функция
	fmt.Println("2 + 3 =", add(2, 3))
}

func add(a int, b int) int {
	return a + b
}
