package main

import (
	"math"
	"unsafe"
)

var funcEmpty = func(*State, *Insn) {}

func func1[T int8 | int16 | int32 | int64 |
	uint8 | uint16 | uint32 | uint64](state *State, insn *Insn) {
	addr := state.gpRegs[insn.rs1] + uint64(insn.imm)

	state.gpRegs[insn.rd] = uint64(*(*T)(unsafe.Pointer(uintptr(TO_HOST(addr)))))
}

var funcLb = func1[int8]
var funcLh = func1[int16]

var funcLw = func1[int32]

var funcLd = func1[int64]
var funcLbu = func1[uint8]
var funcLhu = func1[uint16]
var funcLwu = func1[uint32]

func funcAddi(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 + uint64(imm)
}

func funcSlli(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 << (imm & 0x3f)
}

func funcSlti(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	n := uint64(0)
	if int64(rs1) < int64(imm) {
		n = 1
	}
	state.gpRegs[insn.rd] = n
}

func funcSltiu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	n := uint64(0)
	if uint64(rs1) < uint64(imm) {
		n = 1
	}
	state.gpRegs[insn.rd] = n
}

func funcXori(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 ^ uint64(imm)
}

func funcSrli(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 >> (imm & 0x3f)
}

func funcSrai(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = uint64(int64(rs1) >> (imm & 0x3f))
}

func funcOri(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 | uint64(imm)
}

func funcAndi(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = rs1 & uint64(imm)
}

func funcAddiw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = uint64(int32(rs1 + uint64(imm)))
}

func funcSlliw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = uint64(int32(rs1 << (imm & 0x1f)))
}

func funcSrliw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = uint64(int32(uint32(rs1) >> (imm & 0x1f)))
}

func funcSraiw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	imm := insn.imm
	state.gpRegs[insn.rd] = uint64(int32(rs1 >> (imm & 0x1f)))
}

func funcAuipc(state *State, insn *Insn) {
	val := state.pc + uint64(insn.imm)
	state.gpRegs[insn.rd] = val
}

func funcSb(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint8)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = uint8(rs2)
}

func funcSh(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint16)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = uint16(rs2)
}

func funcSw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint32)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = uint32(rs2)
}

func funcSd(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint64)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = rs2
}

func funcAdd(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 + rs2
}

func funcSll(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 << (rs2 & 0x3f)
}

func funcSlt(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	n := uint64(0)
	if int64(rs1) < int64(rs2) {
		n = 1
	}
	state.gpRegs[insn.rd] = n
}

func funcSltu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	n := uint64(0)
	if uint64(rs1) < uint64(rs2) {
		n = 1
	}
	state.gpRegs[insn.rd] = n
}

func funcXor(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 ^ rs2
}

func funcSrl(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 >> (rs2 & 0x3f)
}

func funcOr(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 | rs2
}

func funcAnd(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 & rs2
}

func funcMul(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 * rs2
}

func funcMulh(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = uint64(mulh(int64(rs1), int64(rs2)))
}

func funcMulhsu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = uint64(mulhsu(int64(rs1), int64(rs2)))
}

func funcMulhu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = mulhu(rs1, rs2)
}

func funcSub(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = rs1 - rs2
}

func funcSra(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	state.gpRegs[insn.rd] = uint64(int64(rs1) >> (rs2 & 0x3f))
}

func funcRemu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	if rs2 == 0 {
		state.gpRegs[insn.rd] = rs1
	} else {
		state.gpRegs[insn.rd] = rs1 % rs2
	}
}

func funcAddw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(rs1 + rs2))
}

func funcSllw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(rs1 << (rs2 & 0x1f)))
}

func funcSrlw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(uint32(rs1) >> (rs2 & 0x1f)))
}

func funcMulw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(rs1 * rs2))
}

func funcDivw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	if rs2 == 0 {
		state.gpRegs[insn.rd] = math.MaxUint64
	} else {
		state.gpRegs[insn.rd] = uint64(int32(int64(int32(rs1)) / int64(int32(rs2))))
	}
}

func funcDivuw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	if rs2 == 0 {
		state.gpRegs[insn.rd] = math.MaxUint64
	} else {
		state.gpRegs[insn.rd] = uint64(int32(uint32(rs1) / uint32(rs2)))
	}
}

func funcRemw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	if rs2 == 0 {
		state.gpRegs[insn.rd] = uint64(int32(rs1))
	} else {
		state.gpRegs[insn.rd] = uint64(int32(int64(int32(rs1)) % int64(int32(rs2))))
	}
}

func funcRemuw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	if rs2 == 0 {
		state.gpRegs[insn.rd] = uint64(int32(uint32(rs1)))
	} else {
		state.gpRegs[insn.rd] = uint64(int32(uint32(rs1) % uint32(rs2)))
	}
}

