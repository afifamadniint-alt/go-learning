package main

import (  
    "fmt"
)

func main() {  
    da := [...]int{57, 89, 90, 82, 100, 78, 67, 69, 59}
    ds := da[2:5]
    fmt.Println("array before",da)
    for i := range ds {
        ds[i]++
    }
    fmt.Println("array after",da) 
}