package main

import "math"

func mulhu(a, b uint64) uint64 {
	a0 := uint64(uint32(a))
	a1 := a >> 32
	b0 := uint64(uint32(b))
	b1 := b >> 32
	t := a1*b0 + ((a0 * b0) >> 32)
	y1 := uint32(t)
	y2 := uint32(t >> 32)
	t = a0*b1 + uint64(y1)
	t = a1*b1 + uint64(y2) + (t >> 32)
	y2 = uint32(t)
	y3 := uint32(t >> 32)
	return (uint64(y3) << 32) | uint64(y2)
}

func mulh(a, b int64) int64 {
	negate := (a < 0) != (b < 0)

	pa, pb := a, b
	if a < 0 {
		pa = -a
	}
	if b < 0 {
		pb = -b
	}
	res := mulhu(uint64(pa), uint64(pb))

	if negate {
		if a*b == 0 {
			return int64(^res + 1)
		} else {
			return int64(^res)
		}
	} else {
		return int64(res)
	}
}

func mulhsu(a, b int64) int64 {
	negate := a < 0

	pa := a
	if a < 0 {
		pa = -a
	}
	res := mulhu(uint64(pa), uint64(b))

	if negate {
		if a*b == 0 {
			return int64(^res + 1)
		} else {
			return int64(^res)
		}
	} else {
		return int64(res)
	}
}

var F32_SIGN = uint32(1 << 31)
var F64_SIGN = uint64(1 << 63)

func fsgnj32(a, b uint32, n, x bool) uint32 {
	var v uint32
	if x {
		v = a
	} else {
		if n {
			v = F32_SIGN
		} else {
			v = 0
		}
	}
	return (a & ^F32_SIGN) | ((v ^ b) & F32_SIGN)
}

func fsgnj64(a, b uint64, n, x bool) uint64 {
	var v uint64
	if x {
		v = a
	} else {
		if n {
			v = F64_SIGN
		} else {
			v = 0
		}
	}
	return (a & ^F64_SIGN) | ((v ^ b) & F64_SIGN)
}

type U32F32 struct {
	f float32
	u uint32
}

func float32ToUint32(f float32) uint32 {
	return math.Float32bits(f)
}

func uint32ToFloat32(u uint32) float32 {
	return math.Float32frombits(u)
}

func signF32UI(a uint32) bool {
	return (a >> 31) != 0
}

func expF32UI(a uint32) uint32 {
	return (a >> 23) & 0xFF
}

func fracF32UI(a uint32) uint32 {
	return a & 0x007FFFFF
}

func isNaNF32UI(a uint32) bool {
	return (a&0x7F800000) == 0x7F800000 && (a&0x007FFFFF) != 0
}

func isSigNaNF32UI(a uint32) bool {
	return (a&0x7FC00000) == 0x7F800000 && (a&0x003FFFFF) != 0
}

func f32Classify(a float32) uint16 {
	uiA := float32ToUint32(a)

	infOrNaN := expF32UI(uiA) == 0xFF
	subnormalOrZero := expF32UI(uiA) == 0
	sign := signF32UI(uiA)
	fracZero := fracF32UI(uiA) == 0
	isNaN := isNaNF32UI(uiA)
	isSNaN := isSigNaNF32UI(uiA)

	var result uint16
	if sign && infOrNaN && fracZero {
		result |= 1 << 0
	}
	if sign && !infOrNaN && !subnormalOrZero {
		result |= 1 << 1
	}
	if sign && subnormalOrZero && !fracZero {
		result |= 1 << 2
	}
	if sign && subnormalOrZero && fracZero {
		result |= 1 << 3
	}
	if !sign && infOrNaN && fracZero {
		result |= 1 << 7
	}
	if !sign && !infOrNaN && !subnormalOrZero {
		result |= 1 << 6
	}
	if !sign && subnormalOrZero && !fracZero {
		result |= 1 << 5
	}
	if !sign && subnormalOrZero && fracZero {
		result |= 1 << 4
	}
	if isNaN && isSNaN {
		result |= 1 << 8
	}
	if isNaN && !isSNaN {
		result |= 1 << 9
	}

	return result
}

type U64F64 struct {
	f float64
	u uint64
}

func float64ToUint64(f float64) uint64 {
	return math.Float64bits(f)
}

func uint64ToFloat64(u uint64) float64 {
	return math.Float64frombits(u)
}

func signF64UI(a uint64) bool {
	return (a >> 63) != 0
}

func expF64UI(a uint64) uint64 {
	return (a >> 52) & 0x7FF
}

func fracF64UI(a uint64) uint64 {
	return a & 0x000FFFFFFFFFFFFF
}

func isNaNF64UI(a uint64) bool {
	return (a&0x7FF0000000000000) == 0x7FF0000000000000 && (a&0x000FFFFFFFFFFFFF) != 0
}

func isSigNaNF64UI(a uint64) bool {
	return (a&0x7FF8000000000000) == 0x7FF0000000000000 && (a&0x0007FFFFFFFFFFFF) != 0
}

func f64Classify(a float64) uint16 {
	uiA := float64ToUint64(a)

	infOrNaN := expF64UI(uiA) == 0x7FF
	subnormalOrZero := expF64UI(uiA) == 0
	sign := signF64UI(uiA)
	fracZero := fracF64UI(uiA) == 0
	isNaN := isNaNF64UI(uiA)
	isSNaN := isSigNaNF64UI(uiA)

	var result uint16
	if sign && infOrNaN && fracZero {
		result |= 1 << 0
	}
	if sign && !infOrNaN && !subnormalOrZero {
		result |= 1 << 1
	}
	if sign && subnormalOrZero && !fracZero {
		result |= 1 << 2
	}
	if sign && subnormalOrZero && fracZero {
		result |= 1 << 3
	}
	if !sign && infOrNaN && fracZero {
		result |= 1 << 7
	}
	if !sign && !infOrNaN && !subnormalOrZero {
		result |= 1 << 6
	}
	if !sign && subnormalOrZero && !fracZero {
		result |= 1 << 5
	}
	if !sign && subnormalOrZero && fracZero {
		result |= 1 << 4
	}
	if isNaN && isSNaN {
		result |= 1 << 8
	}
	if isNaN && !isSNaN {
		result |= 1 << 9
	}

	return result
}
