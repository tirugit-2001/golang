package main

import "fmt"

func addString(str1,str2 string)string{
	return str1+str2
}
func addNum(num1,num2 int) int{
	return num1+num2
}

func subNum(num1,num2 int ) int {
	return num1-num2
}
func mulNum(num1 int ,num2 int) int {
	return num1*num2
}

func dividNum(num1 int ,num2 int )int {
	return num1/num2
}

func greetPerson(message string )string {
	return message
}
func main(){
	fmt.Println("hi")
	var result int=addNum(4,5)
	var result2 int=subNum(10,5)
	fmt.Print(result,result2)
	fmt.Println(mulNum(10,5))
	var result3 string=addString("hello","world")
	fmt.Println(dividNum(10,5))
	fmt.Println(result3)
    var welcome string =greetPerson("Hello how are you ?")
	fmt.Println(welcome)
	ano:=func(num1 int,num2 int)int{
		return num1+num2
	}
	fmt.Println(ano(10,5))
}

