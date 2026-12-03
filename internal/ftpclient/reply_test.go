package ftpclient

import (
	"bufio"
	"strings"
	"testing"
)

func TestParsePassive(t *testing.T) {
	tests := []struct {
		name string
		line string
		host string
		port int
	}{
		{
			name: "lab example",
			line: "227 Entering Passive Mode (127,0,0,1,195,80)",
			host: "127.0.0.1",
			port: 50000,
		},
		{
			name: "local network",
			line: "227 Entering Passive Mode (192,168,0,10,4,1)",
			host: "192.168.0.10",
			port: 1025,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			host, port, err := ParsePassive(test.line)
			if err != nil {
				t.Fatal(err)
			}

			if host != test.host {
				t.Errorf("host = %q, want %q", host, test.host)
			}

			if port != test.port {
				t.Errorf("port = %d, want %d", port, test.port)
			}
		})
	}
}

func TestParsePassiveRejectsMalformedReplies(t *testing.T) {
	lines := []string{
		"227 Entering Passive Mode",
		"227 Entering Passive Mode (127,0,0,1,1)",
		"227 Entering Passive Mode (127,0,0,1,999,1)",
		"227 Entering Passive Mode (127,0,0,1,0,0)",
	}

	for _, line := range lines {
		if _, _, err := ParsePassive(line); err == nil {
			t.Errorf("ParsePassive(%q) succeeded, want an error", line)
		}
	}
}

func TestReadReplyMultiline(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("211-Features:\r\n MDTM\r\n REST STREAM\r\n211 End\r\n"))

	reply, err := readReply(reader)
	if err != nil {
		t.Fatal(err)
	}

	if reply.Code != 211 {
		t.Errorf("code = %d, want 211", reply.Code)
	}

	if len(reply.Lines) != 4 {
		t.Fatalf("lines = %d, want 4", len(reply.Lines))
	}
}

func TestReadReplySingleLine(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("220 test FTP server ready\r\n"))

	reply, err := readReply(reader)
	if err != nil {
		t.Fatal(err)
	}

	if reply.Code != 220 {
		t.Errorf("code = %d, want 220", reply.Code)
	}
}
