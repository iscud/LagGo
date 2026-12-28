package main

import "syscall"

func callRelease(method, object uintptr) { syscall.SyscallN(method, object) }
