package main

import "fmt"
func main(){
	var map1=map[string]string{"name":"John","age":"20","email":"john@gmail.com"}
	var map2=map[string]int{"first":1,"second":2,"third":3}
	var map3=map[string][]int{"first":{1,2,3},"second":{4,5,6},"third":{7,8,9}}
	fmt.Println(map2)
	b:=map[string]int{"first":1,"second":2,"third":3}
	fmt.Println(map1)
	fmt.Println(b)
	fmt.Println(map3)
	for key,value:=range map1{
		fmt.Println(key,value)
	}

}
