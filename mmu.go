package main

import (
	"errors"
	"os"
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
