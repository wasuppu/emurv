package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const (
	EI_NIDENT = 16
	ELFMAG    = "\177ELF"
	SELFMAG   = 4

	EM_RISCV = 243 /* RISC-V */

	/* File class byte index */
	EI_CLASS     = 4
	ELFCLASSNONE = 0 /* Invalid class */
	ELFCLASS32   = 1 /* 32-bit objects */
	ELFCLASS64   = 2 /* 64-bit objects */
	ELFCLASSNUM  = 3

	/* Data encoding byte index */
	EI_DATA     = 5
	ELFDATANONE = 0 /* Invalid data encoding */
	ELFDATA2LSB = 1 /* 2's complement, little endian */
	ELFDATA2MSB = 2 /* 2's complement, big endian */
	ELFDATANUM  = 3
)

var ei_data = map[uint8]string{
	ELFDATANONE: "None",
	ELFDATA2LSB: "LSB",
	ELFDATA2MSB: "MSB",
}

// Executable Headers (Ehdr)
type Elf64Ehdr struct {
	E_ident     [EI_NIDENT]uint8 /* ELF identification */
	E_type      uint16           /* Object file type */
	E_machine   uint16           /* Architecture */
	E_version   uint32           /* Object file version */
	E_entry     uint64           /* Entry point virtual address */
	E_phoff     uint64           /* Program header offset */
	E_shoff     uint64           /* Section header offset */
	E_flags     uint32           /* Processor-specific flags */
	E_ehsize    uint16           /* ELF header size */
	E_phentsize uint16           /* Size of program header entry */
	E_phnum     uint16           /* Number of program header entries */
	E_shentsize uint16           /* Size of section header entry */
	E_shnum     uint16           /* Number of section header entries */
	E_shstrndx  uint16           /* Section name string table index */
}

type ElfParser struct {
	file  *os.File
	ehdr  *Elf64Ehdr
	order binary.ByteOrder
}

func (p *ElfParser) testElf() error {
	_, err := p.file.Seek(0, io.SeekStart)
	if err != nil {
		return err
	}
	ident := make([]byte, EI_NIDENT)
	_, err = p.file.Read(ident)
	if err != nil {
		return err
	}

	if string(ident[0:SELFMAG]) != ELFMAG {
		return fmt.Errorf("error: not an elf file - it has the wrong magic bytes at the start")
	}

	if ident[EI_CLASS] != ELFCLASS64 {
		return fmt.Errorf("only support 64-bit files")
	}

	if ei_data[uint8(ident[EI_DATA])] == "LSB" {
		p.order = binary.LittleEndian
	} else if ei_data[uint8(ident[EI_DATA])] == "MSB" {
		p.order = binary.BigEndian
	} else {
		p.order = binary.LittleEndian
	}

	return nil
}

func (p *ElfParser) GetEhdr() *Elf64Ehdr {
	if p.ehdr != nil {
		return p.ehdr
	}
	header := new(Elf64Ehdr)
	read(p.order, p.file, 0, header)
	p.ehdr = header
	return header
}

func read[T any](order binary.ByteOrder, file *os.File, pos int64, obj *T) *T {
	_, err := file.Seek(pos, io.SeekStart)
	if err != nil {
		panic(err)
	}
	err = binary.Read(file, order, obj)
	if err != nil {
		panic(err)
	}
	return obj
}
