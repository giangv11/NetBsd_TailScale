// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build netbsd

package tstun

import (
	"os"

	"tailscale.com/types/logger"
)

func init() {
	tunDiagnoseFailure = diagnoseNetBSDTUNFailure
}

func diagnoseNetBSDTUNFailure(tunName string, logf logger.Logf, err error) {
	if os.Getuid() != 0 {
		logf("failed to create TUN device as non-root user; use 'sudo tailscaled', or run as root")
	}
	logf("NetBSD TUN device creation failed for %q", tunName)
	logf("Make sure the TUN device %q exists and is accessible", tunName)
	logf("You may need to create it with: ifconfig %s create", tunName)
}
