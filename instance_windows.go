//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	createMutex    = kernel32.NewProc("CreateMutexW")
	releaseMutex   = kernel32.NewProc("ReleaseMutex")
	closeHandle    = kernel32.NewProc("CloseHandle")
	
	mutexHandle uintptr
)

const mutexName = "VPNManager_SingleInstance"

func acquireSingleInstance() bool {
	name, _ := syscall.UTF16PtrFromString(mutexName)
	
	handle, _, err := createMutex.Call(
		0,
		1,
		uintptr(unsafe.Pointer(name)),
	)
	
	if handle == 0 {
		return false
	}
	
	const ERROR_ALREADY_EXISTS = 183
	if err == syscall.Errno(ERROR_ALREADY_EXISTS) {
		closeHandle.Call(handle)
		return false
	}
	
	mutexHandle = handle
	return true
}

func releaseSingleInstance() {
	if mutexHandle != 0 {
		releaseMutex.Call(mutexHandle)
		closeHandle.Call(mutexHandle)
		mutexHandle = 0
	}
}
