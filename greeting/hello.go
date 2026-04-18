package hello
import "fmt"

func Greet(name string) string{
	message:= fmt.Sprintf("Hello, %v Welcome to Go", name)
	return message
}

func Knowing(name string, age int) string{
	message := fmt.Sprintf("Hello %v, I know you are %v years old", name, age)
	
	return message
}