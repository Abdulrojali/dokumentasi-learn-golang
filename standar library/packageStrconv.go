package main

//Fungsi -> Konversi string ↔ number

// Kapan dipakai
// * Query param
// * Input user

import (
	"fmt"
	"strconv"
)

func main() {
	// mengubah data string ke int
	a := "10"
	b, _ := strconv.Atoi(a)
	fmt.Printf("tipe data: %T\n", a)
	fmt.Printf("tipe data: %T\n", b)
}
