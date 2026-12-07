package main

import "fmt"

const MaxLoanDays = 30

// validateLoanPeriod возвращает ДВА значения: верно ли (bool) и пояснение (string)
func validateLoanPeriod(days int) (bool, string) {
	// switch без условия — это как цепочка if / else if
	switch {
	case days < 0:
		return false, "a loan period cannot be negative"
	case days == 0:
		return false, "a loan must last at least 1 day"
	case days > MaxLoanDays:
		return false, fmt.Sprintf("the maximum is %d days", MaxLoanDays)
	default:
		return true, "ok"
	}
}

func report(days int) {
	// if с инициализацией: сначала получаем ok и reason, потом проверяем ok.
	// Эти переменные живут только внутри этого if / else.
	if ok, reason := validateLoanPeriod(days); ok {
		fmt.Printf("%2d days: VALID\n", days)
	} else {
		fmt.Printf("%2d days: INVALID (%s)\n", days, reason)
	}
}

func main() {
	for _, d := range []int{14, 1, 30, 0, -5, 45} {
		report(d)
	}
}
