package main
import "fmt"
import "time"
func main(){
    chn1:=make(chan int)
    chn2:=make(chan int)

    go func(){
        for i := range 3{
            chn1<-i
            time.Sleep(time.Second*1)
        }
    }()
    go func(){
        for i := range 3{
            chn2<-i
            time.Sleep(time.Second*2)
        }
    }()

    for {
        select{
        case msg:=<-chn1:
            fmt.Println("Received from chn1:",msg)
        case msg:=<-chn2:
            fmt.Println("Received from chn2:",msg)
		case <-time.After(time.Second*3):
			fmt.Println("Timeout: No message received")
			return
        }
    }
}