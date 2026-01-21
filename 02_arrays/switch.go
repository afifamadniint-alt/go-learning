package main

import (
	"fmt"
)

func main() {
	l := "i"
	switch l {
	case "a", "e", "i", "o", "u": 
		fmt.Printf("%s is a vowel", l)
	default:
		fmt.Printf("%s is not a vowel", l)
	}
}