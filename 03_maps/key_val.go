package main

import (
	"fmt"
)

func main() {
	curr := map[string]string{
		"USD": "US Dollar",
		"GBP": "Pound Sterling",
		"EUR": "Euro",
	}
	for c, n := range curr {
		fmt.Printf("Currency Name for currency code %s is %s\n", c, n)
	}
}