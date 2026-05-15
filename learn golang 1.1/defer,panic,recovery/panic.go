package main

import "fmt"

// panic -> adalah cara mengehentikan sebuah program

// contoh
func endapp() {
	fmt.Println("end this app")
}

func runApp(data bool) {
	defer endapp()
	if !data {
		panic("error")
	}
}
func main() {
	runApp(true)
	fmt.Println("hello world")
}
