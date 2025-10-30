package main

import "fmt"

func main() {
    var A, B int
    
    fmt.Print("Введите начало диапазона A: ")
    fmt.Scan(&A)
    fmt.Print("Введите конец диапазона B: ")
    fmt.Scan(&B)
    
    found := false
    
    fmt.Printf("\nНатуральные шестизначные числа из диапазона [%d, %d],\n", A, B)
    fmt.Println("у которых сумма трех старших цифр равна сумме трех младших:")
    fmt.Println("--------------------------------------------------------")
    
    for num := A; num <= B; num++ {
        if num >= 100000 && num <= 999999 {
            digit1 := num / 100000       
            digit2 := (num / 10000) % 10 
            digit3 := (num / 1000) % 10  
            digit4 := (num / 100) % 10   
            digit5 := (num / 10) % 10    
            digit6 := num % 10           
            
            sumHigh := digit1 + digit2 + digit3
            sumLow := digit4 + digit5 + digit6
            
            if sumHigh == sumLow {
                fmt.Printf("%d (суммы: %d = %d)\n", num, sumHigh, sumLow)
                found = true
            }
        }
    }
    
    if !found {
        fmt.Println("Требуемых чисел нет")
    }
}