package main

import "fmt"

func main() {
	var num1, num2 float64
	var operator string
	fmt.Print("First number: ")
	_, err := fmt.Scan(&num1)
	if err != nil {
		fmt.Println("Invalid input, not a number!")
		return
	} else {
		fmt.Print("Second number: ")
	}
	_, err2 := fmt.Scan(&num2)
	if err2 != nil {
		fmt.Println("Invalid input, not a number!")
		return
	} else {
		fmt.Print("Enter operator: ")
	}
	fmt.Scanln(&operator)
	switch operator {
	case "+":
		{
			sum := num1 + num2
			if sum == float64(int(sum)) {
				fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, sum)
			} else {
				fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1+num2)
			}
		}
	case "-":
		{
			diff := num1 - num2
			if diff == float64(int(diff)) {
				fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, diff)
			} else {
				fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1-num2)
			}
		}
	case "*":
		{
			multiplier := num1 * num2
			if multiplier == float64(int(multiplier)) {
				fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, multiplier)
			} else {
				fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1*num2)
			}
		}
	case "/":
		{
			divider := num1 / num2
			if divider == float64(int(divider)) {
				fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, divider)
			} else {
				fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1/num2)
			}
		}
	default:
		{
			fmt.Println("Invalid operator")
		}
	}
}
