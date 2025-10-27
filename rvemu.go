package main

import (
	"fmt"
	"os"
)

func fatal(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}

func assert(cond bool, msg string) {
	if !cond {
		panic(fmt.Sprintf("Assertion `%s` failed", msg))
	}
}

func main() {
	if len(os.Args) < 1 {
		return
	}

	machine := &Machine{}
	machine.loadProgram(os.Args[1])
	for range NumInsns {
		funcs = append(funcs, funcEmpty)
	}
	for {
		reason := machine.step()
		assert(reason == Ecall, "reason == Ecall")
	}
}
