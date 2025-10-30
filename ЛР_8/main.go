package main

import (
	"fmt"
)

// Базовый класс - Сетевое напряжение
type NetworkVoltage struct {
	U    float64 // напряжение
	Faza int     // количество фаз
}

// Виртуальный метод печати (в Go используем интерфейс)
type ElectricalDevice interface {
	PrintInfo()
	CalculateParameters()
}

// Производный класс 1 - Электроустановка на 220 В
type Device220V struct {
	NetworkVoltage
	Type string  // тип электроустановки
	Wt   float64 // мощность
	R    float64 // сопротивление
	Amp  float64 // потребляемый ток
}

// Конструктор для Device220V
func NewDevice220V(deviceType string, voltage, power float64) *Device220V {
	device := &Device220V{
		NetworkVoltage: NetworkVoltage{U: 220, Faza: 1},
		Type:           deviceType,
		Wt:             power,
	}
	device.CalculateParameters()
	return device
}

// Расчет параметров для Device220V
func (d *Device220V) CalculateParameters() {
	d.Amp = d.Wt / d.U
	d.R = d.U / d.Amp
}

// Метод печати для Device220V
func (d *Device220V) PrintInfo() {
	fmt.Printf("Тип: %s\n", d.Type)
	fmt.Printf("  Напряжение: %.1f В\n", d.U)
	fmt.Printf("  Фазы: %d\n", d.Faza)
	fmt.Printf("  Мощность: %.1f Вт\n", d.Wt)
	fmt.Printf("  Сопротивление: %.2f Ом\n", d.R)
	fmt.Printf("  Потребляемый ток: %.2f А\n", d.Amp)
	fmt.Println("---")
}

// Производный класс 2 - Трехфазная электроустановка на 360 В
type Device360V struct {
	NetworkVoltage
	Type string  // тип электроустановки
	R    float64 // сопротивление
	Amp  float64 // потребляемый ток
	Wt   float64 // мощность
}

// Конструктор для Device360V
func NewDevice360V(deviceType string, resistance float64) *Device360V {
	device := &Device360V{
		NetworkVoltage: NetworkVoltage{U: 360, Faza: 3},
		Type:           deviceType,
		R:              resistance,
	}
	device.CalculateParameters()
	return device
}

// Расчет параметров для Device360V
func (d *Device360V) CalculateParameters() {
	d.Amp = d.U / d.R
	d.Wt = d.Amp * d.U
}

// Метод печати для Device360V
func (d *Device360V) PrintInfo() {
	fmt.Printf("Тип: %s\n", d.Type)
	fmt.Printf("  Напряжение: %.1f В\n", d.U)
	fmt.Printf("  Фазы: %d\n", d.Faza)
	fmt.Printf("  Сопротивление: %.2f Ом\n", d.R)
	fmt.Printf("  Потребляемый ток: %.2f А\n", d.Amp)
	fmt.Printf("  Мощность: %.1f Вт\n", d.Wt)
	fmt.Println("---")
}

func main() {
	var devices []ElectricalDevice
	var count int
	
	fmt.Print("Введите количество электроустановок: ")
	fmt.Scan(&count)
	
	for i := 0; i < count; i++ {
		var choice int
		fmt.Printf("\nЭлектроустановка %d:\n", i+1)
		fmt.Println("1 - Электроустановка на 220В")
		fmt.Println("2 - Трехфазная электроустановка на 360В")
		fmt.Print("Выберите тип: ")
		fmt.Scan(&choice)
		
		switch choice {
		case 1:
			var deviceType string
			var power float64
			
			fmt.Print("Введите тип электроустановки: ")
			fmt.Scan(&deviceType)
			fmt.Print("Введите мощность (Вт): ")
			fmt.Scan(&power)
			
			device := NewDevice220V(deviceType, 220, power)
			devices = append(devices, device)
			
		case 2:
			var deviceType string
			var resistance float64
			
			fmt.Print("Введите тип электроустановки: ")
			fmt.Scan(&deviceType)
			fmt.Print("Введите сопротивление (Ом): ")
			fmt.Scan(&resistance)
			
			device := NewDevice360V(deviceType, resistance)
			devices = append(devices, device)
			
		default:
			fmt.Println("Неверный выбор!")
			i-- // повторить ввод для этого элемента
		}
	}
	
	// Вывод результирующей информации
	fmt.Println("\n=== РЕЗУЛЬТИРУЮЩАЯ ИНФОРМАЦИЯ ===")
	for i, device := range devices {
		fmt.Printf("Электроустановка %d:\n", i+1)
		device.PrintInfo()
	}
}