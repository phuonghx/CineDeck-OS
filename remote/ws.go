package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

type WSConn struct {
	conn net.Conn
	br   *bufio.Reader
	wmu  sync.Mutex
}

func UpgradeWebSocket(w http.ResponseWriter, r *http.Request) (*WSConn, error) {
	if !strings.Contains(strings.ToLower(r.Header.Get("Upgrade")), "websocket") {
		return nil, errors.New("missing websocket upgrade header")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, errors.New("missing websocket key")
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("hijack not supported")
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	h := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(h[:])

	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := conn.Write([]byte(resp)); err != nil {
		conn.Close()
		return nil, err
	}

	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetNoDelay(true)
	}

	return &WSConn{conn: conn, br: rw.Reader}, nil
}

func (ws *WSConn) Close() error {
	return ws.conn.Close()
}

func (ws *WSConn) ReadText() ([]byte, error) {
	for {
		hdr := make([]byte, 2)
		if _, err := io.ReadFull(ws.br, hdr); err != nil {
			return nil, err
		}
		opcode := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7f)

		switch length {
		case 126:
			ext := make([]byte, 2)
			if _, err := io.ReadFull(ws.br, ext); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext))
		case 127:
			ext := make([]byte, 8)
			if _, err := io.ReadFull(ws.br, ext); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext)
		}

		if length > 1<<20 {
			return nil, errors.New("frame too large")
		}

		var mask [4]byte
		if masked {
			if _, err := io.ReadFull(ws.br, mask[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(ws.br, payload); err != nil {
				return nil, err
			}
			if masked {
				for i := range payload {
					payload[i] ^= mask[i%4]
				}
			}
		}

		switch opcode {
		case 0x8: // Close -> echo close frame cleanly
			_ = ws.writeFrame(0x8, nil)
			return nil, io.EOF
		case 0x9: // Ping -> Pong
			_ = ws.writeFrame(0xA, payload)
		case 0xA: // Pong
			continue
		case 0x1, 0x2: // Text / Binary
			return payload, nil
		}
	}
}

func (ws *WSConn) WriteText(msg []byte) error {
	return ws.writeFrame(0x1, msg)
}

func (ws *WSConn) writeFrame(opcode byte, payload []byte) error {
	ws.wmu.Lock()
	defer ws.wmu.Unlock()

	n := len(payload)
	var hdr []byte
	if n < 126 {
		hdr = []byte{0x80 | opcode, byte(n)}
	} else if n < 65536 {
		hdr = make([]byte, 4)
		hdr[0] = 0x80 | opcode
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
	} else {
		hdr = make([]byte, 10)
		hdr[0] = 0x80 | opcode
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
	}

	if _, err := ws.conn.Write(hdr); err != nil {
		return err
	}
	if n > 0 {
		_, err := ws.conn.Write(payload)
		return err
	}
	return nil
}
