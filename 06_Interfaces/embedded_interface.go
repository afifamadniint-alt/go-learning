package main

import (
    "fmt"
)

type AreaCalculator interface {
    Area() float64
}

type PerimeterCalculator interface {
    Perimeter() float64
}
// This means any type that implements both Area and Perimeter methods will satisfy the Shape interface.
type Shape interface {
    AreaCalculator
    PerimeterCalculator
}

type Circle struct {
    Radius float64
}
type Rectangle struct {
    Length, Width float64
}

// --- Implementing the Interfaces ---

// Implement the Area() method for Circle
func (c Circle) Area() float64 {
    return 3.14 * c.Radius * c.Radius // π * r^2
}

// Implement the Perimeter() method for Circle
func (c Circle) Perimeter() float64 {
    return 2 * 3.14 * c.Radius // 2πr
}

// Implement the Area() method for Rectangle
func (r Rectangle) Area() float64 {
    return r.Length * r.Width // length * width
}

// Implement the Perimeter() method for Rectangle
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Length + r.Width) // 2 * (length + width)
}

// --- General function to compute details of a Shape ---
func printShapeDetails(shape Shape) {
    fmt.Printf("Area: %.2f\n", shape.Area())
    fmt.Printf("Perimeter: %.2f\n\n", shape.Perimeter())
}

// --- Main function ---
func main() {
    // Define a Circle
    circle := Circle{Radius: 5}

    // Define a Rectangle
    rectangle := Rectangle{Length: 4, Width: 7}

    // Print details of Circle
    fmt.Println("Circle:")
    printShapeDetails(circle)

    // Print details of Rectangle
    fmt.Println("Rectangle:")
    printShapeDetails(rectangle)
}