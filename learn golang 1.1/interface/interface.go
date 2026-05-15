package main

import "fmt"

// interface adalah adalah tipe data abstraks, yang memiliki berbagai macam method biasanya digunakan sebagai contract pada struct
// contact di interface berupa sebuah metod, untuk menggunakan interface tersebut struct harus memiliki metode atau menggunakan contact dati interface

// cara pembuatan interface
// 1 buat interface nya
type ContractOperators interface {
	// 2 masukan ontact nya dan return data nya
	add() int
}

// 3 buat struct nya
type operators struct {
	a, b int
}

// 4 buat metode struct dan tempelkan contact nya menjadi metod di struct
func (operator operators) add() int {
	return operator.a + operator.b
}

// 5 buat function untuk mengambil contact dan menggunakan nya
func penjumlahan(value ContractOperators) {
	fmt.Println(value.add())
}
func main() {
	// 6. buat data struct operator
	contoh1 := operators{10, 20}

	// 7. panggil function yang mengamil contract lalu masukan parameternya dengan data struct yang telah di buat
	penjumlahan(contoh1)
	fmt.Println("hello wolrd")
}
