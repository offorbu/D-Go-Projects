package 

import "fmt"

func getInput()[3]string {
var input = [3]string{}
fmt.Println("Enter: ")
fmt.Scanln(&input)
return input
}

func validateNum() bool {
inputs:= getInput()
for  len(inputs) > 0 {
if inputs[0] >= 0 && inputs[0] <= 9 {
return true
} else {
fmt.Println("Invalid input.")
}
if inputs[2] >= 0 && inputs[2] <= 9 {
return true
} else {
return false
}
}
}
func validateOperator() bool {
input := getInput()
for len(input) > 0 {
if input[1] == "+" || input[1] == "-" || input[1] == "*" || input[1] == "/" {
return true
} else {
return false
} 
}
}
func validateInput() {
if ValidateNum ==  true && validateOperator == true {
fmt.Printf("%v %s %v", (getInput(input[0])), (getInput(input[1])), (getInput(input[2])))
} else {
fmt.Println("invalid input")
}
}
