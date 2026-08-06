// package main

// import "fmt"
// func main (){
// 	a  :=1
// 	switch{
// 	case  a<1:
// 		fmt.Println("A is smaller than 1")
// 	case a< 2:
// 		fmt.Println("A is smaller than 2d")
// 	default :
// 		fmt.Println("other")
// 	}

// }

package main

import "fmt"
func main (){
	a  :=-1
	switch{ 
	case  a< -2:
		fmt.Println("A is smaller than 1")
		// fallthrough
	case a< 0: 
		fmt.Println("A is smaller than 2d")
		fallthrough
	case a<1:
		fmt.Println("A is smaller than 1")
		fallthrough

	default :
		fmt.Println("other")
	}


	day:="monday"
	switch day{
	case "monday":
		fmt.Println("Monday")
	case "tuesday":
		fmt.Println("Tuesday")
	case "wednesday":
		fmt.Println("Wednesday")
	case "thursday":
		fmt.Println("Thursday")
	case "friday":
	}


}
