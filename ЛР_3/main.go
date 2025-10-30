package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Функция проверки строгого чередования в столбце
func isAlternating(matrix [][]int, col int, n int) bool {
	for i := 1; i < n; i++ {
		if matrix[i][col] == matrix[i-1][col] {
			return false
		}
	}
	return true
}

func main() {
	var n, m int

	fmt.Print("Введите количество строк (N): ")
	fmt.Scan(&n)
	fmt.Print("Введите количество столбцов (M): ")
	fmt.Scan(&m)

	// Инициализация генератора случайных чисел
	rand.Seed(time.Now().UnixNano())

	// Создание и заполнение матрицы случайными 0 и 1
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, m)
		for j := range matrix[i] {
			matrix[i][j] = rand.Intn(2)
		}
	}

	// Вывод исходной матрицы 
	fmt.Println("\nИсходный массив:")
	for _, row := range matrix {
		for _, val := range row {
			fmt.Printf("%d ", val)
		}
		fmt.Println()
	}

	// Проверка чередования в столбцах
	alternatingColumns := []int{}
	for j := 0; j < m; j++ {
		if isAlternating(matrix, j, n) {
			alternatingColumns = append(alternatingColumns, j+1) // +1 для человекочитаемого вывода
		}
	}

	// Вывод результата
	if len(alternatingColumns) > 0 {
		fmt.Print("\nСтолбцы с чередованием нулей и единиц: ")
		for _, col := range alternatingColumns {
			fmt.Printf("%d ", col)
		}
		fmt.Println()
	} else {
		fmt.Println("\nНет столбцов с чередованием нулей и единиц.")
	}
}
