package main

import (
	"fmt"
	"strconv"
)

func conversiIntToFloat() {
	var integer int = 10
	var floatingConvert float64 = float64(integer)
	fmt.Println("this integer convert to float64 :", floatingConvert)
}

func conversiIntToString() {
	var integer int = 10
	var text string = strconv.Itoa(integer)
	fmt.Printf(" integer to string", text)

}

func conversiStringToNumber() {
	var dataString string = "100"

	// untuk konversi string ke number butuh 2 variabel dalam function strconv atoi, sedangkan untuk itoa tidak
	number, err := strconv.Atoi(dataString)
	if err != nil {
		fmt.Println("pesan error :", err.Error())
	} else {
		fmt.Println("data :", number)
	}
}

func convertBoleanSting() {
	truts := true
	convertBooleanToString := strconv.FormatBool(truts)

	// untuk konversi string to boolean butuh 2 variabel dalam strconv parsebool
	convertStringToBoolean, _ := strconv.ParseBool("true")
	fmt.Println("convert boolean to string", convertBooleanToString)
	fmt.Println("convert string to boolean", convertStringToBoolean)
}

func main() {
	// conversiIntToFloat()
	// conversiIntToString()
	// conversiStringToNumber()
	conversiStringToNumber()
}
