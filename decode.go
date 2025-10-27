package main

import "fmt"

type InsnType int

const (
	InsnLb InsnType = iota
	InsnLh
	InsnLw
	InsnLd
	InsnLbu
	InsnLhu
	InsnLwu
	InsnFence
	InsnFenceI
	InsnAddi
	InsnSlli
	InsnSlti
	InsnSltiu
	InsnXori
	InsnSrli
	InsnSrai
	insnOri
	InsnAndi
	InsnAuipc
	InsnAddiw
	InsnSlliw
	InsnSrliw
	InsnSraiw
	InsnSb
	InsnSh
	InsnSw
	InsnSd
	InsnAdd
	InsnSll
	InsnSlt
	InsnSltu
	InsnXor
	InsnSrl
	insnOr
	InsnAnd
	insnMul
	insnMulh
	insnMulhsu
	insnMulhu
	InsnDiv
	InsnDivu
	InsnRem
	InsnRemu
	InsnSub
	InsnSra
	InsnLui
	InsnAddw
	InsnSllw
	InsnSrlw
	insnMulw
	InsnDivw
	InsnDivuw
	InsnRemw
	InsnRemuw
	InsnSubw
	InsnSraw
	InsnBeq
	InsnBne
	InsnBlt
	InsnBge
	InsnBltu
	InsnBgeu
	InsnJalr
	InsnJal
	insnEcall
	InsnCsrrc
	InsnCsrrci
	InsnCsrrs
	InsnCsrrsi
	InsnCsrrw
	InsnCsrrwi
	InsnFlw
	InsnFsw
	InsnFmaddS
	InsnFmsubS
	InsnFnmsubS
	InsnFnmaddS
	InsnFaddS
	InsnFsubS
	InsnFmulS
	InsnFdivS
	InsnFsqrtS
	InsnFsgnjS
	InsnFsgnjnS
	InsnFsgnjxS
	InsnFminS
	InsnFmaxS
	InsnFcvtWS
	InsnFcvtWuS
	InsnFmvXW
	InsnFeqS
	InsnFltS
	InsnFleS
	InsnFclassS
	InsnFcvtSW
	InsnFcvtSWu
	InsnFmvWX
	InsnFcvtLS
	InsnFcvtLuS
	InsnFcvtSL
	InsnFcvtSLu
	InsnFld
	InsnFsd
	InsnFmaddD
	InsnFmsubD
	InsnFnmsubD
	InsnFnmaddD
	InsnFaddD
	InsnFsubD
	InsnFmulD
	InsnFdivD
	InsnFsqrtD
	InsnFsgnjD
	InsnFsgnjnD
	InsnFsgnjxD
	InsnFminD
	InsnFmaxD
	InsnFcvtSD
	InsnFcvtDS
	InsnFeqD
	InsnFltD
	InsnFleD
	InsnFclassD
	InsnFcvtWD
	InsnFcvtWuD
	InsnFcvtDW
	InsnFcvtDWu
	InsnFcvtLD
	InsnFcvtLuD
	InsnFmvXD
	InsnFcvtDL
	InsnFcvtDLu
	InsnFmvDX
	NumInsns
)

var QUADRANT = func(data uint32) uint32 { return ((data) >> 0) & 0x3 }

/**
 * normal types
 */
var OPCODE = func(data uint32) uint32 { return ((data) >> 2) & 0x1f }
var RD = func(data uint32) int8 { return int8(((data) >> 7) & 0x1f) }
var RS1 = func(data uint32) int8 { return int8(((data) >> 15) & 0x1f) }
var RS2 = func(data uint32) int8 { return int8(((data) >> 20) & 0x1f) }
var RS3 = func(data uint32) int8 { return int8(((data) >> 27) & 0x1f) }
var FUNCT2 = func(data uint32) uint32 { return ((data) >> 25) & 0x3 }
var FUNCT3 = func(data uint32) uint32 { return ((data) >> 12) & 0x7 }
var FUNCT7 = func(data uint32) uint32 { return ((data) >> 25) & 0x7f }
var IMM116 = func(data uint32) uint32 { return ((data) >> 26) & 0x3f }

func insnUTypeRead(data uint32) Insn {
	return Insn{
		imm: int32(data & 0xfffff000),
		rd:  RD(data),
	}
}

func insnITypeRead(data uint32) Insn {
	return Insn{
		imm: int32(data) >> 20,
		rs1: RS1(data),
		rd:  RD(data),
	}
}

func insnJTypeRead(data uint32) Insn {
	imm20 := (data >> 31) & 0x1
	imm101 := (data >> 21) & 0x3ff
	imm11 := (data >> 20) & 0x1
	imm1912 := (data >> 12) & 0xff

	imm := int32((imm20 << 20) | (imm1912 << 12) | (imm11 << 11) | (imm101 << 1))
	imm = (imm << 11) >> 11

	return Insn{
		imm: int32(imm),
		rd:  RD(data),
	}
}

