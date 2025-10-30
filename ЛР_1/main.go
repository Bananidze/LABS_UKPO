package main

import "fmt"

func ReverseString(str string) string {
	runes := []rune(str)
	for i, 	j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	var input string
	
	fmt.Print("Введите строку для переворачивания: ")
	fmt.Scan(&input)
	
	reversed := ReverseString(input)
	fmt.Printf("Перевернутая строка: %s\n", reversed)
}

// package main

// import "fmt"

// func reverse(s string) string {
// 	runes := []rune(s)
// 	i, j := 0, len(runes)-1
// 	for i < j {
// 		runes[i], runes[j] = runes[j], runes[i]
// 		i++
// 		j--
// 	}
// 	return string(runes)
// }

// func main() {
// 	var input string

// 	fmt.Print("Введите строку для переворачивания: ")
// 	fmt.Scan(&input)

// 	reverseStr := reverse(input)

// 	fmt.Printf("Перевернутая строка: %s\n", reverseStr)
// }
