package main

import "fmt"

// recover adalah function yang bisa menampilkan data panic
// contoh
// cara memanggil recovery yang benar adalah di dalam function yang akan di defer
// lalu akan muncul pesan panic nya tanpa menghentikan program

func endapp() {
	fmt.Println("end this app")
	massage := recover()
	fmt.Println("terjadi error massage:", massage)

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
