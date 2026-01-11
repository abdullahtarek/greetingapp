package main

import (
	"fmt"

	"github.com/abdullahtarek/greetingapp/greeter"
)

func main() {
	message := greeter.Hello("Service-A")
	fmt.Println(message)
	fmt.Println("I'm using greeter version:", greeter.Version)
}
