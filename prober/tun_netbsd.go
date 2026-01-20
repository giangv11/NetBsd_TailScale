// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build netbsd

package prober

import (
	"fmt"
	"net/netip"
	"os/exec"

	"go4.org/netipx"
)

const tunName = "tun"

func configureTUN(addr netip.Prefix, tunname string) error {
	// Bring the TUN device up first
	cmd := exec.Command("ifconfig", tunname, "up")
	res, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to bring interface up: %w (%s)", err, string(res))
	}

	// Add the address
	inetType := "inet"
	if addr.Addr().Is6() {
		inetType = "inet6"
		// NetBSD, like OpenBSD, may prefer a /48 prefix for IPv6
		if addr.Bits() == 128 {
			addr = netip.PrefixFrom(addr.Addr(), 48)
		}
	}

	cmd = exec.Command("ifconfig", tunname, inetType, addr.String(), addr.Addr().String())
	res, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add address: %w (%s)", err, string(res))
	}

	// Add route for the network
	net := netipx.PrefixIPNet(addr)
	nip := net.IP.Mask(net.Mask)
	nstr := fmt.Sprintf("%v/%d", nip, addr.Bits())
	routeCmd := []string{"route", "-q", "-n", "add", "-" + inetType, nstr, "-iface", addr.Addr().String()}
	cmd = exec.Command(routeCmd[0], routeCmd[1:]...)
	res, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add route: %w (%s)", err, string(res))
	}

	return nil
}