func funcSubw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(rs1 - rs2))
}

func funcSraw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	state.gpRegs[insn.rd] = uint64(int32(int32(rs1) >> (rs2 & 0x1f)))
}

func funcDiv(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	rd := uint64(0)
	if rs2 == 0 {
		rd = math.MaxUint64
	} else if rs1 == 1<<63 && rs2 == math.MaxUint64 {
		rd = 1 << 63
	} else {
		rd = uint64(int64(rs1) / int64(rs2))
	}
	state.gpRegs[insn.rd] = rd
}

func funcDivu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	rd := uint64(0)
	if rs2 == 0 {
		rd = math.MaxUint64
	} else {
		rd = rs1 / rs2
	}
	state.gpRegs[insn.rd] = rd
}

func funcRem(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	rd := uint64(0)
	if rs2 == 0 {
		rd = rs1
	} else if rs1 == 1<<63 && rs2 == math.MaxUint64 {
		rd = 0
	} else {
		rd = uint64(int64(rs1) % int64(rs2))
	}
	state.gpRegs[insn.rd] = rd
}

func funcLui(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(insn.imm)
}

func funcBeq(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)

	if rs1 == rs2 {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcBne(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)
	if rs1 != rs2 {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcBlt(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)

	if int64(rs1) < int64(rs2) {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcBge(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)

	if int64(rs1) >= int64(rs2) {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcBltu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)

	if rs1 < rs2 {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcBgeu(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]
	targetAddr := state.pc + uint64(insn.imm)

	if rs1 >= rs2 {
		state.pc = targetAddr
		state.reenterPc = targetAddr
		state.exitReason = DirectBranch
		insn.cont = true
	}
}

func funcJalr(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	if insn.rvc {
		state.gpRegs[insn.rd] = state.pc + 2
	} else {
		state.gpRegs[insn.rd] = state.pc + 4
	}
	state.exitReason = IndirectBranch
	state.reenterPc = (rs1 + uint64(insn.imm)) & ^uint64(1)
}

func funcJal(state *State, insn *Insn) {
	if insn.rvc {
		state.gpRegs[insn.rd] = state.pc + 2
	} else {
		state.gpRegs[insn.rd] = state.pc + 4
	}

	state.pc = state.pc + uint64(insn.imm)
	state.reenterPc = state.pc
	state.exitReason = DirectBranch
}

func funcEcall(state *State, insn *Insn) {
	state.exitReason = Ecall
	state.reenterPc = state.pc + 4
}

func func3(state *State, insn *Insn) {
	switch insn.csr {
	case int16(fflags):
		fallthrough
	case int16(frm):
		fallthrough
	case int16(fcsr):
		state.gpRegs[insn.rd] = 0
	default:
		fatal("unsupported csr")
	}
}

var funcCsrrw = func3
var funcCsrrs = func3
var funcCsrrc = func3
var funcCsrrwi = func3
var funcCsrrsi = func3
var funcCsrrci = func3

func funcFlw(state *State, insn *Insn) {
	addr := state.gpRegs[insn.rs1] + uint64(insn.imm)
	*state.fpRegs[insn.rd].V() = uint64(*(*uint32)(unsafe.Pointer(uintptr(TO_HOST(addr))))) | uint64(0xFFFFFFFF00000000)
}

func funcFld(state *State, insn *Insn) {
	addr := state.gpRegs[insn.rs1] + uint64(insn.imm)
	*state.fpRegs[insn.rd].V() = *(*uint64)(unsafe.Pointer(uintptr(TO_HOST(addr))))
}

func funcFsw(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint32)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = uint32(rs2)
}

func funcFsd(state *State, insn *Insn) {
	rs1 := state.gpRegs[insn.rs1]
	rs2 := state.gpRegs[insn.rs2]

	*(*uint64)(unsafe.Pointer(uintptr(TO_HOST(rs1 + uint64(insn.imm))))) = uint64(rs2)
}

func funcFmaddS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	rs3 := float32(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].F() = rs1*rs2 + rs3
}

func funcFmsubS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	rs3 := float32(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].F() = rs1*rs2 - rs3
}

func funcFnmsubS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	rs3 := float32(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].F() = -(rs1 * rs2) + rs3
}

func funcFnmaddS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	rs3 := float32(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].F() = -(rs1 * rs2) - rs3
}

func funcFmaddD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	rs3 := float64(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].D() = rs1*rs2 + rs3
}

func funcFmsubD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	rs3 := float64(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].D() = rs1*rs2 - rs3
}

func funcFnmsubD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	rs3 := float64(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].D() = -(rs1 * rs2) + rs3
}

