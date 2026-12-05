package capture

import "testing"

func TestCheckTCPDumpArgs(t *testing.T) {
	ok := [][]string{
		{"-i", "eth0", "-w", "/var/lib/testudo/captures/s1/tcpdump-td-001-x-20261205-100000.pcap", "-s", "0", "-n", "-U"},
		{"-i", "any", "-w", "/c/tcpdump-a.pcap", "-s", "0", "-n", "-U", "-Z", "root", "-C", "50", "tcp and host 192.0.2.1 and port 443"},
	}
	for _, a := range ok {
		if err := CheckTCPDumpArgs(a); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	bad := [][]string{
		nil,
		{"-i", "eth0"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "-z", "/bin/sh"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "-C", "1", "-z", "/tmp/x", "port 22"},
		{"-i", "eth0", "-w", "/etc/shadow"},
		{"-i", "eth0", "-w", "/c/../etc/tcpdump-a.pcap"},
		{"-i", "eth0", "-w", "relative/tcpdump-a.pcap"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "-r", "/etc/shadow"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "-Z", "nobody"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "port 22", "and port 23"},
		{"-i", "eth0", "-w", "/c/tcpdump-a.pcap", "-F"},
		{"-i", "-w", "-w", "/c/tcpdump-a.pcap"},
	}
	for _, a := range bad {
		if err := CheckTCPDumpArgs(a); err == nil {
			t.Errorf("%v: allowed", a)
		}
	}
}
