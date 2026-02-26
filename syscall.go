package gouring

import (
        "syscall"
        "unsafe"
)

func io_uring_setup(entries uintptr, params *IoUringParams) (ret int, err error) {
        r1, _, e1 := syscall.Syscall(SYS_IO_URING_SETUP, entries, uintptr(unsafe.Pointer(params)), 0)
        ret = int(r1)
        if e1 < 0 {
                err = e1
        }
        return
}

func io_uring_enter(fd int, toSubmit uint32, minComplete uint32, flags uint32, sig *Sigset_t) (ret int, err error) {
        return io_uring_enter2(fd, toSubmit, minComplete, flags, sig, NSIG/8)
}

// TODO: decide to use Syscall or RawSyscall

func io_uring_enter2(fd int, toSubmit uint32, minComplete uint32, flags uint32, sig *Sigset_t, sz int32) (ret int, err error) {
        r1, _, e1 := syscall.Syscall6(SYS_IO_URING_ENTER,
                uintptr(fd),
                uintptr(toSubmit), uintptr(minComplete),
                uintptr(flags), uintptr(unsafe.Pointer(sig)), uintptr(sz))
        ret = int(r1)
        if e1 != 0 {
                err = e1
        }
        return
}

func io_uring_register(fd int, opcode uint32, arg unsafe.Pointer, nrArgs uintptr) (ret int, err error) {
        r1, _, e1 := syscall.Syscall6(SYS_IO_URING_REGISTER, uintptr(fd), uintptr(opcode), uintptr(arg), uintptr(nrArgs), 0, 0)
        ret = int(r1)
        if e1 != 0 {
                err = e1
        }
        return
}

// mmap wraps the mmap syscall directly instead of using go:linkname to
// access syscall.mmap, which is restricted starting in Go 1.23.
// (upstream issue: https://github.com/ii64/gouring/issues/14)
func mmap(addr unsafe.Pointer, length uintptr, prot int, flags int, fd int, offset int64) (xaddr unsafe.Pointer, err error) {
        r1, _, e1 := syscall.Syscall6(syscall.SYS_MMAP,
                uintptr(addr), length,
                uintptr(prot), uintptr(flags),
                uintptr(fd), uintptr(offset))
        if e1 != 0 {
                return nil, e1
        }
        return unsafe.Pointer(r1), nil
}

// munmap wraps the munmap syscall directly instead of using go:linkname to
// access syscall.munmap, which is restricted starting in Go 1.23.
// (upstream issue: https://github.com/ii64/gouring/issues/14)
func munmap(addr unsafe.Pointer, length uintptr) (err error) {
        _, _, e1 := syscall.Syscall(syscall.SYS_MUNMAP, uintptr(addr), length, 0)
        if e1 != 0 {
                return e1
        }
        return nil
}

//

func increase_rlimit_nofile(nr uint64) error {
        var rlim syscall.Rlimit
        err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rlim)
        if err != nil {
                return err
        }
        if rlim.Cur < nr {
                rlim.Cur += nr
                err = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rlim)
        }
        return err
}
~      

