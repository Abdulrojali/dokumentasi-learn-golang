package main

import "fmt"

// struct adalah template / prototype data

type mahasiswa struct {
	// jika ada 2 field type data sama bisa di buat beginin
	nama, username string
	age            int
}

// function / metode in struct
func (k mahasiswa) showData() {
	fmt.Println("halo", k.nama)
}

// membuat data struct dengan metode
func (d mahasiswa) createData(name string, user string, ages int) {
	mhs := mahasiswa{
		nama:     name,
		username: user,
		age:      ages,
	}
	fmt.Println(mhs)
}

func main() {
	// A. struct literal adalah cara mengisi data struct yang telah di definisikan
	// macam macam menggunakan struct yang telah di buat

	// cara pertama
	// var mhs1 users
	// mhs1.username = "yudi1"
	// mhs1.nama = "12493ur"
	// fmt.Println(mhs1)

	// cara kedua
	// mencantumkan nama field yang akan di masukan datanya
	// mhs1 := users{
	// 	username: "yanto1",
	// 	nama: "yanto123",
	// 	age:      20,
	// }
	// fmt.Println(mhs1)

	// cara ketiga
	// sesuai urutan index field yang di definisikan
	// mhs2 := users{"yanto1", "yanto123", 20}
	// fmt.Println(mhs2)

	// mhs := mahasiswa{"budi", "budi1", 20}
	// // fmt.Println("data old :", mhs.age)
	// // mhs.age = 30
	// // fmt.Println("data new :", mhs.age)

	// menggunakan metode di stuct untuk mendapatkan data
	// fmt.Println(mhs)
	// mhs.showData()

	// // B. struct metode
	// penggunaan struct metode
	var data = mahasiswa{}
	data.createData("budi", "budi1", 20)
}
