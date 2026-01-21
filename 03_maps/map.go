package main

import (
	"fmt"
)

func main() {
	cur := map[string]string{
		"a": "apple",
		"b": "banana",
		"c": "cherry",
	}
	cur["d"] = "date"
	fmt.Println("cur map contents:", cur)
}