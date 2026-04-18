package main

import (
	"fmt"
	"greeting/hello"
)

func main() {
	message := hello.Greet("Setemi")
	knowing := hello.Knowing("Setemi", 30)
	
	fmt.Println(message)
	fmt.Println(knowing)
}