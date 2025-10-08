package main

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

var (
	ErrOpenFile = errors.New("Cannot open file")
)

func FindCommonWords(outputFilename string, inputFilenames ...string) error {
	if len(inputFilenames) == 0 {
		return fmt.Errorf("No input files provided")
	}
	// множество слов
	var commonWords map[string]bool

	// обработка каждого файла
	for i, filename := range inputFilenames {
		content, err := os.ReadFile(filename)
		if err != nil {
			return ErrOpenFile
		}
		words := strings.Fields(string(content))

		currentWords := make(map[string]bool)
		for _, word := range words {
			currentWords[word] = true
		}

		if i == 0 {
			commonWords = currentWords
		} else {
			// оставляем только общие слова
			for word := range commonWords {
				if !currentWords[word] {
					delete(commonWords, word)
				}
			}
		}
		if len(commonWords) == 0 {
			break
		}
	}

	var result strings.Builder
	for word := range commonWords {
		result.WriteString(word + "\n")
	}
	err := os.WriteFile(outputFilename, []byte(result.String()), 0644)
	if err != nil {
		return ErrOpenFile
	}
	return nil
}

// Вспомогательная функция для создания тестовых файлов
func createTestFiles() {
	// Файл 1: содержит слова "hello world go programming"
	os.WriteFile("file1.txt", []byte("hello world go programming"), 0644)

	// Файл 2: содержит слова "world programming test data"
	os.WriteFile("file2.txt", []byte("world programming test data"), 0644)

	// Файл 3: содержит слова "go world example programming"
	os.WriteFile("file3.txt", []byte("go world example programming"), 0644)

	// Файл 4: полностью разные слова
	os.WriteFile("file4.txt", []byte("apple banana cherry"), 0644)

	// Файл 5: слова в разном регистре
	os.WriteFile("file5.txt", []byte("Hello WORLD Go"), 0644)

	// Файл 6: больше слов, но есть общие
	os.WriteFile("file6.txt", []byte("world programming computer science algorithm data"), 0644)
}

func main() {
	fmt.Println("Тесты для функции FindCommonWords:")
	fmt.Println("==================================")

	// Создаем тестовые файлы
	createTestFiles()

	// Тест 1: обычный случай с общими словами
	outputFile1 := "result1.txt"
	err := FindCommonWords(outputFile1, "file1.txt", "file2.txt", "file3.txt")
	fmt.Printf("FindCommonWords(\"%s\", \"file1.txt\", \"file2.txt\", \"file3.txt\") = %v, expected: nil\n", outputFile1, err)

	// Тест 2: один файл
	outputFile2 := "result2.txt"
	err = FindCommonWords(outputFile2, "file1.txt")
	fmt.Printf("\nFindCommonWords(\"%s\", \"file1.txt\") = %v, expected: nil\n", outputFile2, err)

	// Тест 3: нет общих слов
	outputFile3 := "result3.txt"
	err = FindCommonWords(outputFile3, "file1.txt", "file4.txt")
	fmt.Printf("\nFindCommonWords(\"%s\", \"file1.txt\", \"file4.txt\") = %v, expected: nil\n", outputFile3, err)

	// Проверяем содержимое
	content3, _ := ioutil.ReadFile(outputFile3)
	fmt.Printf("Содержимое %s: '%s'\n", outputFile3, content3)

	// Тест 4: несуществующий файл
	outputFile4 := "result4.txt"
	err = FindCommonWords(outputFile4, "file1.txt", "nonexistent.txt")
	fmt.Printf("FindCommonWords(\"%s\", \"file1.txt\", \"nonexistent.txt\") = %v, expected: %v\n", outputFile4, err, ErrOpenFile)

	// Тест 5: пустой список файлов
	outputFile5 := "result5.txt"
	err = FindCommonWords(outputFile5)
	fmt.Printf("FindCommonWords(\"%s\") = %v, expected: error (no input files)\n", outputFile5, err)

	// Тест 6: файлы с разным регистром
	outputFile6 := "result6.txt"
	err = FindCommonWords(outputFile6, "file1.txt", "file5.txt")
	fmt.Printf("FindCommonWords(\"%s\", \"file1.txt\", \"file5.txt\") = %v, expected: nil\n", outputFile6, err)
}
