package main

import (
	"fmt"
)

// Класс Точка
type Point struct {
	x float64
	y float64
}

// Конструктор точки
func NewPoint(x, y float64) *Point {
	return &Point{x: x, y: y}
}

// Метод вывода координат точки
func (p *Point) Show() {
	fmt.Printf("Точка (%.2f:%.2f)\n", p.x, p.y)
}

// Класс Квадрат
type Square struct {
	Point  // встраивание вместо наследования
	side   float64
}

// Конструктор квадрата
func NewSquare(x, y, side float64) *Square {
	return &Square{
		Point: Point{x: x, y: y},
		side:  side,
	}
}

// Метод изменения размера стороны
func (s *Square) ChangeSize(dr float64) {
	s.side += dr
}

// Метод вычисления площади
func (s *Square) CalculateArea() float64 {
	return s.side * s.side
}

// Метод вывода информации о квадрате
func (s *Square) Show() {
	fmt.Printf("Квадрат: угол(%.2f:%.2f), сторона=%.2f, площадь=%.2f\n", 
		s.x, s.y, s.side, s.CalculateArea())
}

// Основной класс программы
func main() {
	var square *Square
	var x, y, side, dr float64
	var choice int
	
	for {
		fmt.Println("\n=== Меню работы с квадратом ===")
		fmt.Println("1. Создать квадрат")
		fmt.Println("2. Изменить размер стороны")
		fmt.Println("3. Показать информацию")
		fmt.Println("4. Выход")
		fmt.Print("Выберите действие: ")
		fmt.Scan(&choice)
		
		switch choice {
		case 1:
			fmt.Print("Введите координату X левого верхнего угла: ")
			fmt.Scan(&x)
			fmt.Print("Введите координату Y левого верхнего угла: ")
			fmt.Scan(&y)
			fmt.Print("Введите длину стороны квадрата: ")
			fmt.Scan(&side)
			
			square = NewSquare(x, y, side)
			fmt.Println("Квадрат создан!")
			square.Show()
			
		case 2:
			if square == nil {
				fmt.Println("Сначала создайте квадрат!")
				break
			}
			fmt.Print("Введите величину изменения стороны DR: ")
			fmt.Scan(&dr)
			
			oldArea := square.CalculateArea()
			square.ChangeSize(dr)
			newArea := square.CalculateArea()
			
			fmt.Printf("Размер стороны изменен на %.2f\n", dr)
			fmt.Printf("Площадь до изменения: %.2f\n", oldArea)
			fmt.Printf("Площадь после изменения: %.2f\n", newArea)
			square.Show()
			
		case 3:
			if square == nil {
				fmt.Println("Сначала создайте квадрат!")
				break
			}
			square.Show()
			
		case 4:
			fmt.Println("Выход из программы...")
			return
			
		default:
			fmt.Println("Неверный выбор!")
		}
	}
}