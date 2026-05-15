package main

import "fmt"

type interfaceOperators interface {
	tambah() int
	kali() int
	bagi() int
}

type operator struct {
	a, b int
}

func (op operator) tambah() int {
	return op.a + op.b
}
func (op operator) kali() int {
	return op.a * op.b
}
func (op operator) bagi() int {
	return op.a % op.b
}

func pertambahan(value interfaceOperators) {
	fmt.Println("hasil tambah", value.tambah())
}

func perkalian(value interfaceOperators) {
	fmt.Println("hasil perkalian", value.kali())
}
func pembagian(value interfaceOperators) {
	fmt.Println("hasil pembagian", value.bagi())
}



type interfaceUser interface{
	
}
func main() {
	nilaiTambah := operator{10, 30}
	nilaiKali := operator{20, 30}
	nilaiBagi := operator{20, 10}
	pertambahan(nilaiTambah)
	perkalian(nilaiKali)
	pembagian(nilaiBagi)
	fmt.Println("hello world")
}
