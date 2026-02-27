package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	log.SetPrefix("greetings is: ")
	log.SetFlags(0)

	//get a greetings message and print it
	message, err := greetings.Hello("")

	// if error occured print it and exit program
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)
}
