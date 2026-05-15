package main

import "fmt"

/// slice mirip dengan array tapi slice bukan array tapi references

// func sliceContoh() {
// 	var data = []int{1, 4, 5} // ini adalah slice, jumlah data tidak di definisikan [] kosong

// 	// mengambil data slice index 0 dan 2
// 	// fmt.Println(data[0:2])

// 	// mengubah nilai
// 	data[0] = 10
// 	fmt.Println(data)
// }

// len -> menghitung jumlah array dan slice
// cap -> menghitung kapasitas maksimum jumlah array

// apa perbedaanya? jika slice nya di tentukan berdasarkan index, len akan menghitung jumlah array atau slice berdasarkan index yang di tentukan, sedankan
// cap menghitung secara keseluruhan

// contoh
// func hitungLenghtArrayMenggunakanLenDanCap() {
// 	var data = []int{4, 5, 6, 7, 10}
// 	var references = data[0:3]

// 	fmt.Printf("data LENGTH : \t", len(references)) // 3
// 	fmt.Printf("data LENGTH : \t", cap(references)) // 5
// }

// menambah data slice
// func menambahSliceMenggunakanAppend() {
// 	var data = []int{10, 20}
// 	var newData = append(data, 15)
// 	fmt.Printf("data old : \t", data)
// 	fmt.Printf("data new : \t", newData)
// }

// copy data
// copy() -> adalah function bawaan golang yang di gunakan untuk mengcopy data array pada paramater ke 2 ke parameter ke 1
func copySpliceMengunakanSplice() {
	dst := make([]string, 3)
	src := []string{"hello", "wolrd", "niga", "hellow"}
	copyData := copy(dst, src)
	fmt.Println("data dst :\t", dst)
	fmt.Println("data src :\t", src)
	fmt.Println("data copyData :\t", copyData)
}

func main() {
	// sliceContoh()
	// hitungLenghtArrayMenggunakanLenDanCap()
	// menambahSliceMenggunakanAppend()
	copySpliceMengunakanSplice()
}
