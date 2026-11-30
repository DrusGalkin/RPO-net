package main

import (
	"fmt"
	"net/netip"
	"strings"
)

// whitelist хранит разрешённые IP-адреса и подсети.
type whitelist struct {
	prefixes []netip.Prefix
}

// newWhitelist разбирает строку вида "127.0.0.1, ::1, 10.0.0.0/8".
func newWhitelist(spec string) (*whitelist, error) {
	wl := &whitelist{}

	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		prefix, err := parseEntry(part)
		if err != nil {
			return nil, err
		}
		wl.prefixes = append(wl.prefixes, prefix)
	}

	if len(wl.prefixes) == 0 {
		return nil, fmt.Errorf("белый список пуст")
	}

	return wl, nil
}

// parseEntry принимает IP-адрес или подсеть в нотации CIDR.
func parseEntry(s string) (netip.Prefix, error) {
	if strings.Contains(s, "/") {
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("некорректная подсеть %q: %w", s, err)
		}
		return normalizePrefix(prefix), nil
	}

	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("некорректный IP-адрес %q: %w", s, err)
	}
	addr = addr.Unmap()

	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

// normalizePrefix приводит IPv4-mapped IPv6 подсети к обычному IPv4.
func normalizePrefix(prefix netip.Prefix) netip.Prefix {
	prefix = prefix.Masked()
	if prefix.Addr().Is4In6() && prefix.Bits() >= 96 {
		return netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
	}
	return prefix
}

// allowed проверяет адрес клиента в формате "IP:порт" (http.Request.RemoteAddr).
func (wl *whitelist) allowed(remote string) bool {
	addrPort, err := netip.ParseAddrPort(remote)
	if err != nil {
		return false
	}
	return wl.allowedIP(addrPort.Addr().Unmap())
}

func (wl *whitelist) allowedIP(ip netip.Addr) bool {
	if !ip.IsValid() {
		return false
	}

	for _, prefix := range wl.prefixes {
		if prefix.Contains(ip) {
			return true
		}
	}

	return false
}

func (wl *whitelist) String() string {
	parts := make([]string, len(wl.prefixes))
	for i, prefix := range wl.prefixes {
		parts[i] = prefix.String()
	}
	return strings.Join(parts, ", ")
}
