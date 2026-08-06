package main

import (
	"fmt"
	"tutorial/customimports/calculator"
	"tutorial/customimports/stringfunction"
)

func main() {
	fmt.Println(calculator.Add(1, 2))
	fmt.Println(calculator.Subtract(1, 2))
	fmt.Println(calculator.Multiply(1, 2))
	fmt.Println(calculator.Divide(1, 2))
	fmt.Println(stringfunction.AddString("hello","world"))
}