func funcFnmaddD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	rs3 := float64(state.gpRegs[insn.rs3])
	*state.fpRegs[insn.rd].D() = -(rs1 * rs2) - rs3
}

func funcFaddS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = rs1 + rs2
}

func funcFsubS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = rs1 - rs2
}

func funcFmulS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = rs1 * rs2
}

func funcFdivS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = rs1 / rs2
}

func funcFsqrtS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	*state.fpRegs[insn.rd].F() = float32(math.Sqrt(float64(rs1)))
}

func funcFminS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = min(rs1, rs2)
}

func funcFmaxS(state *State, insn *Insn) {
	rs1 := float32(state.gpRegs[insn.rs1])
	rs2 := float32(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].F() = max(rs1, rs2)
}

func funcFaddD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = rs1 + rs2
}

func funcFsubD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = rs1 - rs2
}

func funcFmulD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = rs1 * rs2
}

func funcFdivD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = rs1 / rs2
}

func funcFsqrtD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	*state.fpRegs[insn.rd].D() = math.Sqrt(float64(rs1))
}

func funcFminD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = min(rs1, rs2)
}

func funcFmaxD(state *State, insn *Insn) {
	rs1 := float64(state.gpRegs[insn.rs1])
	rs2 := float64(state.gpRegs[insn.rs2])
	*state.fpRegs[insn.rd].D() = max(rs1, rs2)
}

func funcFsgnjS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].W()
	rs2 := *state.fpRegs[insn.rs2].W()

	*state.fpRegs[insn.rd].V() = uint64(fsgnj32(rs1, rs2, false, false)) | uint64(0xFFFFFFFF00000000)
}

func funcFsgnjnS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].W()
	rs2 := *state.fpRegs[insn.rs2].W()

	*state.fpRegs[insn.rd].V() = uint64(fsgnj32(rs1, rs2, true, false)) | uint64(0xFFFFFFFF00000000)
}

func funcFsgnjxS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].W()
	rs2 := *state.fpRegs[insn.rs2].W()

	*state.fpRegs[insn.rd].V() = uint64(fsgnj32(rs1, rs2, false, true)) | uint64(0xFFFFFFFF00000000)
}

func funcFsgnjD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].V()
	rs2 := *state.fpRegs[insn.rs2].V()

	*state.fpRegs[insn.rd].V() = fsgnj64(rs1, rs2, false, false)
}

func funcFsgnjnD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].V()
	rs2 := *state.fpRegs[insn.rs2].V()

	*state.fpRegs[insn.rd].V() = fsgnj64(rs1, rs2, true, false)
}

func funcFsgnjxD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].V()
	rs2 := *state.fpRegs[insn.rs2].V()

	*state.fpRegs[insn.rd].V() = fsgnj64(rs1, rs2, false, true)
}

func funcFcvtWS(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int32(math.Round(float64(*state.fpRegs[insn.rs1].F()))))
}

func funcFcvtWuS(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int32(uint32(math.Round(float64(*state.fpRegs[insn.rs1].F())))))
}

func funcFcvtWD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int32(math.Round(*state.fpRegs[insn.rs1].D())))
}

func funcFcvtWuD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int32(uint32(math.Round(*state.fpRegs[insn.rs1].D()))))
}

func funcFcvtSW(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].F() = float32(int32(state.gpRegs[insn.rs1]))
}

func funcFcvtSWu(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].F() = float32(uint32(state.gpRegs[insn.rs1]))
}

func funcFcvtDW(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].D() = float64(int32(state.gpRegs[insn.rs1]))
}

func funcFcvtDWu(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].D() = float64(uint32(state.gpRegs[insn.rs1]))
}

func funcFmvXW(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int32(*state.fpRegs[insn.rs1].W()))
}

func funcFmvWX(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].W() = uint32(state.gpRegs[insn.rs1])
}

func funcFmvXD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = *state.fpRegs[insn.rs1].V()
}

func funcFmvDX(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].V() = state.gpRegs[insn.rs1]
}

func funcFeqS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].F()
	rs2 := *state.fpRegs[insn.rs2].F()
	if rs1 == rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFltS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].F()
	rs2 := *state.fpRegs[insn.rs2].F()
	if rs1 < rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFleS(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].F()
	rs2 := *state.fpRegs[insn.rs2].F()
	if rs1 <= rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFeqD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].D()
	rs2 := *state.fpRegs[insn.rs2].D()
	if rs1 == rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFltD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].D()
	rs2 := *state.fpRegs[insn.rs2].D()
	if rs1 < rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFleD(state *State, insn *Insn) {
	rs1 := *state.fpRegs[insn.rs1].D()
	rs2 := *state.fpRegs[insn.rs2].D()
	if rs1 <= rs2 {
		state.gpRegs[insn.rd] = 1
	} else {
		state.gpRegs[insn.rd] = 0
	}
}

