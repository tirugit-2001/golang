package main

import "fmt"

//recover
func recoverFunc(){
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	panic("This is a panic")
}

func main(){
	recoverFunc()
	defer fmt.Println("end of the program")
	// panic("This is a panic")
	fmt.Println("start of the program")
}

