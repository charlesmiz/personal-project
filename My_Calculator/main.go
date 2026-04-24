package main

import (
	"fmt"
)

func main() {

	for {
		fmt.Println("Select operations:")
		fmt.Println("1. Add")
		fmt.Println("2. Subtract")
		fmt.Println("3. Multiply")
		fmt.Println("4. Divide")
		fmt.Println("5. Exit")

		var choice int
		fmt.Scan(&choice)

		if choice > 5 || choice < 1 {
			fmt.Println("Invalid choice, use 1,2,3,4 or 5 and try again")
			continue
		}
		if choice == 5 {
			fmt.Println("Goodbye scholar, you've terminated the calculator")
			return
		}

		var x, y float64

		fmt.Println("Enter first number:")
		_, err := fmt.Scan(&x)
		if err != nil {
			fmt.Println("Invalid input!,please enter a number")
			fmt.Scanln()
			continue
		}

		fmt.Println("Enter second number:")
		_, err1 := fmt.Scan(&y)
		if err1 != nil {
			fmt.Println("Invalid input!,please enter a number")
			fmt.Scanln()
			continue
		}

		switch choice {
		case 1:
			add(x, y)
			continue
		case 2:
			Subtract(x, y)
		case 3:
			Multiply(x, y)
		case 4:
			Divide(x, y)
			continue
			//case 5:

		}

	}
}

func add(x, y float64) {
	fmt.Println("Result:", x+y)
}

func Subtract(x, y float64) {
	fmt.Println("Result:", x-y)
}

func Multiply(x, y float64) {
	fmt.Println("Result:", x*y)
}

func Divide(x, y float64) {
	fmt.Println("Result:", x/y)
}
