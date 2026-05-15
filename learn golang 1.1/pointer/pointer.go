package main

import "fmt"

// & mengambil alamat
// * mendefinisikan dan mengambil nilai
//

// contoh

// func pointerTest() {
// 	var a = 10

// 	b := &a
// 	fmt.Println(a)
// 	fmt.Println(b)
// 	a = 30

// 	fmt.Println(a)
// 	fmt.Println(b)
// }

func main() {
	a := 10
	// mendefiniskan alamat variabel a dengan &
	b := &a

	fmt.Println("nilai dari a :", a)
	fmt.Println("alamat dari a :", b)

	// mengubah data dari alamat a menggunakan *
	*b = 20

	// kalo di print makan akan mengembalikan alamat a
	fmt.Println("nilai a yang di ubah melalui alamat :", b)

	// kalo di print a nya sendiri alamat di b nilai nya akan di masukan ke a bukan di copy
	fmt.Println(a)
}
