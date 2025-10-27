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
	machine.setup(os.Args[1:])

	for {
		reason := machine.step()
		assert(reason == Ecall, "reason == Ecall")

		syscall := machine.state.gpRegs[a7]
		// fatal(fmt.Sprintln(syscall))
		ret := machine.doSyscall(syscall)
		machine.state.gpRegs[a0] = ret
	}
}
