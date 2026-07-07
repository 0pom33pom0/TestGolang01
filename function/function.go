package main

import "fmt"

func hello() {
	fmt.Println("Hello, World")
}

func plus(value1 int, value2 int) int {
	return value1 + value2
}

func plus3values(value1 int, value2 int, value3 int) int {
	return value1 + value2 + value3
}


func main() {
	hello()
	result := plus(5, 3)
	fmt.Println("Result:", result)
	result2 := plus3values(5,5,10)
	fmt.Println("Result2:", result2)
}