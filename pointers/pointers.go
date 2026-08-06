package main

import "fmt"

func updateValue(ptr *int){
	*ptr=20
}


func updateValue2(ptr *int){
	*ptr=20
}
func main(){
	var num int =10
	var ptr * int =&num
var num2 int =20
var ptr2 * int =&num2
fmt.Println(ptr2)
	fmt.Println(ptr)
	fmt.Println(*ptr)
	updateValue(ptr)
	fmt.Println(*ptr)
	updateValue(&num)
	fmt.Println(num)

	var numb2 int =10
	var ptr3 * int =&numb2
	fmt.Println(ptr3)
	fmt.Println(*ptr3)
}