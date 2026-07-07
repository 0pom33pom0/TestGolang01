package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var age int

func main() {
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	ageStr, _ := reader.ReadString('\n')
	age, _ := strconv.Atoi(strings.TrimSpace(ageStr)) 

	if ((2021 - age) > 18) || (name == "A A") {
		fmt.Println("Welcome", name, "to NongGipsy Pub")
	} else  {
		fmt.Println("You shall not pass!")
	}

}