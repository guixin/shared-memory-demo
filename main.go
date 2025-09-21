package main

import (
	"fmt"
	"os"

	"pers.gxing.com/sharedmemory/sharedmemory"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [producer|consumer]")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "producer":
		sharedmemory.Producer()
	case "consumer":
		sharedmemory.Consumer()
	default:
		fmt.Println("Unknown argument:", os.Args[1])
		fmt.Println("Usage: go run main.go [producer|consumer]")
		os.Exit(1)
	}
}
