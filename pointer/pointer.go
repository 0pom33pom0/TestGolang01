package main

import "fmt"

func zeroValue(ivalue int){
	ivalue = 0
}

func zeroPointer(ipointer *int){
	*ipointer = 0
}

func main() {
	i := 1
	fmt.Println("i = ", i)

	zeroValue(i)
	fmt.Println("i = ", i)

	zeroPointer(&i)
	fmt.Println("i = ", i)
	fmt.Println("i = ", &i)
}