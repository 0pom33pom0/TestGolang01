package main

import "fmt"

var num1,num2 int = 100, 200
var s = "Golang"
func main() {
	numf := 11.05
	fmt.Println("Hello,Wo ld")
	fmt.Println(num1)
	fmt.Println(num2)
	fmt.Println(num1+num2)
	fmt.Println(numf + float64(num1))

	fmt.Println(s)
	fmt.Println("Hello,"+s)
	fmt.Println("My money =",num1+num2,"THB")
}