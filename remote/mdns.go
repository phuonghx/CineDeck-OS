package main

import (
	"encoding/binary"
	"log"
	"net"
	"strings"
	"time"
)

const mdnsAddr = "224.0.0.251:5353"

// StartMDNS runs a zero-dependency mDNS responder for <hostLabel>.local -> current IPv4.
// It retries binding on boot until Wi-Fi (wlan0) is ready, so phones can always reach
// http://cinedeck.local:8888 even when DHCP assigns a new IP.
func StartMDNS(hostLabel string) {
	targetFQDN := strings.ToLower(strings.TrimSuffix(hostLabel, ".")) + ".local"

	go func() {
		addr, err := net.ResolveUDPAddr("udp4", mdnsAddr)
		if err != nil {
			log.Printf("[mDNS] resolve failed: %v", err)
			return
		}

		for {
			iface := pickActiveInterface()
			conn, err := net.ListenMulticastUDP("udp4", iface, addr)
			if err != nil {
				conn, err = net.ListenMulticastUDP("udp4", nil, addr)
			}
			if err != nil {
				log.Printf("[mDNS] waiting for network (%v), retrying in 5s...", err)
				time.Sleep(5 * time.Second)
				continue
			}

			ifName := "default"
			if iface != nil {
				ifName = iface.Name
			}
			log.Printf("[mDNS] active on %s -> %s", ifName, targetFQDN)

			// Send an unsolicited announcement immediately so caches learn our IP fast
			if ip, ok := detectLocalIPv4Bytes(); ok {
				_, _ = conn.WriteToUDP(buildMDNSAResponse(targetFQDN, ip), addr)
			}

			serveMDNS(conn, addr, targetFQDN)
			conn.Close()
			time.Sleep(3 * time.Second)
		}
	}()
}

func serveMDNS(conn *net.UDPConn, mcastAddr *net.UDPAddr, targetFQDN string) {
	buf := make([]byte, 1500)
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if n < 12 {
			continue
		}
		flags := binary.BigEndian.Uint16(buf[2:4])
		if flags&0x8000 != 0 {
			continue // ignore responses
		}
		qdCount := int(binary.BigEndian.Uint16(buf[4:6]))
		if qdCount == 0 {
			continue
		}

		off := 12
		matched := false
		unicast := false
		for i := 0; i < qdCount && off < n; i++ {
			name, nextOff, ok := parseDNSName(buf[:n], off)
			if !ok || nextOff+4 > n {
				break
			}
			qtype := binary.BigEndian.Uint16(buf[nextOff : nextOff+2])
			qclass := binary.BigEndian.Uint16(buf[nextOff+2 : nextOff+4])
			off = nextOff + 4

			if strings.ToLower(name) == targetFQDN && (qtype == 1 || qtype == 255) {
				matched = true
				if qclass&0x8000 != 0 {
					unicast = true
				}
				break
			}
		}
		if !matched {
			continue
		}

		ip, ok := detectLocalIPv4Bytes()
		if !ok {
			continue
		}
		resp := buildMDNSAResponse(targetFQDN, ip)
		if unicast && src != nil {
			_, _ = conn.WriteToUDP(resp, src)
		}
		_, _ = conn.WriteToUDP(resp, mcastAddr)
	}
}

func pickActiveInterface() *net.Interface {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var fallback *net.Interface
	for i := range ifaces {
		iface := &ifaces[i]
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagMulticast == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		hasV4 := false
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				hasV4 = true
				break
			}
		}
		if !hasV4 {
			continue
		}
		if strings.HasPrefix(iface.Name, "wlan") {
			return iface
		}
		if fallback == nil {
			fallback = iface
		}
	}
	return fallback
}

func parseDNSName(pkt []byte, off int) (string, int, bool) {
	var labels []string
	jumped := false
	endOff := off
	for steps := 0; steps < 64 && off < len(pkt); steps++ {
		l := int(pkt[off])
		if l == 0 {
			if !jumped {
				endOff = off + 1
			}
			return strings.Join(labels, "."), endOff, true
		}
		if l&0xC0 == 0xC0 {
			if off+1 >= len(pkt) {
				return "", off, false
			}
			ptr := int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3FFF)
			if !jumped {
				endOff = off + 2
				jumped = true
			}
			off = ptr
			continue
		}
		off++
		if off+l > len(pkt) {
			return "", off, false
		}
		labels = append(labels, string(pkt[off:off+l]))
		off += l
	}
	return "", off, false
}

func encodeDNSName(fqdn string) []byte {
	var out []byte
	for _, lbl := range strings.Split(strings.TrimSuffix(fqdn, "."), ".") {
		if len(lbl) == 0 || len(lbl) > 63 {
			continue
		}
		out = append(out, byte(len(lbl)))
		out = append(out, lbl...)
	}
	out = append(out, 0)
	return out
}

func buildMDNSAResponse(fqdn string, ip4 [4]byte) []byte {
	name := encodeDNSName(fqdn)
	pkt := make([]byte, 0, 12+len(name)+14)
	pkt = append(pkt, 0x00, 0x00, 0x84, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
	pkt = append(pkt, name...)
	pkt = append(pkt, 0x00, 0x01)
	pkt = append(pkt, 0x80, 0x01)
	pkt = append(pkt, 0x00, 0x00, 0x00, 120)
	pkt = append(pkt, 0x00, 0x04)
	pkt = append(pkt, ip4[0], ip4[1], ip4[2], ip4[3])
	return pkt
}

func detectLocalIPv4Bytes() ([4]byte, bool) {
	var out [4]byte
	ipStr := detectLocalIP()
	ip := net.ParseIP(ipStr).To4()
	if ip == nil || ip.IsUnspecified() {
		return out, false
	}
	copy(out[:], ip)
	return out, true
}
