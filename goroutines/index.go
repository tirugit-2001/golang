package main

import "fmt"

// go routines are use to run the functions in parallel in different threads
// to get the value from the goroutines we use channels
// you cant predict the order of the execution of the goroutines because it depends on processor scheduling
// by using channels we can pass values to different go routines
// so while using goroutines we need to use timer because what happens when the goroutines start executing and the main function also executing in different thread so once go routines start executing it won't stop for go routines it will executes the next line to execute go routines we need t wait

// func run(){
// 	time.Sleep(2*time.Second)
// 	fmt.Println("running1")
// }

// func run2(){
// 	time.Sleep(2*time.Second)
// 	fmt.Println("running2")
// }

// func run3(){
// 	time.Sleep(2*time.Second)
// 	fmt.Println("running3")
// }

// channel example

func add(a int,b int,ch chan int){
	ch<-a+b

}
func main (){
	// go run()
	// go run2()
	// go run3()
	// time.Sleep(4*time.Second)
	// fmt.Println("all functions have finished")
	// channel example 
	ch:=make(chan int)
	go add(10,20,ch)
	result:=<-ch
	// so here until we receive the value from the channel the main function will not execute the next line it will wait for the value to be received from the channel so that the main function can execute the next line
	// deadlocks occurs when the main function is waiting for the value from the channel and the goroutine is not sending the value to the channel so the main function will wait forever and the program will crash
	// you can make deadlock by commenting the line ch<-a+b because main function will wait for the value but value is never returns from the add function 
	fmt.Println(result)
}