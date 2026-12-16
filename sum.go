package main

import "fmt"

func main() {
	var first, second int

	fmt.Println("Enter two integers:")
	fmt.Scan(&first, &second)

	fmt.Println("Sum:", first+second)
	fmt.Println("Difference:", first-second)
	fmt.Println("Product:", first*second)
}
