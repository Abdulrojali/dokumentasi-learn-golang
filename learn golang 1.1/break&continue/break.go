package main

import "fmt"

// break di gunakan untuk mengehentikan perulang berdasarkan kondisi
// func loopbreak(numberLoops int) {
// 	for a := 0; a < numberLoops; a++ {

//			// contoh di bawah ini, jika a sama dengan 5 maka perulangan berhenti
//			if a == 5 {
//				break
//			}
//			fmt.Println("perulang di index", a)
//		}
//	}

// continue digunakan untuk melanjutkan perulangan berdasarkan kondisi tertentu
func loopcontinue(numberLoops int) {
	for a := 0; a < numberLoops; a++ {

		// contoh di bawah ini, a di bagi 2 =1 maka perulangan di lanjutkan, dan akan menampilkan perulangan yang mana habis di bagi menjadi 1 saja
		if a%2 == 1 {
			continue
		}
		fmt.Println("perulang di index", a)
	}
}
func main() {
	fmt.Println("hello wolrd")
	// loopbreak(10)
	loopcontinue(10)
}
