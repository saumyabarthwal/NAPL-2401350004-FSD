package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {
 
	saumya := Student{
		Name:  "Saumya",
		Age:   20,
		Marks: 85.5,
	}
	// fmt.Println(saumya)

	fmt.Printf("Name of student: %s\n", saumya.Name)
	fmt.Printf("Age of student: %d\n", saumya.Age)
	fmt.Printf("Marks of student: %.2f\n", saumya.Marks)

}
