package main

import (
	"encoding/binary"
	"log"
	"net"

	"github.com/mukangt/godlt/message"
)

type LineMessage struct {
	Line string
}

func StartDLT(host, port string, msgChan chan<- LineMessage) (net.Conn, error) {
	conn, err := net.Dial("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, err
	}

	go readDLTMessages(conn, msgChan)
	return conn, nil
}

func readDLTMessages(conn net.Conn, msgChan chan<- LineMessage) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("DLT reader panic (recovered): %v", r)
		}
	}()
	defer conn.Close()
	defer close(msgChan)

	buf := make([]byte, 0, 65536)
	tmp := make([]byte, 4096)

	for {
		n, err := conn.Read(tmp)
		if err != nil {
			return
		}
		buf = append(buf, tmp[:n]...)

		for {
			if len(buf) < 4 {
				break
			}

			msgLen := binary.BigEndian.Uint16(buf[2:4])
			if msgLen < 4 || int(msgLen) > len(buf) {
				buf = buf[1:]
				continue
			}

			if len(buf) < int(msgLen) {
				break
			}

			msg, err := message.CreateFromBytes(buf[:msgLen], false, "")
			if err == nil {
				msgChan <- LineMessage{Line: msg.String()}
			}

			buf = buf[msgLen:]
		}
	}
}
