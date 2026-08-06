package main

import "fmt"
func main (){
	// arr:=[]int{1,2,3,4}
	// for i,value:=range arr{
	// 	fmt.Println(i,value);
	// }
	// var str string="go";
	// for i,value:=range str{
	// 	fmt.Println(i,value)
	// }
	var range_arr=[3]int{1,2,3}
	for i,value:=range range_arr{
		fmt.Println(i,value)
	}

	range_map:=map[string]int{"a":1,"b":2,"c":3}
	for key,value :=range range_map{
		fmt.Println("Key is ",key,"Value is ",value)
	}
}