func funcFclassS(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(f32Classify(*state.fpRegs[insn.rs1].F()))
}

func funcFclassD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(f64Classify(*state.fpRegs[insn.rs1].D()))
}

func funcFcvtLS(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int64(math.Round(float64(*state.fpRegs[insn.rs1].F()))))
}

func funcFcvtLuS(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(math.Round(float64(*state.fpRegs[insn.rs1].F())))
}

func funcFcvtLD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(int64(math.Round(*state.fpRegs[insn.rs1].D())))
}

func funcFcvtLuD(state *State, insn *Insn) {
	state.gpRegs[insn.rd] = uint64(math.Round(*state.fpRegs[insn.rs1].D()))
}

func funcFcvtSL(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].F() = float32(int64(state.gpRegs[insn.rs1]))
}

func funcFcvtSLu(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].F() = float32(state.gpRegs[insn.rs1])
}

func funcFcvtDL(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].D() = float64(int64(state.gpRegs[insn.rs1]))
}

func funcFcvtDLu(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].D() = float64(state.gpRegs[insn.rs1])
}

func funcFcvtSD(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].F() = float32(*state.fpRegs[insn.rs1].D())
}

func funcFcvtDS(state *State, insn *Insn) {
	*state.fpRegs[insn.rd].D() = float64(*state.fpRegs[insn.rs1].F())
}

var funcs = []func(*State, *Insn){
	funcLb,
	funcLh,
	funcLw,
	funcLd,
	funcLbu,
	funcLhu,
	funcLwu,
	funcEmpty, // fence
	funcEmpty, // fence_i
	funcAddi,
	funcSlli,
	funcSlti,
	funcSltiu,
	funcXori,
	funcSrli,
	funcSrai,
	funcOri,
	funcAndi,
	funcAuipc,
	funcAddiw,
	funcSlliw,
	funcSrliw,
	funcSraiw,
	funcSb,
	funcSh,
	funcSw,
	funcSd,
	funcAdd,
	funcSll,
	funcSlt,
	funcSltu,
	funcXor,
	funcSrl,
	funcOr,
	funcAnd,
	funcMul,
	funcMulh,
	funcMulhsu,
	funcMulhu,
	funcDiv,
	funcDivu,
	funcRem,
	funcRemu,
	funcSub,
	funcSra,
	funcLui,
	funcAddw,
	funcSllw,
	funcSrlw,
	funcMulw,
	funcDivw,
	funcDivuw,
	funcRemw,
	funcRemuw,
	funcSubw,
	funcSraw,
	funcBeq,
	funcBne,
	funcBlt,
	funcBge,
	funcBltu,
	funcBgeu,
	funcJalr,
	funcJal,
	funcEcall,
	funcCsrrw,
	funcCsrrs,
	funcCsrrc,
	funcCsrrwi,
	funcCsrrsi,
	funcCsrrci,
	funcFlw,
	funcFsw,
	funcFmaddS,
	funcFmsubS,
	funcFnmsubS,
	funcFnmaddS,
	funcFaddS,
	funcFsubS,
	funcFmulS,
	funcFdivS,
	funcFsqrtS,
	funcFsgnjS,
	funcFsgnjnS,
	funcFsgnjxS,
	funcFminS,
	funcFmaxS,
	funcFcvtWS,
	funcFcvtWuS,
	funcFmvXW,
	funcFeqS,
	funcFltS,
	funcFleS,
	funcFclassS,
	funcFcvtSW,
	funcFcvtSWu,
	funcFmvWX,
	funcFcvtLS,
	funcFcvtLuS,
	funcFcvtSL,
	funcFcvtSLu,
	funcFld,
	funcFsd,
	funcFmaddD,
	funcFmsubD,
	funcFnmsubD,
	funcFnmaddD,
	funcFaddD,
	funcFsubD,
	funcFmulD,
	funcFdivD,
	funcFsqrtD,
	funcFsgnjD,
	funcFsgnjnD,
	funcFsgnjxD,
	funcFminD,
	funcFmaxD,
	funcFcvtSD,
	funcFcvtDS,
	funcFeqD,
	funcFltD,
	funcFleD,
	funcFclassD,
	funcFcvtWD,
	funcFcvtWuD,
	funcFcvtDW,
	funcFcvtDWu,
	funcFcvtLD,
	funcFcvtLuD,
	funcFmvXD,
	funcFcvtDL,
	funcFcvtDLu,
	funcFmvDX,
}

type csr int

const (
	fflags csr = 0x001
	frm    csr = 0x002
	fcsr   csr = 0x003
)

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
	reenterPc  uint64
	gpRegs     [NumGPRegs]uint64
	fpRegs     [NumFPRegs]FPReg
	pc         uint64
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
