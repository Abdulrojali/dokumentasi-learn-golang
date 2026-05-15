package main

import (
	"fmt"
	"strconv"
)

// func concatTeks() {
// 	teks := "hallo"
// 	teks2 := "dunia"

// 	fmt.Println(teks + teks2)
// }

// func menghitungJumlahKata() {
// 	b := len("hello wolrd")
// 	fmt.Println(b)
// }

// func mengaksesStringBerdasarkanIndex() {
// 	indexPertama := "hello world"[0]
// 	fmt.Printf("mengembalikan nilai byte %v\n", indexPertama)
// 	fmt.Printf("mengembalikan nilai string/karakter %c\n", indexPertama)
// }

func mengaksesIntegerBerdasarkanIndex() {
	number := 1234
	convertString := strconv.Itoa(number)
	convertDigitlByindexOne := int(convertString[0] - '0')
	fmt.Println(convertDigitlByindexOne)
}
func main() {
	// noted
	// string di golang adalah kumpulan byte, dan kalo ambil string berdasarkan index dan nilainya int itu adalah byte untuk mengubahnya menggunakan ["%c\n"]

	// // concat teks
	// concatTeks()

	// // menghitung panjang string
	// menghitungJumlahKata()

	// // akses karakter berdasarkan index
	// mengaksesStringBerdasarkanIndex()

	mengaksesIntegerBerdasarkanIndex()

}
