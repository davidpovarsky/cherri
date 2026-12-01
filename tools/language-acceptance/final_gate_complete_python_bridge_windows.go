//go:build windows

package main

import "fmt"

func completeNativeBridgeVerifyGroup(_ int) error {
	return fmt.Errorf("COMPLETE_NATIVE_BRIDGE_UNIX_SIGNAL_PROFILE_REQUIRED")
}
func completeNativeBridgeGroupClosed(_ int) (bool, error) {
	return false, fmt.Errorf("COMPLETE_NATIVE_BRIDGE_UNIX_SIGNAL_PROFILE_REQUIRED")
}
