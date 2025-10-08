package main

import (
	"errors"
	"fmt"
)

// Определяем ошибки
var (
	ErrOverflow = errors.New("result exceeds maximum allowed size")
)

func ScaleSlice(slice *[]int, scaleFactor uint32) error {
	// Проверка на переполнение
	currentLen := uint32(len(*slice))
	resultLen := currentLen * scaleFactor

	// Проверяем переполнение
	if scaleFactor > 0 && resultLen/scaleFactor != currentLen {
		return ErrOverflow
	}

	// Если коэффициент 0 или 1 - ничего не делаем
	if scaleFactor <= 1 {
		return nil
	}

	// Создаем новый срез с увеличенным размером
	newSlice := make([]int, 0, resultLen)

	// Заполняем новыми элементами
	for i := uint32(0); i < scaleFactor; i++ {
		newSlice = append(newSlice, *slice...)
	}

	// Заменяем исходный срез
	*slice = newSlice

	return nil
}

func main() {
	fmt.Println("Тесты для функции ScaleSlice:")
	fmt.Println("=============================")

	// Тест 1: обычное масштабирование
	slice1 := []int{1, 2, 3}
	err := ScaleSlice(&slice1, 3)
	fmt.Printf("ScaleSlice(&[]int{1, 2, 3}, 3) = %v, slice после: %v, expected: nil\n", err, slice1)

	// Тест 2: масштабирование в 1 раз (граничное условие)
	slice2 := []int{10, 20}
	err = ScaleSlice(&slice2, 1)
	fmt.Printf("ScaleSlice(&[]int{10, 20}, 1) = %v, slice после: %v, expected: nil\n", err, slice2)

	// Тест 3: масштабирование в 0 раз (граничное условие)
	slice3 := []int{5, 6, 7}
	err = ScaleSlice(&slice3, 0)
	fmt.Printf("ScaleSlice(&[]int{5, 6, 7}, 0) = %v, slice после: %v, expected: nil\n", err, slice3)

	// Тест 4: пустой срез
	slice4 := []int{}
	err = ScaleSlice(&slice4, 5)
	fmt.Printf("ScaleSlice(&[]int{}, 5) = %v, slice после: %v, expected: nil\n", err, slice4)

	// Тест 5: большое масштабирование (но без переполнения)
	slice5 := make([]int, 1000)
	for i := range slice5 {
		slice5[i] = i
	}
	err = ScaleSlice(&slice5, 1000)
	fmt.Printf("ScaleSlice(&[]int{1000 элементов}, 1000) = %v, длина после: %d, expected: nil\n", err, len(slice5))

	// Тест 6: переполнение (граничное условие)
	slice6 := make([]int, 1000000)
	err = ScaleSlice(&slice6, 5000)
	expectedErr := ErrOverflow
	fmt.Printf("ScaleSlice(&[]int{1000000 элементов}, 5000) = %v, expected: %v\n", err, expectedErr)

	// Тест 7: масштабирование одного элемента
	slice7 := []int{42}
	err = ScaleSlice(&slice7, 5)
	fmt.Printf("ScaleSlice(&[]int{42}, 5) = %v, slice после: %v, expected: nil\n", err, slice7)

	// Тест 8: проверка сохранения порядка
	slice8 := []int{1, 2, 3}
	err = ScaleSlice(&slice8, 2)
	fmt.Printf("ScaleSlice(&[]int{1, 2, 3}, 2) = %v, slice после: %v, expected: nil\n", err, slice8)
}
