package main

import "fmt"
func main (){
	slice1:=[]int{1,2,3,4,5}
	sl:=slice1[1:3]
	// sl[0]=10 ans [10 3] [1 10 3 4 5]
	fmt.Println(sl,len(sl),cap(sl))
	// there  are 3 main concpets 
	// length
	// pointer to the first element
	// capacity
	s2:=make([]int,3,5) //[0 0 0] 3 5
	fmt.Println(s2,len(s2),cap(s2))
}
