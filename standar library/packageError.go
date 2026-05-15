package main

import (
	"errors"
	"fmt"
)

// Fungsi -> Membuat & membandingkan error

// Kapan dipakai
// * Validasi
// * Business logic

func checkAge(data int) {
	if data >= 18 {
		fmt.Println("anda adalah orang dewasa")
	} else {
		fmt.Println(errors.New("anda belum dewasa"))
	}
}

func main() {
	checkAge(15)
}
