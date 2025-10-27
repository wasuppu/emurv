package main

import (
	"unsafe"
)

var funcEmpty = func(*State, *Insn) {}

var funcs = []func(*State, *Insn){}

type ExitReason int

const (
	None ExitReason = iota
	DirectBranch
	IndirectBranch
	Interp
	Ecall
)

type State struct {
	exitReason ExitReason
	gpRegs     [32]uint64 // 32 general-purpose registers
	pc         uint64     // program counter
}

func (s *State) execBlockInterp() {
	var insn Insn
	for {
		data := *(*uint32)(unsafe.Pointer(uintptr(TO_HOST(s.pc))))
		insn.decode(data)

		funcs[insn.typ](s, &insn)
		s.gpRegs[zero] = 0

		if insn.cont {
			break
		}

		if insn.rvc {
			s.pc += 2
		} else {
			s.pc += 4
		}
	}
}
