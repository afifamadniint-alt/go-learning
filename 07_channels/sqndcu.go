package main

import (  
    "fmt"
)
func calcsq(num int,sqroot chan int){
	s:=0
	for num!=0{
		d:=num%10		
		s+=d*d
		num/=10
	}
	sqroot<-s
}
func calcub(num int,cubroot chan int){
	c:=0
	for num!=0{
		d:=num%10
		c+=d*d*d
		num/=10
	}
	cubroot<-c
}
func main(){
	var num int
	fmt.Printf("Enter the number:")
	fmt.Scanln(&num)
	sqrch:=make(chan int)
	cubch:=make(chan int)
	go calcsq(num,sqrch)
	go calcub(num,cubch)
	sq,cub:=<-sqrch,<-cubch
	fmt.Printf("Square of the number: %d\n",sq)
	fmt.Printf("Cube of the number: %d\n",cub)
	fmt.Printf("Sum of square and cube: %d\n",sq+cub)
}