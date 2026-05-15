package main

// type users struct {
// 	username, password string
// }

// func getName(user *users) {
// 	if user.username != "budi" && user.password != "budi123" {
// 		fmt.Println("akun tidak di temukan")
// 	} else {
// 		fmt.Println("selamat datang", user.username)
// 	}
// }

// pointer receiver -> adalah pointer yang menerima perubah di sebuah metode pada interface yang menempel pada struct  ditandain dengan *
// contoh

// type login struct {
// 	username, password string
// }

// pointer receiver nya * aliasnya user mengambil dari struct login
// jika tidak menggunakan pointer receiver pada sebauh function atau interface maka data nya hanya di copy tidak di ubah
// func (user *login) changeUsername(name string) string {
// 	user.username = name
// 	return "username mu telah berubah :" + user.username
// }

type teks struct {
	teks       string
	codeNUmber int
}

func (paraf *teks) massagging(data string) string {
	return "massage :" + paraf.teks + "error code :" + paraf.codeNUmber
}

func main() {
	// user1 := users{"yanto", "budi123"}
	// getName(&user1)
	// fmt.Println("test")
	// login1 := login{"budi", "budi123"}
	// fmt.Println(login1)
	// fmt.Println(login1.changeUsername("yanto1"))

}
