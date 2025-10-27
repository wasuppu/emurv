package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"syscall"
)

const (
	GUEST_MEMORY_OFFSET = 0x088800000000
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

	/* Legal values for p_type (segment type).  */
	PT_LOAD = 1 /* Loadable program segment */

	/* Legal values for p_flags (segment flags).  */
	PF_X = (1 << 0) /* Segment is executable */
	PF_W = (1 << 1) /* Segment is writable */
	PF_R = (1 << 2) /* Segment is readable */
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

/* Program segment header (Phdr) */
type Elf64Phdr struct {
	P_type   uint32 /* Segment type */
	P_flags  uint32 /* Segment flags */
	P_offset uint64 /* Segment file offset */
	P_vaddr  uint64 /* Segment virtual address */
	P_paddr  uint64 /* Segment physical address */
	P_filesz uint64 /* Segment size in file */
	P_memsz  uint64 /* Segment size in memory */
	P_align  uint64 /* Segment alignment */
}

type ElfParser struct {
	file  *os.File
	ehdr  *Elf64Ehdr
	phdrs []*Elf64Phdr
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

func (p *ElfParser) GetPhdrs(mmu *Mmu) []*Elf64Phdr {
	if len(p.phdrs) != 0 {
		return p.phdrs
	}

	for i := int64(0); i < int64(p.ehdr.E_phnum); i++ {
		phdr := new(Elf64Phdr)
		pos := int64(p.ehdr.E_phoff) + int64(p.ehdr.E_phentsize)*i
		read(p.order, p.file, pos, phdr)
		if phdr.P_type == PT_LOAD {
			err := phdr.GetSegment(p.file.Fd(), mmu)
			if err != nil {
				log.Fatal(err)
			}
		}
		p.phdrs = append(p.phdrs, phdr)
	}

	return p.phdrs
}

func (phdr *Elf64Phdr) GetSegment(fd uintptr, mmu *Mmu) error {
	pageSize := uint64(os.Getpagesize())
	offset := phdr.P_offset
	vaddr := TO_HOST(phdr.P_vaddr)
	alignedAddr := ROUNDDOWN(vaddr, pageSize)
	filesz := phdr.P_filesz + (vaddr - alignedAddr)
	memsz := phdr.P_memsz + (vaddr - alignedAddr)
	prot := flagsToMmapProt(phdr.P_flags)
	addr, _, _ := syscall.Syscall6(
		syscall.SYS_MMAP,
		uintptr(alignedAddr),
		uintptr(filesz),
		uintptr(prot),
		uintptr(syscall.MAP_PRIVATE|syscall.MAP_FIXED),
		uintptr(fd),
		uintptr(ROUNDDOWN(offset, pageSize)),
	)

	if uint64(addr) != alignedAddr {
		return fmt.Errorf("mmap mapped at unexpected address: 0x%x", addr)
	}

	// .bss section
	remainingBss := ROUNDUP(memsz, pageSize) - ROUNDUP(filesz, pageSize)
	if remainingBss > 0 {
		fd := -1
		addr, _, _ := syscall.Syscall6(
			syscall.SYS_MMAP,
			uintptr(alignedAddr+ROUNDUP(filesz, pageSize)),
			uintptr(remainingBss),
			uintptr(prot),
			uintptr(syscall.MAP_ANONYMOUS|syscall.MAP_PRIVATE|syscall.MAP_FIXED),
			uintptr(fd),
			uintptr(ROUNDDOWN(offset, uint64(pageSize))),
		)

		if uint64(addr) != alignedAddr+ROUNDUP(filesz, pageSize) {
			return fmt.Errorf("mmap mapped at unexpected address: 0x%x", addr)
		}
	}

	mmu.hostAlloc = max(mmu.hostAlloc, alignedAddr+ROUNDUP(memsz, pageSize))
	mmu.alloc = TO_GUEST(mmu.hostAlloc)
	mmu.base = mmu.alloc

	return nil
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

func flagsToMmapProt(flags uint32) int {
	prot := 0
	if flags&PF_R != 0 {
		prot |= syscall.PROT_READ
	}
	if flags&PF_W != 0 {
		prot |= syscall.PROT_WRITE
	}
	if flags&PF_X != 0 {
		prot |= syscall.PROT_EXEC
	}
	return prot
}
func TO_HOST[T uint64](addr T) T   { return addr + GUEST_MEMORY_OFFSET }
func TO_GUEST[T uint64](addr T) T  { return addr - GUEST_MEMORY_OFFSET }
func ROUNDDOWN[T uint64](x, k T) T { return ((x) & -(k)) }
func ROUNDUP[T uint64](x, k T) T   { return (((x) + (k) - 1) & -(k)) }
