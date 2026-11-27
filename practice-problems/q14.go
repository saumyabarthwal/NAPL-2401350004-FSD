package main

import "fmt"

// func sum(nums ...int) int {
// 	total := 0

// 	for _, n := range nums {
// 		total += n
// 	}

// 	return total
// }

// func main() {
// 	fmt.Println(sum(10, 20, 30))

// }

// type Celsius float64

// func (c Celsius) ToF() float64 {
// 	return float64(c)*1.8 + 32
// }

// func main() {
// 	var temp Celsius = 34.78
// 	fmt.Println(temp.ToF())
// }

func result(a, b, c int) (float64, bool) {
	avg := float64(a+b+c) / 3
	return avg, avg >= 40
}

func main() {
	avg, passed := result(50, 60, 70)

	fmt.Println("Average:", avg)
	fmt.Println("Passed:", passed)
}
