package main

var QUADRANT = func(data uint32) uint32 {
	return ((data) >> 0) & 0x3
}

type InsnType int

const (
	InsnAddi InsnType = iota
	NumInsns
)

type Insn struct {
	rd   int8
	rs1  int8
	rs2  int8
	imm  int32
	typ  InsnType
	rvc  bool
	cont bool
}

func (i Insn) decode(data uint32) {
	quadrant := QUADRANT(data)
	switch quadrant {
	case 0x0:
		fatal("unimplemented")
	case 0x1:
		fatal("unimplemented")
	case 0x2:
		fatal("unimplemented")
	case 0x3:
		fatal("unimplemented")
	default:
		fatal("unreachable")
	}
}
