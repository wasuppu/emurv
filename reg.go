package main

import "unsafe"

type GPRegType int

const (
	zero GPRegType = iota
	ra
	sp
	gp
	tp
	t0
	t1
	t2
	s0
	s1
	a0
	a1
	a2
	a3
	a4
	a5
	a6
	a7
	s2
	s3
	s4
	s5
	s6
	s7
	s8
	s9
	s10
	s11
	t3
	t4
	t5
	t6
	NumGPRegs
)

type FPRegType int

const (
	ft0 FPRegType = iota
	ft1
	ft2
	ft3
	ft4
	ft5
	ft6
	ft7
	fs0
	fs1
	fa0
	fa1
	fa2
	fa3
	fa4
	fa5
	fa6
	fa7
	fs2
	fs3
	fs4
	fs5
	fs6
	fs7
	fs8
	fs9
	fs10
	fs11
	ft8
	ft9
	ft10
	ft11
	NumFPRegs
)

type FPReg struct {
	data [8]byte
}

func (r *FPReg) V() *uint64 {
	return (*uint64)(unsafe.Pointer(&r.data[0]))
}

func (r *FPReg) W() *uint32 {
	return (*uint32)(unsafe.Pointer(&r.data[0]))
}

func (r *FPReg) D() *float64 {
	return (*float64)(unsafe.Pointer(&r.data[0]))
}

func (r *FPReg) F() *float32 {
	return (*float32)(unsafe.Pointer(&r.data[0]))
}
