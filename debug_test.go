package main

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/mukangt/godlt/message"
)

func TestDebugDLT(t *testing.T) {
	conn, err := net.Dial("tcp", "127.0.0.1:3490")
	if err != nil {
		t.Fatal("Connection failed:", err)
	}
	defer conn.Close()

	buf := make([]byte, 0, 65536)
	tmp := make([]byte, 4096)
	count := 0

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		n, err := conn.Read(tmp)
		if err != nil {
			break
		}
		buf = append(buf, tmp[:n]...)

		for {
			if len(buf) < 4 {
				break
			}

			msgLen := binary.BigEndian.Uint16(buf[2:4])
			if msgLen < 4 {
				buf = buf[1:]
				continue
			}
			if len(buf) < int(msgLen) {
				break
			}

			msg, err := message.CreateFromBytes(buf[:msgLen], false, "")
			if err != nil {
				t.Logf("Parse error: %v", err)
			} else {
				s := msg.String()
				t.Logf("[%d] len=%d %s", count, msgLen, s)
				count++
				if count >= 5 {
					break
				}
			}
			buf = buf[msgLen:]
		}
		if count >= 5 {
			break
		}
	}
	if count == 0 {
		t.Fatal("No messages received")
	}
	t.Logf("Received %d messages successfully", count)
}
