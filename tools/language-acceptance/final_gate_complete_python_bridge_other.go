//go:build !windows

package main

import (
	"errors"
	"fmt"
	"syscall"
)

func completeNativeBridgeVerifyGroup(pid int) error {
	if pid <= 1 {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_PROCESS_PID")
	}
	pgid, err := syscall.Getpgid(pid)
	if err != nil || pgid != pid {
		return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_OWNED_PROCESS_GROUP")
	}
	return nil
}
func completeNativeBridgeGroupClosed(pid int) (bool, error) {
	if pid <= 1 {
		return false, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_PROCESS_PID")
	}
	err := syscall.Kill(-pid, 0)
	if errors.Is(err, syscall.ESRCH) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}
