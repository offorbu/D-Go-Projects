package main

import "fmt"

func main() {
var num1, num2 float64
var operator string
fmt.Print("First number: ")
fmt.Scanln(&num1)
for n := 0; n <= 9; n++ {
if n != float64(int(num1)) {
fmt.Print("Second number")
}else {
fmt.Println("Invalid input")
}
}
fmt.Scanln(&num2)
if num2 >= 0 || num2 <= 9 {
fmt.Print("Enter operator: ")
} else {
fmt.Println("Invalid input")
}
fmt.Scanln(&operator)
switch operator {
case "+": {
sum := num1 + num2
if sum == float64(int(sum)) {
fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, sum)
} else {
fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1 + num2)
}
}
case "-": {
diff := num1 - num2
if diff == float64(int(diff)) {
fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, diff)
} else {
fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1 - num2)
}
}
case "*": {
multiplier := num1 * num2
if multiplier == float64(int(multiplier)) {
fmt.Printf("%.0f %s %.0f = %.0f\n", num1, operator, num2, multiplier)
} else {
fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, num1 * num2)
}
}
case "/": {
divider := num1 / num2
if divider == float64(int(divider)) {
fmt.Printf("%.0f %s %.0f = %.0f\n", num1,operator, num2, divider)
} else {
fmt.Printf("%.2f %s %.2f = %.2f\n", num1,operator, num2, num1 / num2)
}
}
default: {
fmt.Println("Invalid operator")
}
}
}
