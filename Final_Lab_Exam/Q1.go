package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	arr := make([]int, n)

	// Read elements into slice
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	// Print original slice
	fmt.Println("Original slice:", arr)

	// Reverse the slice in place
	for i := 0; i < n/2; i++ {
		arr[i], arr[n-1-i] = arr[n-1-i], arr[i]
	}

	fmt.Println("Reversed slice:", arr)

	// Find sum
	sum := 0
	for i := 0; i < n; i++ {
		sum += arr[i]
	}

	// Calculate average
	average := float64(sum) / float64(n)

	fmt.Printf("Sum: %d\n", sum)
	fmt.Printf("Average: %.2f\n", average)

	// Count even and odd numbers using map
	count := make(map[string]int)

	for i := 0; i < n; i++ {
		if arr[i]%2 == 0 {
			count["even"]++
		} else {
			count["odd"]++
		}
	}

	fmt.Println("Even count:", count["even"])
	fmt.Println("Odd count:", count["odd"])
}
