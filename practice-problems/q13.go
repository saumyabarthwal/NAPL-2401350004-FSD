package main

import "fmt"

func main() {
	var marks int

	fmt.Print("Enter your marks: ")
	fmt.Scan(&marks)

	switch {
	case marks >= 60:
		fmt.Println("First Division")

	case marks >= 50 && marks < 60:
		fmt.Println("Second Division")

	default:
		fmt.Println("Fail!")
	}
}
