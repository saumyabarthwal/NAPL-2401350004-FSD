package main

import (
	"fmt"
)

func main() {
	var marks int
	// var a int = 68
	// b := strconv.Itoa(a)
	// fmt.Println(b)

	// s := "he`llo"

	// fmt.Println(len(s))
	// fmt.Println(len([]rune(s)))

	// for i, ch := range "Go!" {
	// 	if i == 0 {
	// 		continue
	// 	}
	// 	fmt.Println(i, string(ch))
	// }
	fmt.Print("Enter your marks: ")
    fmt.Scan(&marks)

	switch {

	case marks >=60:
		fmt.Println("First Divsion")
	
	case marks >=50 && marks<60
		fmt.Println("Second division")
	

	case marks >50{
		fmt.Println("Fail!")
		
	default:
		fmt.Println("Fail!")
	
	}
}


