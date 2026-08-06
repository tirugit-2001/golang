package main

import "fmt"

func main(){
	fmt.Print("hi hello")
	for i :=0;i<30;i++{
	    fmt.Print(i)
	}

	for j:=10;j>=0;j--{
		fmt.Print(j)
	}
	var j int=2;
	for j<10 {
		fmt.Print(j)
		j++
	}
	for i:=0;i<10;i++{
		fmt.Print(i)
	}
	var k int=30;
	for k>=20{
		fmt.Print(k)
		k--;
	}
	for i:=10;i>=0;i--{
		fmt.Print(i)
	}
	var i int=20
	for i>=9{
		fmt.Println((i))
		i--
	}


	for i:=0;i<10;i++{
		if i%2==0{
			fmt.Println("even")
		} else {
			fmt.Println("odd")
		}
	}
}