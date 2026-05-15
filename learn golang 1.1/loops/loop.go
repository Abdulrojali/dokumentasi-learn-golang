package main

import "fmt"

func filterBuahBerdasarkanKey() {
	var buah = [4]string{"banana", "pisang", "melon", "mangga"}
	key := "banana"
	for i := 0; i < len(buah); i++ {
		if buah[i] == key {
			fmt.Println("match")
		} else {
			fmt.Println("nope")
		}
	}
}

func filteringTesting() {
	var numbers = []int{1, 5, 6, 7, 10}
	key := 2
	for i := 0; i < len(numbers); i++ {
		if numbers[i] <= key {
			fmt.Println("small")
		} else {
			fmt.Println("highers")
		}
	}
}
func main() {
	// var a = 10
	// for b := 0; b < a; b++ {
	// 	fmt.Println(b)
	// }
	// filterBuahBerdasarkanKey()
	// filteringTesting()

	// macam macam penulisan perulangan
	// cara 1
	// index := 0
	// index nya di pisah dari for nya
	// for index <= 10 {
	// 	fmt.Println(index)
	// iterasi nya di bawah
	// 	index++
	// }

	// cara 2
	// index dan iterasinya di satukan
	for counter := 1; counter <= 10; counter++ {
		fmt.Println(counter)
	}

	// cara 3
	// iterasi di ganti dengan range, lalu index adalah urutan setiap array, dan name mencangkup nilai dari setiap index
	names := []string{"eko", "budi", "rudi"}
	for index, name := range names {
		fmt.Println(name, index)
	}
}
