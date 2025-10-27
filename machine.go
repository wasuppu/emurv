package main

import (
	"fmt"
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
		m.state.exitReason = None
		m.state.execBlockInterp()
		assert(m.state.exitReason != None, "mm.state.exitReason != None")

		if m.state.exitReason == IndirectBranch ||
			m.state.exitReason == DirectBranch {
			m.state.pc = m.state.reenterPc
			continue
		}

		break
	}
	m.state.pc = m.state.reenterPc
	assert(m.state.exitReason == Ecall, "m.state.exitReason == Ecall")
	return Ecall
}

func (m *Machine) setup(args []string) {
	stackSize := uint64(32 * 1024 * 1024)
	stack := m.mmu.Alloc(stackSize)
	m.state.gpRegs[sp] = stack + stackSize

	m.state.gpRegs[sp] -= 8 // auxp
	m.state.gpRegs[sp] -= 8 // envp
	m.state.gpRegs[sp] -= 8 // argv end

	for i := len(args) - 1; i >= 0; i-- {
		arg := args[i]
		addr := m.mmu.Alloc(uint64(len(arg) + 1))
		mmuWrite(addr, []byte(arg))
		m.state.gpRegs[sp] -= 8
		mmuWritePointer(m.state.gpRegs[sp], &addr)
	}

	m.state.gpRegs[sp] -= 8
	argc := uint64(len(args))
	mmuWritePointer(m.state.gpRegs[sp], &argc)
}

func (m *Machine) getGPReg(reg GPRegType) uint64 {
	assert(reg >= 0 && reg < NumGPRegs, "reg >= 0 && reg < NumGPRegs")
	return m.state.gpRegs[reg]
}

func (m *Machine) setGPReg(reg GPRegType, data uint64) {
	assert(reg >= 0 && reg < NumGPRegs, "reg >= 0 && reg < NumGPRegs")
	m.state.gpRegs[reg] = data
}

func (m *Machine) doSyscall(n uint64) uint64 {
	f, ok := syscallTable[n]
	if !ok {
		fatal(fmt.Sprintf("unknown syscall: %d", n))
	}

	return f(m)
}
