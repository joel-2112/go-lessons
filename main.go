package main

import (
	"fmt"
	"os"
)

func main() {
	name := "Alice"
	fmt.Printf("Hello, %s!\n", name)

	args:=os.Args
	fmt.Printf("Command-line arguments: %v\n", args)
}