package packagekosong


// package adalah tempat mengorganisir code di golang, aliasnya sebuah folder yang mana digunakan ke berbagai macam folder 
// package yang di buat harus sesuai dengan nama folder nya 


// contoh

// helper/helper.go
package helper 

func sapaan(teks string)string{
	return "haallo" + teks
}



// import -> digunakan untuk mengambil package yang terdaftar 
// contoh

// testing/testing.go 
import("helper/helper.go")
