package main

import (
	"fmt"
)

// Класс Абонент телефонной сети
type Subscriber struct {
	phoneNumber int
	lastName    string
	passport    int64
}

// Конструктор абонента
func NewSubscriber(phone int, name string, passport int64) *Subscriber {
	return &Subscriber{
		phoneNumber: phone,
		lastName:    name,
		passport:    passport,
	}
}

// Метод вывода информации об абоненте
func (s *Subscriber) DisplayInfo() {
	fmt.Printf("Телефон: %d, Фамилия: %s, Паспорт: %d\n", 
		s.phoneNumber, s.lastName, s.passport)
}

// Класс Задолженность (наследует Абонент)
type Debt struct {
	Subscriber
	debtAmount float64
}

// Конструктор задолженности
func NewDebt(phone int, name string, passport int64, debt float64) *Debt {
	return &Debt{
		Subscriber: Subscriber{
			phoneNumber: phone,
			lastName:    name,
			passport:    passport,
		},
		debtAmount: debt,
	}
}

// Метод вывода информации о задолженности
func (d *Debt) DisplayInfo() {
	fmt.Printf("Телефон: %d, Фамилия: %s, Паспорт: %d, Долг: %.2f руб.\n",
		d.phoneNumber, d.lastName, d.passport, d.debtAmount)
}

// Метод получения суммы долга
func (d *Debt) GetDebt() float64 {
	return d.debtAmount
}

// Класс для работы с массивом задолженностей
type DebtManager struct {
	debts []*Debt
}

// Конструктор менеджера
func NewDebtManager() *DebtManager {
	return &DebtManager{
		debts: make([]*Debt, 0),
	}
}

// Метод добавления задолженности
func (dm *DebtManager) AddDebt(debt *Debt) {
	dm.debts = append(dm.debts, debt)
}

// Метод поиска абонента с максимальным долгом
func (dm *DebtManager) FindMaxDebt() *Debt {
	if len(dm.debts) == 0 {
		return nil
	}
	
	maxDebt := dm.debts[0]
	for i := 1; i < len(dm.debts); i++ {
		if dm.debts[i].GetDebt() > maxDebt.GetDebt() {
			maxDebt = dm.debts[i]
		}
	}
	return maxDebt
}

// Метод вывода всех задолженностей
func (dm *DebtManager) DisplayAllDebts() {
	fmt.Println("\n=== Все задолженности ===")
	for _, debt := range dm.debts {
		debt.DisplayInfo()
	}
}

// Основной класс программы
func main() {
	// Создание менеджера задолженностей
	debtManager := NewDebtManager()
	
	// Добавление тестовых данных
	debtManager.AddDebt(NewDebt(1234567, "Иванов", 1234567890, 1500.50))
	debtManager.AddDebt(NewDebt(2345678, "Петров", 2345678901, 3200.75))
	debtManager.AddDebt(NewDebt(3456789, "Сидоров", 3456789012, 800.25))
	debtManager.AddDebt(NewDebt(4567890, "Козлов", 4567890123, 4500.00))
	debtManager.AddDebt(NewDebt(5678901, "Смирнов", 5678901234, 1200.30))
	
	// Вывод всех задолженностей
	debtManager.DisplayAllDebts()
	
	// Поиск и вывод абонента с максимальным долгом
	maxDebtSubscriber := debtManager.FindMaxDebt()
	if maxDebtSubscriber != nil {
		fmt.Println("\n=== Абонент с максимальным долгом ===")
		maxDebtSubscriber.DisplayInfo()
	} else {
		fmt.Println("Нет данных о задолженностях")
	}
}