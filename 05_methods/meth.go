package main

import (
	"fmt"
	"math"
)

type Rectangle struct {
	length int
	width  int
}

type Circle struct {
	radius float64
}

func (r Rectangle) Area() int {
	return r.length * r.width
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func main() {
	var r Rectangle
	var c Circle

	fmt.Println("Enter the length of the rectangle: ")
	fmt.Scanln(&r.length)
	fmt.Println("Enter the width of the rectangle: ")
	fmt.Scanln(&r.width)
	fmt.Printf("Area of rectangle %d\n", r.Area())

	fmt.Println("Enter the radius of the circle: ")
	fmt.Scanln(&c.radius)
	fmt.Printf("Area of circle %f\n", c.Area())
}
