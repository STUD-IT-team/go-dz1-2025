package main

import (
	"errors"
	"strconv"
	"fmt"
)

var (
	ErrNegNumbers = errors.New("negative numbers are not allowed")
	ErrEmptyNumbers  = errors.New("resulting number is empty")
)

func FilterCommonDigits(a, b int) (int, int, error) {
	if a < 0 || b < 0 {
        return 0, 0, ErrNegNumbers
    }
	// преобразование в строку
	strA := strconv.Itoa(a)
	strB := strconv.Itoa(b)

	// пустое множество цифр для каждого числа
	digitsA := make(map[rune]bool)
	digitsB	:= make(map[rune]bool)

	// заполнение массива числами
	for _, digit := range strA {
		digitsA[digit] = true
	}

	for _, digit := range strB {
		digitsB[digit] = true
	}

	var resultA string
	for _, digit := range strA {
		if !digitsB[digit] {
			resultA += string(digit)
		}
	}

	var resultB string
	for _, digit := range strB {
		if !digitsA[digit] {
			resultB += string(digit)
		}
	}
	
	if resultA == "" || resultB == "" {
		return 0, 0, ErrEmptyNumbers
	}
	
	newA, _ := strconv.Atoi(resultA) // _ - игнорирование ошибки
	newB, _ := strconv.Atoi(resultB)

	return newA, newB, nil
}

func main() {
    fmt.Println("Тесты для функции FilterCommonDigits:")
    fmt.Println("=====================================")

    // Пример вызова 1: обычный случай
    a, b, err := FilterCommonDigits(12345, 56789)
    fmt.Printf("FilterCommonDigits(12345, 56789) = (%d, %d, %v), expected: (1234, 6789, nil)\n", a, b, err)

    // Пример вызова 2: частичное пересечение цифр
    a, b, err = FilterCommonDigits(13579, 24680)
    fmt.Printf("FilterCommonDigits(13579, 24680) = (%d, %d, %v), expected: (13579, 24680, nil)\n", a, b, err)

    // Пример вызова 3: полное пересечение (граничное условие)
    a, b, err = FilterCommonDigits(123, 123)
    fmt.Printf("FilterCommonDigits(123, 123) = (%d, %d, %v), expected: (0, 0, %v)\n", a, b, err, ErrEmptyNumbers)

    // Пример вызова 4: одно число становится пустым
    a, b, err = FilterCommonDigits(111, 222)
    fmt.Printf("FilterCommonDigits(111, 222) = (%d, %d, %v), expected: (111, 222, nil)\n", a, b, err)

    // Пример вызова 5: отрицательные числа (граничное условие)
    a, b, err = FilterCommonDigits(-123, 456)
    fmt.Printf("FilterCommonDigits(-123, 456) = (%d, %d, %v), expected: (0, 0, %v)\n", a, b, err, ErrNegNumbers)

    // Пример вызова 6: оба отрицательных
    a, b, err = FilterCommonDigits(-100, -200)
    fmt.Printf("FilterCommonDigits(-100, -200) = (%d, %d, %v), expected: (0, 0, %v)\n", a, b, err, ErrNegNumbers)

    // Пример вызова 7: числа с нулями
    a, b, err = FilterCommonDigits(10203, 40506)
    fmt.Printf("FilterCommonDigits(10203, 40506) = (%d, %d, %v), expected: (123, 456, nil)\n", a, b, err)

    // Пример вызова 8: большие числа
    a, b, err = FilterCommonDigits(987654321, 123456789)
    fmt.Printf("FilterCommonDigits(987654321, 123456789) = (%d, %d, %v), expected: (0, 0, %v)\n", a, b, err, ErrEmptyNumbers)

    // Пример вызова 9: разные длины чисел
    a, b, err  = FilterCommonDigits(123, 456789)
    fmt.Printf("FilterCommonDigits(123, 456789) = (%d, %d, %v), expected: (123, 456789, nil)\n", a, b, err)

    // Пример вызова 10: одно число становится короче
    a, b, err = FilterCommonDigits(112233, 445566)
    fmt.Printf("FilterCommonDigits(112233, 445566) = (%d, %d, %v), expected: (112233, 445566, nil)\n", a, b, err)

}