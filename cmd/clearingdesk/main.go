package main

import (
	"fmt"
	"os"

	"example.com/trialmain/internal/window"
)

func main() {
	args := os.Args[1:]
	tail := window.LastN(args, 2)
	for _, s := range tail {
		fmt.Println(s)
	}
}