func insnBTypeRead(data uint32) Insn {
	imm12 := (data >> 31) & 0x1
	imm105 := (data >> 25) & 0x3f
	imm41 := (data >> 8) & 0xf
	imm11 := (data >> 7) & 0x1

	imm := int32((imm12 << 12) | (imm11 << 11) | (imm105 << 5) | (imm41 << 1))
	imm = (imm << 19) >> 19

	return Insn{
		imm: int32(imm),
		rs1: RS1(data),
		rs2: RS2(data),
	}
}

func insnRTypeRead(data uint32) Insn {
	return Insn{
		rs1: RS1(data),
		rs2: RS2(data),
		rd:  RD(data),
	}
}

func insnSTypeRead(data uint32) Insn {
	imm115 := (data >> 25) & 0x7f
	imm40 := (data >> 7) & 0x1f

	imm := int32((imm115 << 5) | imm40)
	imm = (imm << 20) >> 20

	return Insn{
		imm: int32(imm),
		rs1: RS1(data),
		rs2: RS2(data),
	}
}

func insnCSRTypeRead(data uint32) Insn {
	return Insn{
		csr: int16(data >> 20),
		rs1: RS1(data),
		rd:  RD(data),
	}
}

func insnFPRTypeRead(data uint32) Insn {
	return Insn{
		rs1: RS1(data),
		rs2: RS2(data),
		rs3: RS3(data),
		rd:  RD(data),
	}
}

var COPCODE = func(data uint32) uint32 { return ((data) >> 13) & 0x7 }
var CFUNCT1 = func(data uint32) uint32 { return ((data) >> 12) & 0x1 }
var CFUNCT2LOW = func(data uint32) uint32 { return ((data) >> 5) & 0x3 }
var CFUNCT2HIGH = func(data uint32) uint32 { return ((data) >> 10) & 0x3 }
var RP1 = func(data uint32) int8 { return int8(((data) >> 7) & 0x7) }
var RP2 = func(data uint32) int8 { return int8(((data) >> 2) & 0x7) }
var RC1 = func(data uint32) int8 { return int8(((data) >> 7) & 0x1f) }
var RC2 = func(data uint32) int8 { return int8(((data) >> 2) & 0x1f) }

func insnCATypeRead(data uint32) Insn {
	return Insn{
		rd:  RP1(data) + 8,
		rs2: RP2(data) + 8,
		rvc: true,
	}
}

func insnCRTypeRead(data uint32) Insn {
	return Insn{
		rs1: RC1(data),
		rs2: RC2(data),
		rvc: true,
	}
}

func insnCITypeRead(data uint32) Insn {
	imm40 := (data >> 2) & 0x1f
	imm5 := (data >> 12) & 0x1
	imm := int32((imm5 << 5) | imm40)
	imm = (imm << 26) >> 26

	return Insn{
		imm: imm,
		rd:  RC1(data),
		rvc: true,
	}
}

func insnCITypeRead2(data uint32) Insn {
	imm86 := (data >> 2) & 0x7
	imm43 := (data >> 5) & 0x3
	imm5 := (data >> 12) & 0x1

	imm := int32((imm86 << 6) | (imm43 << 3) | (imm5 << 5))

	return Insn{
		imm: imm,
		rd:  RC1(data),
		rvc: true,
	}
}

func insnCITypeRead3(data uint32) Insn {
	imm5 := (data >> 2) & 0x1
	imm87 := (data >> 3) & 0x3
	imm6 := (data >> 5) & 0x1
	imm4 := (data >> 6) & 0x1
	imm9 := (data >> 12) & 0x1

	imm := int32((imm5 << 5) | (imm87 << 7) | (imm6 << 6) | (imm4 << 4) | (imm9 << 9))
	imm = (imm << 22) >> 22

	return Insn{
		imm: imm,
		rd:  RC1(data),
		rvc: true,
	}
}

func insnCITypeRead4(data uint32) Insn {
	imm5 := (data >> 12) & 0x1
	imm42 := (data >> 4) & 0x7
	imm76 := (data >> 2) & 0x3

	imm := int32((imm5 << 5) | (imm42 << 2) | (imm76 << 6))

	return Insn{
		imm: imm,
		rd:  RC1(data),
		rvc: true,
	}
}

func insnCITypeRead5(data uint32) Insn {
	imm1612 := (data >> 2) & 0x1f
	imm17 := (data >> 12) & 0x1

	imm := int32((imm1612 << 12) | (imm17 << 17))
	imm = (imm << 14) >> 14

	return Insn{
		imm: imm,
		rd:  RC1(data),
		rvc: true,
	}
}

