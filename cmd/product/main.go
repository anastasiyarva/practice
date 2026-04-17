package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"product/internal/product"
)

func main() {
	var productInfo product.Product

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Product info: ")
	productInfo.Name, _ = reader.ReadString('\n')
	productInfo.Name = strings.TrimSpace(productInfo.Name)

	fmt.Print("Brand: ")
	productInfo.Brand, _ = reader.ReadString('\n')
	productInfo.Brand = strings.TrimSpace(productInfo.Brand)

	fmt.Print("Price: ")
	priceStr, _ := reader.ReadString('\n')
	priceStr = strings.TrimSpace(priceStr)
	priceStr = strings.ReplaceAll(priceStr, " ", "")
	priceStr = strings.ReplaceAll(priceStr, ".", "")

	price, err := strconv.Atoi(priceStr)
	if err != nil {
		fmt.Println("ошибка суммы")
		return
	}

	productInfo.Price = price

	fmt.Print("In stock? (true/false): ")
	stockStr, _ := reader.ReadString('\n')
	stockStr = strings.TrimSpace(stockStr)

	productInfo.InStock, err = strconv.ParseBool(stockStr)
	if err != nil {
		fmt.Println("ошибка")
		return
	}

	calculatedAmount := product.Calculate(productInfo.Price)
	product.Print(productInfo, calculatedAmount)
}

//10 000 000.99
//10 000 000 99
