package sandbox

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// socketFamilies are the kinds of socket a build may open. The network namespace
// does not cover every other kind. One is vsock, which connects a virtual machine
// to its host.
var socketFamilies = []uint32{unix.AF_UNIX, unix.AF_INET, unix.AF_INET6, unix.AF_NETLINK}

// syscallABI is one way to make system calls on a kernel. A 64-bit kernel also
// takes the calls of 32-bit programs, which have other numbers.
type syscallABI struct {
	arch, socket uint32
	// socketcall is the older call that also opens sockets, or 0. A filter cannot
	// read its arguments.
	socketcall uint32
}

var syscallABIs = map[string][]syscallABI{
	"amd64": {
		{arch: unix.AUDIT_ARCH_X86_64, socket: 41},
		{arch: unix.AUDIT_ARCH_I386, socket: 359, socketcall: 102},
	},
	"arm64": {
		{arch: unix.AUDIT_ARCH_AARCH64, socket: 198},
		{arch: unix.AUDIT_ARCH_ARM, socket: 281, socketcall: 102},
	},
}

// ioUringSetup has the same number on every architecture.
const ioUringSetup = 425

// x32Bit marks a call of the x32 ABI, which amd64 kernels may take.
const x32Bit = 0x40000000

// Offsets in struct seccomp_data. Both architectures are little-endian, so the
// low half of the first argument comes first.
const (
	offsetNumber = 0
	offsetArch   = 4
	offsetArg0   = 16
)

// socketFilter returns the filter for abis. It also refuses io_uring, which can
// open a socket without the socket system call.
func socketFilter(abis []syscallABI) []unix.SockFilter {
	load := func(offset uint32) unix.SockFilter {
		return unix.SockFilter{Code: unix.BPF_LD | unix.BPF_W | unix.BPF_ABS, K: offset}
	}
	ret := func(action uint32) unix.SockFilter {
		return unix.SockFilter{Code: unix.BPF_RET | unix.BPF_K, K: action}
	}
	// skipUnless skips the next n instructions unless the loaded value is k.
	skipUnless := func(k uint32, n int) unix.SockFilter {
		return unix.SockFilter{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jf: uint8(n), K: k}
	}

	allow := ret(unix.SECCOMP_RET_ALLOW)
	noCall := ret(unix.SECCOMP_RET_ERRNO | uint32(unix.ENOSYS))
	noFamily := ret(unix.SECCOMP_RET_ERRNO | uint32(unix.EAFNOSUPPORT))

	filter := []unix.SockFilter{load(offsetArch)}

	for _, abi := range abis {
		block := []unix.SockFilter{load(offsetNumber)}

		if abi.arch == unix.AUDIT_ARCH_X86_64 {
			block = append(block, unix.SockFilter{
				Code: unix.BPF_ALU | unix.BPF_AND | unix.BPF_K, K: ^uint32(x32Bit),
			})
		}

		block = append(block, skipUnless(ioUringSetup, 1), noCall)

		if abi.socketcall != 0 {
			block = append(block, skipUnless(abi.socketcall, 1), noCall)
		}

		block = append(block, skipUnless(abi.socket, 1+2*len(socketFamilies)+1), load(offsetArg0))
		for _, family := range socketFamilies {
			block = append(block, skipUnless(family, 1), allow)
		}

		block = append(block, noFamily, allow)

		filter = append(filter, skipUnless(abi.arch, len(block)))
		filter = append(filter, block...)
	}

	return append(filter, noCall)
}

// filterSockets lets the build open only the kinds of socket in socketFamilies.
// On a kernel without seccomp filters it does nothing.
func filterSockets() error {
	abis := syscallABIs[runtime.GOARCH]
	if abis == nil {
		return nil
	}

	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("filter sockets: %w", err)
	}

	filter := socketFilter(abis)
	program := unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}

	err := unix.Prctl(unix.PR_SET_SECCOMP, unix.SECCOMP_MODE_FILTER, uintptr(unsafe.Pointer(&program)), 0, 0)
	runtime.KeepAlive(filter)

	if err != nil && !errors.Is(err, unix.EINVAL) {
		return fmt.Errorf("filter sockets: %w", err)
	}

	return nil
}
