package helper

import "fmt"

func Authuser(username string, password string) {
	if username == "budi" && password == "budi123" {
		fmt.Println("sukses login")
	} else {
		fmt.Print("undifined accounts")
	}
}
