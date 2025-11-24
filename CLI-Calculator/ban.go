package main

import "fmt"

func main(){
var a, b float64
fmt.Scan(&a)
_, err := fmt.Scan(&a)
_, err2 := fmt.Scan(&b)
switch true {
case err != nil || err2 != nil: {
fmt.Print("invalid")
}
default: {
fmt.Print(a+b)
}
}
}