func insnCBTypeRead(data uint32) Insn {
	imm5 := (data >> 2) & 0x1
	imm21 := (data >> 3) & 0x3
	imm76 := (data >> 5) & 0x3
	imm43 := (data >> 10) & 0x3
	imm8 := (data >> 12) & 0x1

	imm := int32((imm8 << 8) | (imm76 << 6) | (imm5 << 5) | (imm43 << 3) | (imm21 << 1))
	imm = (imm << 23) >> 23

	return Insn{
		imm: imm,
		rs1: RP1(data) + 8,
		rvc: true,
	}
}

func insnCBTypeRead2(data uint32) Insn {
	imm40 := (data >> 2) & 0x1f
	imm5 := (data >> 12) & 0x1

	imm := int32((imm5 << 5) | imm40)
	imm = (imm << 26) >> 26

	return Insn{
		imm: imm,
		rd:  RP1(data) + 8,
		rvc: true,
	}
}

func insnCSTypeRead(data uint32) Insn {
	imm76 := (data >> 5) & 0x3
	imm53 := (data >> 10) & 0x7

	imm := int32((imm76 << 6) | (imm53 << 3))

	return Insn{
		imm: imm,
		rs1: RP1(data) + 8,
		rs2: RP2(data) + 8,
		rvc: true,
	}
}

func insnCSTypeRead2(data uint32) Insn {
	imm6 := (data >> 5) & 0x1
	imm2 := (data >> 6) & 0x1
	imm53 := (data >> 10) & 0x7

	imm := int32((imm6 << 6) | (imm2 << 2) | (imm53 << 3))

	return Insn{
		imm: imm,
		rs1: RP1(data) + 8,
		rs2: RP2(data) + 8,
		rvc: true,
	}
}

func insnCJTypeRead(data uint32) Insn {
	imm5 := (data >> 2) & 0x1
	imm31 := (data >> 3) & 0x7
	imm7 := (data >> 6) & 0x1
	imm6 := (data >> 7) & 0x1
	imm10 := (data >> 8) & 0x1
	imm98 := (data >> 9) & 0x3
	imm4 := (data >> 11) & 0x1
	imm11 := (data >> 12) & 0x1

	imm := int32((imm5 << 5) | (imm31 << 1) | (imm7 << 7) | (imm6 << 6) |
		(imm10 << 10) | (imm98 << 8) | (imm4 << 4) | (imm11 << 11))
	imm = (imm << 20) >> 20

	return Insn{
		imm: imm,
		rvc: true,
	}
}

func insnCLTypeRead(data uint32) Insn {
	imm6 := (data >> 5) & 0x1
	imm2 := (data >> 6) & 0x1
	imm53 := (data >> 10) & 0x7

	imm := int32((imm6 << 6) | (imm2 << 2) | (imm53 << 3))

	return Insn{
		imm: imm,
		rs1: RP1(data) + 8,
		rd:  RP2(data) + 8,
		rvc: true,
	}
}

func insnCLTypeRead2(data uint32) Insn {
	imm76 := (data >> 5) & 0x3
	imm53 := (data >> 10) & 0x7

	imm := int32((imm76 << 6) | (imm53 << 3))

	return Insn{
		imm: imm,
		rs1: RP1(data) + 8,
		rd:  RP2(data) + 8,
		rvc: true,
	}
}

func insnCSSTypeRead(data uint32) Insn {
	imm86 := (data >> 7) & 0x7
	imm53 := (data >> 10) & 0x7

	imm := int32((imm86 << 6) | (imm53 << 3))

	return Insn{
		imm: imm,
		rs2: RC2(data),
		rvc: true,
	}
}

func insnCSSTypeRead2(data uint32) Insn {
	imm76 := (data >> 7) & 0x3
	imm52 := (data >> 9) & 0xf

	imm := int32((imm76 << 6) | (imm52 << 2))

	return Insn{
		imm: imm,
		rs2: RC2(data),
		rvc: true,
	}
}

func insnCIWTypeRead(data uint32) Insn {
	imm3 := (data >> 5) & 0x1
	imm2 := (data >> 6) & 0x1
	imm96 := (data >> 7) & 0xf
	imm54 := (data >> 11) & 0x3

	imm := int32((imm3 << 3) | (imm2 << 2) | (imm96 << 6) | (imm54 << 4))

	return Insn{
		imm: imm,
		rd:  RP2(data) + 8,
		rvc: true,
	}
}

type Insn struct {
	rd   int8
	rs1  int8
	rs2  int8
	rs3  int8
	imm  int32
	csr  int16
	typ  InsnType
	rvc  bool
	cont bool
}

