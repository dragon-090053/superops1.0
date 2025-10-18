package main

import "fmt"

func main() {
	var name [5]string
	name[0] = "prince"
	name[2] = "akash"
	fmt.Println("names of person is :", name)

	//2.
	var numbers = [5]int{1, 2, 3, 4, 5}
	fmt.Println("the numbers is ", numbers[2])

	// array lenght

	fmt.Println("lenght of numbers array is ", len(numbers))

	var price [5]string
	fmt.Println("the price is ", price)
	fmt.Printf("the print arrya is %q", price)
	var names [6]string
	names[0] = "abhishek"
	names[2] = "akkay"
	fmt.Println("the names is ", names[2])
	fmt.Println("the lenght of names", len(names))

}
