package main

import "fmt"

func main() {
	// Basic array declarations
	var arr1 [5]int = [5]int{1, 2, 3, 4, 5}
	var arr2 [3]string = [3]string{"Hi", "hello", "greetings"}
	var arr3 [3]bool = [3]bool{true, false, true}
	var arr4 [3]int =[3]int{1,2,3}
	fmt.Println(arr4)
	arre := []int{1, 2, 3, 4, 4, 4}
	fmt.Println("Basic arrays:", arr1, arr2, arr3[0])
	
	// Append function
	arre = append(arre, 6, 66)
	fmt.Println("After append:", arre)

	// Length and Capacity
	fmt.Println("\n=== Length and Capacity ===")
	/*
	 * CAPACITY EXPLANATION:
	 * - Length (len): Number of elements currently in the slice
	 * - Capacity (cap): Maximum number of elements the slice can hold
	 *   before Go needs to allocate a new underlying array
	 * 
	 * Think of it like a container:
	 * - Length = how many items are currently in the container
	 * - Capacity = total size of the container
	 * 
	 * When you append beyond capacity, Go automatically:
	 * 1. Creates a new larger array (usually doubles the size)
	 * 2. Copies all elements to the new array
	 * 3. Updates the slice to point to the new array
	 */
	slice1 := make([]int, 3, 5) // length 3, capacity 5
	fmt.Printf("Length: %d, Capacity: %d\n", len(slice1), cap(slice1))
	fmt.Println("Slice:", slice1)

	
	// Demonstrating capacity behavior
	fmt.Println("\n--- Capacity Behavior Example ---")
	slice2 := make([]int, 0, 3) // empty slice with capacity 3
	fmt.Printf("Initial - Length: %d, Capacity: %d\n", len(slice2), cap(slice2))
	
	slice2 = append(slice2, 1)
	fmt.Printf("After append(1) - Length: %d, Capacity: %d\n", len(slice2), cap(slice2))
	
	slice2 = append(slice2, 2, 3)
	fmt.Printf("After append(2,3) - Length: %d, Capacity: %d\n", len(slice2), cap(slice2))
	
	// Now capacity is full, next append will trigger reallocation
	slice2 = append(slice2, 4)
	fmt.Printf("After append(4) - Length: %d, Capacity: %d (reallocated!)\n", len(slice2), cap(slice2))
	
	// Without specifying capacity, Go sets capacity = length
	slice3 := make([]int, 3) // length 3, capacity also 3
	fmt.Printf("\nmake([]int, 3) - Length: %d, Capacity: %d\n", len(slice3), cap(slice3))

	// Slicing operations (sub-slices)
	fmt.Println("\n=== Slicing Operations ===")
	numbers := []int{10, 20, 30, 40, 50, 60, 70}
	fmt.Println("Original:", numbers)
	fmt.Println("numbers[1:4]:", numbers[1:4])   // [20, 30, 40]
	fmt.Println("numbers[:3]:", numbers[:3])      // [10, 20, 30]
	fmt.Println("numbers[4:]:", numbers[4:])      // [50, 60, 70]
	fmt.Println("numbers[:]:", numbers[:])       // full slice copy

	// Copy function
	fmt.Println("\n=== Copy Function ===")
	source := []int{1, 2, 3, 4, 5}
	destination := make([]int, len(source))
	fmt.Println("destination",destination)
	// destination2:=make([]int,len(source))
	var destination2[]int
	copied2:=copy(destination2,source)
	fmt.Println("Destination2:", destination2,"copied2:",copied2)
	copied := copy(destination, source)
	fmt.Println("Source:", source)
	fmt.Println("Destination:", destination)
	fmt.Println("Elements copied:", copied)

	// Range iteration
	fmt.Println("\n=== Range Iteration ===")
	fruits := []string{"apple", "banana", "orange"}
	for index, value := range fruits {
		fmt.Printf("Index %d: %s\n", index, value)
	}
	for i,value:=range fruits{
		fmt.Println("Index:", i, "Value:", value)
	}
	// Iterate without index
	for _, value := range fruits {
		fmt.Println("Value:", value)
	}
	// Iterate with index only
	for index := range fruits {
		fmt.Println("Index:", index)
	}

	// Make function for slices
	fmt.Println("\n=== Make Function ===")
	slice4 := make([]int, 5)        // length and capacity both 5
	slice5 := make([]int, 3, 10)    // length 3, capacity 10
	fmt.Println("make([]int, 5):", slice4, "len:", len(slice4), "cap:", cap(slice4))
	fmt.Println("make([]int, 3, 10):", slice5, "len:", len(slice5), "cap:", cap(slice5))

	// Multi-dimensional slices
	fmt.Println("\n=== Multi-dimensional Slices ===")
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	matrix2:=[][] string{
		{"apple","banana","orange"},
		{"Kiwi","mango","pineapple"},
	}
	fmt.Println("Matrix2",matrix2[0][1])
	fmt.Println("Matrix:", matrix)
	fmt.Println("matrix[1][2]:", matrix[1][2]) // 6

	// Finding elements (manual search)
	fmt.Println("\n=== Finding Elements ===")
	searchSlice := []int{10, 20, 30, 40, 50}
	target := 30
	found := false
	index := -1
	for i, v := range searchSlice {
		if v == target {
			found = true
			index = i
			break
		}
	}
	if found {
		fmt.Printf("Found %d at index %d\n", target, index)
	} else {
		fmt.Printf("%d not found\n", target)
	}

	// Filtering elements
	fmt.Println("\n=== Filtering Elements ===")
	numbers2 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var evenNumbers []int
	for _, num := range numbers2 {
		if num%2 == 0 {
			evenNumbers = append(evenNumbers, num)
		}
	}
	fmt.Println("Original:", numbers2)
	fmt.Println("Even numbers:", evenNumbers)

	// Inserting at specific index
	fmt.Println("\n=== Inserting at Index ===")
	original := []int{1, 2, 4, 5}
	insertIndex := 2
	insertValue := 3
	// Insert at index 2
	result := append(original[:insertIndex], append([]int{insertValue}, original[insertIndex:]...)...)
	fmt.Println("Original:", original)
	fmt.Println("After inserting", insertValue, "at index", insertIndex, ":", result)

	// Deleting element at index
	fmt.Println("\n=== Deleting Element ===")
	slice6 := []int{1, 2, 3, 4, 5}
	deleteIndex := 2
	slice6 = append(slice6[:deleteIndex], slice6[deleteIndex+1:]...)
	fmt.Println("After deleting index", deleteIndex, ":", slice6)
}
