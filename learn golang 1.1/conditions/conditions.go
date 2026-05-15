package main

import "fmt"

func condition1() {
	a := 10
	b := 4
	// if a >= b {
	// 	fmt.Println("true")
	// } else {
	// 	fmt.Println("false")
	// }

	if (a + b) == 10 {
		fmt.Println("false")
	} else {
		fmt.Println("true")
	}
}

func main() {
	condition1()
}
