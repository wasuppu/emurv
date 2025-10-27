package main

import (
	"fmt"
	"log"
	"os"
	"unsafe"
)

type State struct {
	gpRegs [32]uint64 // 32 general-purpose registers
	pc     uint64     // program counter
}

type Machine struct {
	state State
	mmu   Mmu
}

func (m *Machine) loadProgram(prog string) {
	file, err := os.Open(prog)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	err = m.mmu.loadElf(file)
	if err != nil {
		log.Fatal(err)
	}

	m.state.pc = m.mmu.entry
}

func main() {
	if len(os.Args) < 1 {
		return
	}

	machine := &Machine{}
	machine.loadProgram(os.Args[1])
	fmt.Printf("entry: %x\n", machine.mmu.entry)
	fmt.Printf("host entry: %x\n", TO_HOST(machine.mmu.entry))
	fmt.Printf("host alloc: %x\n", machine.mmu.hostAlloc)
	fmt.Printf("machine address: %p\n", unsafe.Pointer(machine))
}
