package main
import "fmt"
func main(){
    intChannel := make(chan int)//creating a channel
    go func(){
        for i:= range 5{
			intChannel <- i
		}
		close(intChannel)
    }()
	for j:= range 5{
		fmt.Println(j)
	}
	
	
}