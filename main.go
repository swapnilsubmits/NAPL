package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}
func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - b.Price*percent/100
}
func main() {
	b1 := Book{"Kotlin", 100, 6}
	b2 := Book{"Golang", 200, 2}

	fmt.Println(b1.TotalValue())
	fmt.Println(b2.TotalValue())

	b1.ApplyDiscount(10)

	fmt.Println(b1.Price)
	fmt.Println(b1.TotalValue())
}
