package main

import "fmt"

func solve(num [5]int) {
	num[0] = 55
	fmt.Println("inside function ", num)

}
func main() {
	num := [...]int{5, 6, 7, 8, 8}
	fmt.Println("before passing to function ", num)
	solve(num) 
	fmt.Println("after passing to function ", num)
}