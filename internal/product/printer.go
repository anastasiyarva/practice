package product

import "fmt"

type Product struct {
	Name    string
	Brand   string
	Price   int
	InStock bool
}

func Print(product Product, monthly int) {
	sumPrice := product.Price / 100
	sumMonthly := monthly / 100

	fmt.Printf("===== Alifshop =====\n")
	fmt.Printf("Товар:%s\n", product.Name)
	fmt.Printf("Бренд:%s\n", product.Brand)

	printPrice(sumPrice)
	fmt.Printf("В наличии: %t\n", product.InStock)
	printMonthly(sumMonthly)

	fmt.Printf("====================\n")
}

func printPrice(n int) {
	if n >= 1000000 {
		fmt.Printf("Цена: %d %03d %03d сум\n", n/1000000, (n/1000)%1000, n%1000)
	} else if n >= 1000 {
		fmt.Printf("Цена: %d %03d сум\n", n/1000, n%1000)
	} else {
		fmt.Printf("Цена: %d сум\n", n)
	}
}

func printMonthly(n int) {
	if n >= 1000000 {
		fmt.Printf("Рассрочка на 12 месяцеы %d %03d %03d сум/мес\n", n/1000000, (n/1000)%1000, n%1000)
	} else if n >= 1000 {
		fmt.Printf("Рассрочка на 12 месяцев %d %03d сум/мес\n", n/1000, n%1000)
	} else {
		fmt.Printf("Рассрочка на 12 месяцев %d сум/мес\n", n)
	}
}
