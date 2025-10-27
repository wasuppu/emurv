package main

import (
	"log"
	"os"
)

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

func (m *Machine) step() ExitReason {
	for {
		m.state.execBlockInterp()

		if m.state.exitReason == IndirectBranch ||
			m.state.exitReason == DirectBranch {
			continue
		}

		break
	}
	assert(m.state.exitReason == Ecall, "m.state.exitReason == Ecall")
	return Ecall
}
