package main

import "fmt"

// defer -> Menunda eksekusi sampai function selesai dieksekusi.
// Kapan digunakan
// Untuk cleanup: close file, close database, unlock mutex.
func main() {
	defer fmt.Println("hello")
	fmt.Println("hello world")
}
