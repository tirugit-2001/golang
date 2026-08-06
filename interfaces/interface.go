package main

import "fmt"
type Animal interface{
	sound() string
}
type Dog struct{
	name string
}
type Cat struct{
	name string
}
func (d Dog) sound() string{
	return "Woof"
}
func (c Cat) sound() string{
	return "Meow"
}
func main(){
	dog:=Dog{name:"Buddy"}
	cat:=Cat{name:"Billi"}
	fmt.Println(cat.sound())
	fmt.Println(dog.sound())
}
