package main

import (
	"fmt"
	"os"
)

func main() {
	start()
	var choice int

	_, err := fmt.Scanln(&choice)
	if err != nil {
		fmt.Println("Invalid input")
		os.Exit(1)
	}

	getOption(choice)
}
