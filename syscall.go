package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	SYS_exit            = 93
	SYS_exit_group      = 94
	SYS_getpid          = 172
	SYS_kill            = 129
	SYS_tgkill          = 131
	SYS_read            = 63
	SYS_write           = 64
	SYS_openat          = 56
	SYS_close           = 57
	SYS_lseek           = 62
	SYS_brk             = 214
	SYS_linkat          = 37
	SYS_unlinkat        = 35
	SYS_mkdirat         = 34
	SYS_renameat        = 38
	SYS_chdir           = 49
	SYS_getcwd          = 17
	SYS_fstat           = 80
	SYS_fstatat         = 79
	SYS_faccessat       = 48
	SYS_pread           = 67
	SYS_pwrite          = 68
	SYS_uname           = 160
	SYS_getuid          = 174
	SYS_geteuid         = 175
	SYS_getgid          = 176
	SYS_getegid         = 177
	SYS_gettid          = 178
	SYS_sysinfo         = 179
	SYS_mmap            = 222
	SYS_munmap          = 215
	SYS_mremap          = 216
	SYS_mprotect        = 226
	SYS_prlimit64       = 261
	SYS_getmainvars     = 2011
	SYS_rt_sigaction    = 134
	SYS_writev          = 66
	SYS_gettimeofday    = 169
	SYS_times           = 153
	SYS_fcntl           = 25
	SYS_ftruncate       = 46
	SYS_getdents        = 61
	SYS_dup             = 23
	SYS_dup3            = 24
	SYS_readlinkat      = 78
	SYS_rt_sigprocmask  = 135
	SYS_ioctl           = 29
	SYS_getrlimit       = 163
	SYS_setrlimit       = 164
	SYS_getrusage       = 165
	SYS_clock_gettime   = 113
	SYS_set_tid_address = 96
	SYS_set_robust_list = 99
	SYS_madvise         = 233
	SYS_statx           = 291

	OLD_SYSCALL_THRESHOLD = 1024
	SYS_open              = 1024
	SYS_link              = 1025
	SYS_unlink            = 1026
	SYS_mkdir             = 1030
	SYS_access            = 1033
	SYS_stat              = 1038
	SYS_lstat             = 1039
	SYS_time              = 1062
)

func sysUnimplemented(m *Machine) uint64 {
	fatal(fmt.Sprintf("unimplemented syscall: %d", m.getGPReg(a7)))
	return 0
}

func sysExit(m *Machine) uint64 {
	code := m.getGPReg(a0)
	os.Exit(int(code))
	return 0
}

func sysClose(m *Machine) uint64 {
	fd := m.getGPReg(a0)
	if fd > 2 {
		err := syscall.Close(int(fd))
		if err != nil {
			return ^uint64(0) // -1
		} else {
			return 0
		}
	}
	return 0
}

func sysWrite(m *Machine) uint64 {
	fd := m.getGPReg(a0)
	ptr := m.getGPReg(a1)
	len := m.getGPReg(a2)
	r1, _, _ := syscall.Syscall(
		syscall.SYS_WRITE,
		uintptr(fd),
		uintptr(TO_HOST(ptr)),
		uintptr(len),
	)
	return uint64(r1)
}

func sysFstat(m *Machine) uint64 {
	fd := m.getGPReg(a0)
	addr := m.getGPReg(a1)
	hostAddr := uintptr(TO_HOST(addr))
	statPtr := (*syscall.Stat_t)(unsafe.Pointer(hostAddr))
	err := syscall.Fstat(int(fd), statPtr)
	if err != nil {
		return ^uint64(0) // -1
	} else {
		return 0
	}
}

func sysBrk(m *Machine) uint64 {
	addr := m.getGPReg(a0)
	if addr == 0 {
		addr = m.mmu.alloc
	}
	assert(addr >= m.mmu.base, "addr >= m.mmu.base")
	incr := int64(addr) - int64(m.mmu.alloc)
	m.mmu.Alloc(uint64(incr))
	return addr
}

var syscallTable = map[uint64]func(*Machine) uint64{
	SYS_fstat: sysFstat,
	SYS_brk:   sysBrk,
	SYS_write: sysWrite,
	SYS_close: sysClose,
	SYS_exit:  sysExit,
}
