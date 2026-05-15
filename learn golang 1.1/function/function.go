package main

import "fmt"

// A. create costum function
func massagers() {
	fmt.Println("hello world")
}

// B. menambah paramaters
// untuk menambah parameters tentukan juga type datanya
func costumeParameters(a string, b string) {
	fmt.Println(a + b)
}

// C. return mengembalikan nilai dari kalukasi pada function di bawah ini tambahkan type data setelah paramter untuk mentukan type data yang di return
// saat di panggil masukan ke fmt.print untuk melihat hasilnya
func returnDataInteger(a int, b int) int {
	return a + b
}
func returnDataString(a string, b string) string {
	return "hallo :\t" + a + "\t" + "asal : \t" + b
}

// D. function parameter -> adalah function yang memiliki parameter dan mendefinisikan tipe data parameter tersebut
// contoh
func massage(name string, deskripsi string) {
	fmt.Println("hello", name, "\t", "your massage : \t", deskripsi)
}

// E. function return value -> adalah function yang mengembalikan tipe data tertentu
// contoh
func getMassage(massage string) string {
	return "good morning" + massage
}

// F. function multiple value -> adalah mengembalikan banyak value
// contoh
// penjelasan -> ()() kurung pertama paramater, kurung kedua return valuenya ingin berapa
func getmultipleValue() (string, string, int) {
	return "abdul", "nilai bahasa indonesia", 50
}

// G. named value -> menamakan setiap return value  contohnya
func namedfalue() (firstname string, lastname string) {
	firstname = "yudi"
	lastname = "budi"

	return firstname, lastname
}

// H function variadic function-> sebuah function yang dapat menambah banyak parameter, di tandai dengan titik 3 dan di letakan di akhir contoh
func countingPlus(nilai ...int) int {
	var total = 0
	for _, numbers := range nilai {
		total += numbers
	}
	return total
}

// I anonymous function -> Function tanpa nama, biasanya langsung dipakai. contoh
// func() {
//     fmt.Println("Hello from anonymous function")
// }()

// J function as parameter -> Function bisa dikirim sebagai parameter ke function lain. contoh
// Kapan digunakan // Untuk membuat kode fleksibel & reusable (filter, handler, middleware).
// Function yang menerima jumlah parameter tidak tetap.
// pada contoh ini function utama adalah operator didalam nya ada function dengan parameter int
func operate(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// lalu ada function operatoradd yang akan di jadikan function parameter operate nanti
var operatorAdd = func(x int, y int) int {
	return x + y
}

// H recrusive function -> function yang memanggil dirinya sendiri
// Kapan digunakan
// Untuk masalah berulang seperti tree, graph, factorial, fibonacci.
// contoh
func factorial(n int) int {
	if n == 1 {
		return 1
	}
	return n * factorial(n-1)
}

// I closure -> adalah cara pemanggilan variabel di luar function
// contoh
// func counter() func() int {
//     count := 0
//     return func() int {
//         count++
//         return count
//     }
// }

// c := counter()
// fmt.Println(c()) // 1
// fmt.Println(c()) // 2

// J	function bawaan golang yang digunakan untuk menjalankan semua perintah
//
// function yang sudah di costum di jalankan disini
func main() {
	// massagers()
	// costumeParameters("hello", "world")

	// // contoh return function
	// fmt.Println("hasil :\t", returnDataInteger(10, 20))
	// fmt.Println(returnDataString("budi", "jogja"))

	// jika function biasa return nya fmt  lalu panggil functionnya saja seperti di bawan ini
	massage("budi", "hello everyone")

	// sedangkan function value return didalam functionnya, lalu print disaat di panggil
	fmt.Println(getMassage("world gun"))

	// mengambil return value
	// name, deskripsi, nilai := getmultipleValue()
	// fmt.Println(name, deskripsi, nilai)

	// jika ingin menghiraukan return value tertentu gunakan garis bawah contohnya
	// di bawah mengambil nilai int saja dan menghiraukan sisa nya
	_, _, nilai := getmultipleValue()
	fmt.Println(nilai)

	// memanggil return value named
	a, _ := namedfalue()
	fmt.Println(a)

	// memanggil vardiac function
	var countingNumber = countingPlus(20, 30, 40)
	fmt.Println(countingNumber)

	// cara penggunaan function parameter
	fmt.Println(operate(5, 3, operatorAdd))
}
