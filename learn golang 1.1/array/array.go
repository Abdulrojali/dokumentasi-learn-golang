package main

import "fmt"

// func membuatArray() {
// 	// cara buat array dengan menggunakan [] type data {isi array}
// 	// contoh []string{"hello","world"} artinya membuat array dengan tipe data string, array yang di muat tidak terbatas
// 	// contoh [4]string{"hello","wolrd","text","kasdj"} artinya membuat array dengan maksimal isinya 4 dengan tipe data string
// 	arrayBuah := []string{"hello", "world"}
// 	arrayNumber := [4]int{1, 2, 3, 4}
// 	fmt.Println("array string :", arrayBuah)
// 	fmt.Println("array number :", arrayNumber)

// }

// func inisiasiArray() {
// 		var data [4]string
// 		data[0] = "monkey"
// 		data[1] = "d"
// 		data[3] = "luffy"
// 		data[2] = ""

//		fmt.Printf("array", data[1])
//	}

// func inisiasiArrayTanpaJumlahElement() {
// 	// inisiasi 4 element pada variabel data, data ini memiliki jumlah element tak terbatas
// 	var data = [...]int{1, 2, 3, 4}
// 	// mengubah data pada index 1 dan 2
// 	data[1] = 2
// 	data[2] = 4

//		fmt.Println("data : \t", data)
//	}

func inisiasiArrayTakTerhingga() {
	var data = [...]int{2, 3, 4, 54, 534, 6554, 645, 3, 42, 4}
	fmt.Println(data)
}

//	func perulangPadaArray() {
//		var data = []int{1, 4, 5}
//		for i := 0; i < len(data); i++ {
//			fmt.Println(data[i])
//		}
//	}
//
//	func pengkondisianPadaArray() {
//		var data = []int{1, 5, 6}
//		for i := 0; i < len(data); i++ {
//			if data[i] >= 4 {
//				fmt.Println("higher")
//			} else {
//				fmt.Println("lowwers")
//			}
//		}
//	}
func main() {
	// membuatArray()
	// inisiasiArray()
	// inisiasiArrayTanpaJumlahElement()
	// inisiasiArrayTakTerhingga()
	// perulangPadaArray()
	// pengkondisianPadaArray()

}
