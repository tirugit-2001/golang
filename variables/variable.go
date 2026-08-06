package main

import "fmt";
func main(){
	var a int =8;
	var b string ="John"

	 y:=uint32(0);
	fmt.Println(a)
	fmt.Println(y)
	fmt.Printf("the type of a is %T\n",a)
	fmt.Printf("the type of y is %T\n",y)
	fmt.Printf("the binary value of a is %b\n",a)
	fmt.Printf("the hexadecimal value of a is %x\n",a)
	fmt.Println("name of the person is ",b)
	 x :=fmt.Sprintf("%b",a)
	 fmt.Println(x)
}


// difference between fmt.println and fmt.Printf is that fmt.Println is used to print the value of a variable and it adds a new line after printing the value, while fmt.Printf is used to format the output and it does not add a new line after printing the value. In fmt.Printf, you can use format specifiers like %d for integers, %s for strings, %f for floating-point numbers, etc. to specify how the output should be formatted.