package main

import "fmt"

type product struct {
	name, deskripsi, expired string
	stok                     int
}

var daftarProduct = []product{}

func (p *product) addNewProduct(nama string, desk string, exp string, stock int) {
	data := product{
		name:      nama,
		deskripsi: desk,
		expired:   exp,
		stok:      stock,
	}

	daftarProduct = append(daftarProduct, data)
}

func showProduct() {
	for i := 0; i < len(daftarProduct); i++ {
		fmt.Println(daftarProduct[i].name)
	}
}

func (d *product) updateProduct(oldnames string, newname string, deskripsi string, date string, stok int) {
	if d.name == oldnames {
		d.name = newname
		d.deskripsi = deskripsi
		d.expired = date
		d.stok = stok
		fmt.Println(d)
	} else {
		fmt.Println("not match name")
	}
}
func main() {
	productA := product{}
	productB := product{}
	productA.addNewProduct("samsung laptop", "loerniqkwnmqke", "2025-10-22", 20)
	productB.addNewProduct("axio", "lasdojaosjdaosd", "20225-102o-12", 300)

	// fmt.Println(daftarProduct)
	// showProduct()
	productB.updateProduct("axio", "tiktok", "knjasdnaskdnkas", "2025-10-30", 10)

}
