package main

import "fmt"

var products = make(map[string]float64)

func main() {
	fmt.Println("Products:", products)

	products["Apple"] = 50000
	products["Banana"] = 20000
	products["Mango"] = 30000
	fmt.Println("Products:", products)

	delete(products, "Banana")
	for key, value := range products {
		fmt.Println(key, ":", value)
	}

	products["Mango"] = 35000
	fmt.Println("Products:", products)

	// value := products["Mango"]
	value, ok := products["Mango"]
	if ok {
		fmt.Println("Mango is available")
	}

	fmt.Println("value:", value)


	courseName := map[string]string{"101": "Golang", "102": "Python", "103": "Java"}
	fmt.Println("Course Name:", courseName)
}