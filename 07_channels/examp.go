package main
import "fmt"
func main(){
    intChannel := make(chan int)//creating a channel
    go func(){
        intChannel <- 42//putting the value in the channel
    }()
	readValue,ok := <-intChannel
	fmt.Println(readValue,ok)
	close(intChannel)
	readValue,ok = <-intChannel
	fmt.Println(readValue)
	fmt.Println(ok)
	
}
