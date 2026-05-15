package main

import "fmt"

func sorting(arr []int) {
	for i := 0; i < 5; i++ {
		if arr[i] > arr[i+1] {
			awal := arr[i]
			arr[i] = arr[i+1]
			arr[i+1] = awal
		}
		fmt.Println(arr[i])
	}
}

func main() {
	angka := []int{30, 40, 20, 11}
	sorting(angka)
}
