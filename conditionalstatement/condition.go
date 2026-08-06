package main

import "fmt"
func main(){
	var age int=20;
	if age > 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are not an adult")
	}
}
func findMaxConsecutiveOnes(nums []int) int {
    var max int =-1
    var count int =0
    for i:=0;i<len(nums);i++ {
        if nums[i]==1 {
            count++
            if count>max {
                max=count
            }
        }else {
            count=0;
        }
    }
    return max;
}