func (i *Insn) decode(data uint32) {
	quadrant := QUADRANT(data)
	switch quadrant {
	case 0x0:
		copcode := COPCODE(data)

		switch copcode {
		case 0x0: /* C.ADDI4SPN */
			*i = insnCIWTypeRead(data)
			i.rs1 = int8(sp)
			i.typ = InsnAddi
			assert(i.imm != 0, "i.imm!=0")
			return
		case 0x1: /* C.FLD */
			*i = insnCLTypeRead2(data)
			i.typ = InsnFld
			return
		case 0x2: /* C.LW */
			*i = insnCLTypeRead(data)
			i.typ = InsnLw
			return
		case 0x3: /* C.LD */
			*i = insnCLTypeRead2(data)
			i.typ = InsnLd
		case 0x5: /* C.FSD */
			*i = insnCSTypeRead(data)
			i.typ = InsnFsd
			return
		case 0x6: /* C.SW */
			*i = insnCSTypeRead2(data)
			i.typ = InsnSw
			return
		case 0x7: /* C.SD */
			*i = insnCSTypeRead(data)
			i.typ = InsnSd
			return
		default:
			fmt.Printf("data: %x\n", data)
			fatal("unimplemented")
		}
	case 0x1:
		copcode := COPCODE(data)

		switch copcode {
		case 0x0: /* C.ADDI */
			*i = insnCITypeRead(data)
			i.rs1 = i.rd
			i.typ = InsnAddi
			return
		case 0x1: /* C.ADDIW */
			*i = insnCITypeRead(data)
			assert(i.rd != 0, ".rd != 0")
			i.rs1 = i.rd
			i.typ = InsnAddiw
			return
		case 0x2: /* C.LI */
			*i = insnCITypeRead(data)
			i.rs1 = int8(zero)
			i.typ = InsnAddi
			return
		case 0x3:
			rd := RC1(data)
			if rd == 2 { /* C.ADDI16SP */
				*i = insnCITypeRead3(data)
				assert(i.imm != 0, "i.imm != 0")
				i.rs1 = i.rd
				i.typ = InsnAddi
				return
			} else { /* C.LUI */
				*i = insnCITypeRead5(data)
				assert(i.imm != 0, "i.imm != 0")
				i.typ = InsnLui
				return
			}
		case 0x4:
			cfunct2high := CFUNCT2HIGH(data)

			switch cfunct2high {
			case 0x0: /* C.SRLI */
				fallthrough
			case 0x1: /* C.SRAI */
				fallthrough
			case 0x2: /* C.ANDI */
				*i = insnCBTypeRead2(data)
				i.rs1 = i.rd

				if cfunct2high == 0x0 {
					i.typ = InsnSrli
				} else if cfunct2high == 0x1 {
					i.typ = InsnSrai
				} else {
					i.typ = InsnAndi
				}
				return
			case 0x3:
				cfunct1 := CFUNCT1(data)

				switch cfunct1 {
				case 0x0:
					cfunct2low := CFUNCT2LOW(data)

					*i = insnCATypeRead(data)
					i.rs1 = i.rd

					switch cfunct2low {
					case 0x0: /* C.SUB */
						i.typ = InsnSub
						return
					case 0x1: /* C.XOR */
						i.typ = InsnXor
						return
					case 0x2: /* C.OR */
						i.typ = insnOr
						return
					case 0x3: /* C.AND */
						i.typ = InsnAnd
						return
					default:
						fatal("unreachable")
					}
				case 0x1:
					cfunct2low := CFUNCT2LOW(data)

					*i = insnCATypeRead(data)
					i.rs1 = i.rd

					switch cfunct2low {
					case 0x0: /* C.SUBW */
						i.typ = InsnSubw
						return
					case 0x1: /* C.ADDW */
						i.typ = InsnAddw
						return
					default:
						fatal("unreachable")
					}
				default:
					fatal("unreachable")
				}
			default:
				fatal("unreachable")
			}
		case 0x5: /* C.J */
			*i = insnCJTypeRead(data)
			i.rd = int8(zero)
			i.typ = InsnJal
			i.cont = true
			return
		case 0x6: /* C.BEQZ */
			fallthrough
		case 0x7: /* C.BNEZ */
			*i = insnCBTypeRead(data)
			i.rs2 = int8(zero)
			if copcode == 0x6 {
				i.typ = InsnBeq
			} else {
				i.typ = InsnBne
			}
			return
		default:
			fatal("unrecognized copcode")
		}
	case 0x2:
		copcode := COPCODE(data)

		switch copcode {
		case 0x0: /* C.SLLI */
			*i = insnCITypeRead(data)
			i.rs1 = i.rd
			i.typ = InsnSlli
			return
		case 0x1: /* C.FLDSP */
			*i = insnCITypeRead2(data)
			i.rs1 = int8(sp)
			i.typ = InsnFld
			return
		case 0x2: /* C.LWSP */
			*i = insnCITypeRead4(data)
			assert(i.rd != 0, "i.rd != 0")
			i.rs1 = int8(sp)
			i.typ = InsnLw
			return
		case 0x3: /* C.LDSP */
			*i = insnCITypeRead2(data)
			assert(i.rd != 0, "i.rd != 0")
			i.rs1 = int8(sp)
			i.typ = InsnLd
			return
		case 0x4:
			cfunct1 := CFUNCT1(data)

			switch cfunct1 {
			case 0x0:
				*i = insnCRTypeRead(data)

				if i.rs2 == 0 { /* C.JR */
					assert(i.rs1 != 0, "i.rs1 != 0")
					i.rd = int8(zero)
					i.typ = InsnJalr
					i.cont = true
				} else { /* C.MV */
					i.rd = i.rs1
					i.rs1 = int8(zero)
					i.typ = InsnAdd
				}
				return
			case 0x1:
				*i = insnCRTypeRead(data)
				if i.rs1 == 0 && i.rs2 == 0 { /* C.EBREAK */
					fatal("unimplemented")
				} else if i.rs2 == 0 { /* C.JALR */
					i.rd = int8(ra)
					i.typ = InsnJalr
					i.cont = true
				} else { /* C.ADD */
					i.rd = i.rs1
					i.typ = InsnAdd
				}
				return
			}
		case 0x5: /* C.FSDSP */
			*i = insnCSSTypeRead(data)
			i.rs1 = int8(sp)
			i.typ = InsnFsd
			return
		case 0x6: /* C.SWSP */
			*i = insnCSSTypeRead2(data)
			i.rs1 = int8(sp)
			i.typ = InsnSw
			return
		case 0x7: /* C.SDSP */
			*i = insnCSSTypeRead(data)
			i.rs1 = int8(sp)
			i.typ = InsnSd
			return
		default:
			fatal("unrecognized copcode")
		}
	case 0x3:
		opcode := OPCODE(data)
		switch opcode {
		case 0x0:
			funct3 := FUNCT3(data)

			*i = insnITypeRead(data)
			switch funct3 {
			case 0x0: /* LB */
				i.typ = InsnLb
				return
			case 0x1: /* LH */
				i.typ = InsnLh
				return
			case 0x2: /* LW */
				i.typ = InsnLw
				return
			case 0x3: /* LD */
				i.typ = InsnLd
				return
			case 0x4: /* LBU */
				i.typ = InsnLbu
				return
			case 0x5: /* LHU */
				i.typ = InsnLhu
				return
			case 0x6: /* LWU */
				i.typ = InsnLwu
				return
			default:
				fatal("unreachable")
			}
		case 0x1:
			funct3 := FUNCT3(data)
			*i = insnITypeRead(data)
			switch funct3 {
			case 0x2: /* FLW */
				i.typ = InsnFlw
				return
			case 0x3: /* FLD */
				i.typ = InsnFld
				return
			default:
				fatal("unreachable")
			}
		case 0x3:
			funct3 := FUNCT3(data)
			switch funct3 {
			case 0x0: /* FENCE */
				*i = Insn{}
				i.typ = InsnFence
				return
			case 0x1:
				*i = Insn{}
				i.typ = InsnFenceI
				return
			default:
				fatal("unreachable")
			}
		case 0x4:
			funct3 := FUNCT3(data)

			*i = insnITypeRead(data)
			switch funct3 {
			case 0x0: /* ADDI */
				i.typ = InsnAddi
				return
			case 0x1:
				imm116 := IMM116(data)
				if imm116 == 0 { /* SLLI */
					i.typ = InsnSlli
				} else {
					fatal("unreachable")
				}
				return
			case 0x2: /* SLTI */
				i.typ = InsnSlti
				return
			case 0x3: /* SLTIU */
				i.typ = InsnSltiu
				return
			case 0x4: /* XORI */
				i.typ = InsnXori
				return
			case 0x5:
				imm116 := IMM116(data)

				if imm116 == 0x0 { /* SRLI */
					i.typ = InsnSrli
				} else if imm116 == 0x10 { /* SRAI */
					i.typ = InsnSrai
				} else {
					fatal("unreachable")
				}
				return
			case 0x6: /* ORI */
				i.typ = insnOri
				return
			case 0x7: /* ANDI */
				i.typ = InsnAndi
				return
			default:
				fatal("unrecognized funct3")
			}
		case 0x5: /* AUIPC */
			*i = insnUTypeRead(data)
			i.typ = InsnAuipc
			return
		case 0x6:
			funct3 := FUNCT3(data)
			funct7 := FUNCT7(data)

			*i = insnITypeRead(data)
			switch funct3 {
			case 0x0: /* ADDIW */
				i.typ = InsnAddiw
				return
			case 0x1: /* SLLIW */
				assert(funct7 == 0, "funct7 == 0")
				i.typ = InsnSlliw
				return
			case 0x5:
				switch funct7 {
				case 0x0: /* SRLIW */
					i.typ = InsnSrliw
					return
				case 0x20: /* SRAIW */
					i.typ = InsnSraiw
					return
				default:
					fatal("unreachable")
				}
			default:
				fatal("unreachable")
			}
		case 0x8:
			funct3 := FUNCT3(data)

			*i = insnSTypeRead(data)
			switch funct3 {
			case 0x0: /* SB */
				i.typ = InsnSb
				return
			case 0x1: /* SH */
				i.typ = InsnSh
				return
			case 0x2: /* SW */
				i.typ = InsnSw
				return
			case 0x3: /* SD */
				i.typ = InsnSd
				return
			default:
				fatal("unreachable")
			}
		case 0x9:
			funct3 := FUNCT3(data)

			*i = insnSTypeRead(data)
			switch funct3 {
			case 0x2: /* FSW */
				i.typ = InsnFsw
				return
			case 0x3: /* FSD */
				i.typ = InsnFsd
				return
			default:
				fatal("unreachable")
			}
		case 0xc:
			*i = insnRTypeRead(data)

			funct3 := FUNCT3(data)
			funct7 := FUNCT7(data)

			switch funct7 {
			case 0x0:
				switch funct3 {
				case 0x0: /* ADD */
					i.typ = InsnAdd
					return
				case 0x1: /* SLL */
					i.typ = InsnSll
					return
				case 0x2: /* SLT */
					i.typ = InsnSlt
					return
				case 0x3: /* SLTU */
					i.typ = InsnSltu
					return
				case 0x4: /* XOR */
					i.typ = InsnXor
					return
				case 0x5: /* SRL */
					i.typ = InsnSrl
					return
				case 0x6: /* OR */
					i.typ = insnOr
					return
				case 0x7: /* AND */
					i.typ = InsnAnd
					return
				default:
					fatal("unreachable")
				}
			case 0x1:
				switch funct3 {
				case 0x0: /* MUL */
					i.typ = insnMul
					return
				case 0x1: /* MULH */
					i.typ = insnMulh
					return
				case 0x2: /* MULHSU */
					i.typ = insnMulhsu
					return
				case 0x3: /* MULHU */
					i.typ = insnMulhu
					return
				case 0x4: /* DIV */
					i.typ = InsnDiv
					return
				case 0x5: /* DIVU */
					i.typ = InsnDivu
					return
				case 0x6: /* REM */
					i.typ = InsnRem
					return
				case 0x7: /* REMU */
					i.typ = InsnRemu
					return
				default:
					fatal("unreachable")
				}
			case 0x20:
				switch funct3 {
				case 0x0: /* SUB */
					i.typ = InsnSub
					return
				case 0x5: /* SRA */
					i.typ = InsnSra
					return
				default:
					fatal("unreachable")
				}
			default:
				fatal("unreachable")
			}
		case 0xd: /* LUI */
			*i = insnUTypeRead(data)
			i.typ = InsnLui
			return
		case 0xe:
			*i = insnRTypeRead(data)

			funct3 := FUNCT3(data)
			funct7 := FUNCT7(data)

			switch funct7 {
			case 0x0:
				switch funct3 {
				case 0x0: /* ADDW */
					i.typ = InsnAddw
					return
				case 0x1: /* SLLW */
					i.typ = InsnSllw
					return
				case 0x5: /* SRLW */
					i.typ = InsnSrlw
					return
				default:
					fatal("unreachable")
				}
			case 0x1:
				switch funct3 {
				case 0x0: /* MULW */
					i.typ = insnMulw
					return
				case 0x4: /* DIVW */
					i.typ = InsnDivw
					return
				case 0x5: /* DIVUW */
					i.typ = InsnDivuw
					return
				case 0x6: /* REMW */
					i.typ = InsnRemw
					return
				case 0x7: /* REMUW */
					i.typ = InsnRemuw
					return
				default:
					fatal("unreachable")
				}
			case 0x20:
				switch funct3 {
				case 0x0: /* SUBW */
					i.typ = InsnSubw
					return
				case 0x5: /* SRAW */
					i.typ = InsnSraw
					return
				default:
					fatal("unreachable")
				}
			default:
				fatal("unreachable")
			}
		case 0x10:
			funct2 := FUNCT2(data)

			*i = insnFPRTypeRead(data)
			switch funct2 {
			case 0x0: /* FMADD.S */
				i.typ = InsnFmaddS
				return
			case 0x1: /* FMADD.D */
				i.typ = InsnFmaddD
				return
			default:
				fatal("unreachable")
			}
		case 0x11:
			funct2 := FUNCT2(data)

			*i = insnFPRTypeRead(data)
			switch funct2 {
			case 0x0: /* FMSUB.S */
				i.typ = InsnFmsubS
				return
			case 0x1: /* FMSUB.D */
				i.typ = InsnFmsubD
				return
			default:
				fatal("unreachable")
			}
		case 0x12:
			funct2 := FUNCT2(data)

			*i = insnFPRTypeRead(data)
			switch funct2 {
			case 0x0: /* FNMSUB.S */
				i.typ = InsnFnmsubS
				return
			case 0x1: /* FNMSUB.D */
				i.typ = InsnFnmsubD
				return
			default:
				fatal("unreachable")
			}
		case 0x13:
			funct2 := FUNCT2(data)

			*i = insnFPRTypeRead(data)
			switch funct2 {
			case 0x0: /* FNMADD.S */
				i.typ = InsnFnmaddS
				return
			case 0x1: /* FNMADD.D */
				i.typ = InsnFnmaddD
				return
			default:
				fatal("unreachable")
			}
		case 0x14:
			funct7 := FUNCT7(data)

			*i = insnRTypeRead(data)
			switch funct7 {
			case 0x0: /* FADD.S */
				i.typ = InsnFaddS
				return
			case 0x1: /* FADD.D */
				i.typ = InsnFaddD
				return
			case 0x4: /* FSUB.S */
				i.typ = InsnFsubS
				return
			case 0x5: /* FSUB.D */
				i.typ = InsnFsubD
				return
			case 0x8: /* FMUL.S */
				i.typ = InsnFmulS
				return
			case 0x9: /* FMUL.D */
				i.typ = InsnFmulD
				return
			case 0xc: /* FDIV.S */
				i.typ = InsnFdivS
				return
			case 0xd: /* FDIV.D */
				i.typ = InsnFdivD
				return
			case 0x10:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FSGNJ.S */
					i.typ = InsnFsgnjS
					return
				case 0x1: /* FSGNJN.S */
					i.typ = InsnFsgnjnS
					return
				case 0x2: /* FSGNJX.S */
					i.typ = InsnFsgnjxS
					return
				default:
					fatal("unreachable")
				}
			case 0x11:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FSGNJ.D */
					i.typ = InsnFsgnjD
					return
				case 0x1: /* FSGNJN.D */
					i.typ = InsnFsgnjnD
					return
				case 0x2: /* FSGNJX.D */
					i.typ = InsnFsgnjxD
					return
				default:
					fatal("unreachable")
				}
			case 0x14:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FMIN.S */
					i.typ = InsnFminS
					return
				case 0x1: /* FMAX.S */
					i.typ = InsnFmaxS
					return
				default:
					fatal("unreachable")
				}
			case 0x15:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FMIN.D */
					i.typ = InsnFminD
					return
				case 0x1: /* FMAX.D */
					i.typ = InsnFmaxD
					return
				default:
					fatal("unreachable")
				}
			case 0x20: /* FCVT.S.D */
				assert(RS2(data) == 1, "RS2(data) == 1")
				i.typ = InsnFcvtSD
				return
			case 0x21: /* FCVT.D.S */
				assert(RS2(data) == 0, "RS2(data) == 0")
				i.typ = InsnFcvtDS
				return
			case 0x2c: /* FSQRT.S */
				assert(i.rs2 == 0, "i.rs2 == 0")
				i.typ = InsnFsqrtS
				return
			case 0x2d: /* FSQRT.D */
				assert(i.rs2 == 0, "i.rs2 == 0")
				i.typ = InsnFsqrtD
				return
			case 0x50:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FLE.S */
					i.typ = InsnFleS
					return
				case 0x1: /* FLT.S */
					i.typ = InsnFltS
					return
				case 0x2: /* FEQ.S */
					i.typ = InsnFeqS
					return
				default:
					fatal("unreachable")
				}
			case 0x51:
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FLE.D */
					i.typ = InsnFleD
					return
				case 0x1: /* FLT.D */
					i.typ = InsnFltD
					return
				case 0x2: /* FEQ.D */
					i.typ = InsnFeqD
					return
				default:
					fatal("unreachable")
				}
			case 0x60:
				rs2 := RS2(data)

				switch rs2 {
				case 0x0: /* FCVT.W.S */
					i.typ = InsnFcvtWS
					return
				case 0x1: /* FCVT.WU.S */
					i.typ = InsnFcvtWuS
					return
				case 0x2: /* FCVT.L.S */
					i.typ = InsnFcvtLS
					return
				case 0x3: /* FCVT.LU.S */
					i.typ = InsnFcvtLuS
					return
				default:
					fatal("unreachable")
				}
			case 0x61:
				rs2 := RS2(data)

				switch rs2 {
				case 0x0: /* FCVT.W.D */
					i.typ = InsnFcvtWD
					return
				case 0x1: /* FCVT.WU.D */
					i.typ = InsnFcvtWuD
					return
				case 0x2: /* FCVT.L.D */
					i.typ = InsnFcvtLD
					return
				case 0x3: /* FCVT.LU.D */
					i.typ = InsnFcvtLuD
					return
				default:
					fatal("unreachable")
				}
			case 0x68:
				rs2 := RS2(data)

				switch rs2 {
				case 0x0: /* FCVT.S.W */
					i.typ = InsnFcvtSW
					return
				case 0x1: /* FCVT.S.WU */
					i.typ = InsnFcvtSWu
					return
				case 0x2: /* FCVT.S.L */
					i.typ = InsnFcvtSL
					return
				case 0x3: /* FCVT.S.LU */
					i.typ = InsnFcvtSLu
					return
				default:
					fatal("unreachable")
				}
			case 0x69:
				rs2 := RS2(data)

				switch rs2 {
				case 0x0: /* FCVT.D.W */
					i.typ = InsnFcvtDW
					return
				case 0x1: /* FCVT.D.WU */
					i.typ = InsnFcvtDWu
					return
				case 0x2: /* FCVT.D.L */
					i.typ = InsnFcvtDL
					return
				case 0x3: /* FCVT.D.LU */
					i.typ = InsnFcvtDLu
					return
				default:
					fatal("unreachable")
				}
			case 0x70:
				assert(RS2(data) == 0, "RS2(data) == 0")
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FMV.X.W */
					i.typ = InsnFmvXW
					return
				case 0x1: /* FCLASS.S */
					i.typ = InsnFclassS
					return
				default:
					fatal("unreachable")
				}
			case 0x71:
				assert(RS2(data) == 0, "RS2(data) == 0")
				funct3 := FUNCT3(data)

				switch funct3 {
				case 0x0: /* FMV.X.D */
					i.typ = InsnFmvXD
					return
				case 0x1: /* FCLASS.D */
					i.typ = InsnFclassD
					return
				default:
					fatal("unreachable")
				}
			case 0x78: /* FMV_W_X */
				assert(RS2(data) == 0 && FUNCT3(data) == 0, "RS2(data) == 0 && FUNCT3(data) == 0")
				i.typ = InsnFmvWX
				return
			case 0x79: /* FMV_D_X */
				assert(RS2(data) == 0 && FUNCT3(data) == 0, "RS2(data) == 0 && FUNCT3(data) == 0")
				i.typ = InsnFmvDX
				return
			default:
				fatal("unreachable")
			}
		case 0x18:
			*i = insnBTypeRead(data)

			funct3 := FUNCT3(data)
			switch funct3 {
			case 0x0: /* BEQ */
				i.typ = InsnBeq
				return
			case 0x1: /* BNE */
				i.typ = InsnBne
				return
			case 0x4: /* BLT */
				i.typ = InsnBlt
				return
			case 0x5: /* BGE */
				i.typ = InsnBge
				return
			case 0x6: /* BLTU */
				i.typ = InsnBltu
				return
			case 0x7: /* BGEU */
				i.typ = InsnBgeu
				return
			default:
				fatal("unreachable")
			}
		case 0x19: /* JALR */
			*i = insnITypeRead(data)
			i.typ = InsnJalr
			i.cont = true
			return
		case 0x1b: /* JAL */
			*i = insnJTypeRead(data)
			i.typ = InsnJal
			i.cont = true
			return
		case 0x1c:
			if data == 0x73 { /* ECALL */
				i.typ = insnEcall
				i.cont = true
				return
			}

			funct3 := FUNCT3(data)
			*i = insnCSRTypeRead(data)
			switch funct3 {
			case 0x1: /* CSRRW */
				i.typ = InsnCsrrw
				return
			case 0x2: /* CSRRS */
				i.typ = InsnCsrrs
				return
			case 0x3: /* CSRRC */
				i.typ = InsnCsrrc
				return
			case 0x5: /* CSRRWI */
				i.typ = InsnCsrrwi
				return
			case 0x6: /* CSRRSI */
				i.typ = InsnCsrrsi
				return
			case 0x7: /* CSRRCI */
				i.typ = InsnCsrrci
				return
			default:
				fatal("unreachabel")
			}
		}
	default:
		fatal("unreachable")
	}
}
