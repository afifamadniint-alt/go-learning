package main

import (
	"fmt"
)

func calculateBill(p, q int) int {
	var tot = p * q
	return tot
}

func main() {
	var p int
	var q int
	fmt.Println("Enter the price of the item:")
	fmt.Scanln(&p)
	fmt.Println("Enter the quantity of the item:")
	fmt.Scanln(&q)
	total := calculateBill(p, q)
	fmt.Println("Total price is", total)
}