package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// memory management unit
type Mmu struct {
	entry     uint64
	hostAlloc uint64
	alloc     uint64
	base      uint64
}

func (m *Mmu) loadElf(file *os.File) error {
	p := new(ElfParser)
	p.file = file

	err := p.testElf()
	if err != nil {
		return err
	}
	p.GetEhdr()

	if p.ehdr.E_machine != EM_RISCV || p.ehdr.E_ident[EI_CLASS] != ELFCLASS64 {
		return errors.New("only riscv64 elf file is supported")
	}

	p.GetPhdrs(m)

	m.entry = p.ehdr.E_entry

	return nil
}

func (m *Mmu) Alloc(sz uint64) uint64 {
	pageSize := uint64(os.Getpagesize())
	base := m.alloc
	m.alloc += sz

	if sz > 0 && m.alloc > TO_GUEST(m.hostAlloc) {
		// 计算需要映射的新大小
		mapSize := ROUNDUP(m.alloc-TO_GUEST(m.hostAlloc), pageSize)
		addr, _, err := syscall.Syscall6(
			syscall.SYS_MMAP,
			uintptr(m.hostAlloc),
			uintptr(mapSize),
			uintptr(syscall.PROT_READ|syscall.PROT_WRITE),
			uintptr(syscall.MAP_ANONYMOUS|syscall.MAP_PRIVATE),
			^uintptr(0), // -1
			0,
		)
		if addr == ^uintptr(0) {
			panic(fmt.Sprintf("mmap failed: %v", err))
		}
		m.hostAlloc += mapSize
	}
	return base
}

func mmuWrite(addr uint64, data []byte) {
	hostAddr := TO_HOST(addr)
	if hostAddr == 0 {
		panic("invalid address")
	}
	dst := unsafe.Pointer(uintptr(hostAddr))
	copy((*[1 << 30]byte)(dst)[:len(data)], data)
}

func mmuWritePointer(dstAddr uint64, src *uint64) {
	hostAddr := TO_HOST(dstAddr)
	if hostAddr == 0 {
		panic("invalid address")
	}
	*(*uint64)(unsafe.Pointer(uintptr(hostAddr))) = *src
}
