package main

import "fmt"

type Person struct{
	Name string
	Age int
	Email string
	Phone string
}

type Ceo struct{
Person Person
company string
networth int
}

type Student struct{
	id string
	name string 
	age int 
	email string 
	phone string
}

type Employee struct{
	Person Person
	Salary int 
	Position string
	Department string
}

type Animal struct{
	Name string 
	Type string
}

func main(){
	person:=Person{Name:"John",Age:30,Email:"joh@gmail.com",Phone:"123456789"}
	person2:=Person{Name:"Tirumalesha E",Age: 30,Email: "tirumaleshaeyadav@gmail.com",Phone: "9945305778"}
	student_1:=Student{id:"2000",name:"harry",age:20,email:"haary@gmail.com",phone:"23333"}
	tiru:=Ceo{Person:person2,company:"Tiroutes",networth: 12000000000}
	dog:=Animal{Name:"Dog",Type:"Carnivore"}
	fmt.Println(dog.Name)
	fmt.Println(dog.Type)
	fmt.Println(student_1.age)
	fmt.Println(student_1.name)
	fmt.Println(student_1.id)
	fmt.Println(person)
	fmt.Println(person2)
	
	fmt.Println(tiru.company)
	fmt.Println(person.Name)
	fmt.Println(person.Age)
	fmt.Println(person.Email)
	fmt.Println(person.Phone)
	person.Name="Jane"
	fmt.Println(person)
	// pointers 
	var ptr *Person=&person 
	fmt.Println(*ptr)
	fmt.Println(ptr)
	fmt.Println(&person)
	ptr.Name = "Ram"
	fmt.Println(person)
	employee:=Employee{Person:person,Salary:1000000,Position:"Manager",Department:"HR"}
	fmt.Println(employee)
	fmt.Println(employee.Person.Name)
	fmt.Println(employee.Salary)
	fmt.Println(employee.Position)
	fmt.Println(employee.Department)
	
}