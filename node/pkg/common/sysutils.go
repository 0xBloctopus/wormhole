package common

import "syscall"

func LockMemory() {}

func SetRestrictiveUmask() {
	syscall.Umask(0077)
}
