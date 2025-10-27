package main

import (
	"fmt"
	"os"
)

func fatal(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 1 {
		return
	}

	machine := &Machine{}
	machine.loadProgram(os.Args[1])

	reason := machine.step()
	fmt.Println(reason)
}
