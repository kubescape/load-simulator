package main

import (
	"net"
	"regexp"
	"strconv"
	"testing"
)

func TestDNSHostnameRepeatsFixedSet(t *testing.T) {
	first := make([]string, dnsNameCount)
	seen := map[string]bool{}
	for i := range first {
		first[i] = dnsHostname(uint64(i))
		seen[first[i]] = true
	}
	if len(seen) != dnsNameCount {
		t.Fatalf("got %d distinct names, want %d", len(seen), dnsNameCount)
	}
	for i := range first {
		if got := dnsHostname(uint64(dnsNameCount + i)); got != first[i] {
			t.Fatalf("second cycle, lookup %d: got %s, want %s", i, got, first[i])
		}
	}
}

func TestDNSHostnameMapsToReservedAddress(t *testing.T) {
	_, testNet, err := net.ParseCIDR("192.0.2.0/24")
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`^([0-9a-f]{8})\.nip\.io$`)
	for i := 0; i < dnsNameCount; i++ {
		name := dnsHostname(uint64(i))
		m := pattern.FindStringSubmatch(name)
		if m == nil {
			t.Fatalf("%s does not match %s", name, pattern)
		}
		v, err := strconv.ParseUint(m[1], 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		ip := net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
		if !testNet.Contains(ip) {
			t.Errorf("%s maps to %s, outside %s", name, ip, testNet)
		}
	}
}
