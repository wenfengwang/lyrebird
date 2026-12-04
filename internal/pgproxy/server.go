package pgproxy

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"strings"
)

type Server struct {
	Listener net.Listener
}

func Listen(addr string) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s := &Server{Listener: ln}
	go s.serve()
	return s, nil
}

func (s *Server) Addr() string {
	return s.Listener.Addr().String()
}

func (s *Server) Close() error {
	return s.Listener.Close()
}

func (s *Server) serve() {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			return
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	if err := readStartup(reader, conn); err != nil {
		return
	}
	writeAuthOK(conn)
	writeParameter(conn, "server_version", "15.0")
	writeParameter(conn, "client_encoding", "UTF8")
	writeBackendKeyData(conn)
	writeReady(conn)
	for {
		typ, err := reader.ReadByte()
		if err != nil {
			return
		}
		length, err := readInt32(reader)
		if err != nil || length < 4 {
			return
		}
		body := make([]byte, length-4)
		if _, err := io.ReadFull(reader, body); err != nil {
			return
		}
		switch typ {
		case 'Q':
			query := strings.TrimRight(string(body), "\x00")
			if strings.Contains(strings.ToLower(query), "select") {
				writeSelectOne(conn)
			} else {
				writeError(conn, "only SELECT is implemented by the fixture")
			}
			writeReady(conn)
		case 'X':
			return
		default:
			writeError(conn, "unsupported message")
			writeReady(conn)
		}
	}
}

func readStartup(r *bufio.Reader, w io.Writer) error {
	for {
		length, err := readInt32(r)
		if err != nil {
			return err
		}
		body := make([]byte, length-4)
		if _, err := io.ReadFull(r, body); err != nil {
			return err
		}
		code := binary.BigEndian.Uint32(body[:4])
		if code == 80877103 {
			if _, err := w.Write([]byte("N")); err != nil {
				return err
			}
			continue
		}
		return nil
	}
}

func writeAuthOK(w io.Writer) {
	writeMessage(w, 'R', int32Bytes(0))
}

func writeParameter(w io.Writer, key, value string) {
	writeMessage(w, 'S', appendCString(appendCString(nil, key), value))
}

func writeBackendKeyData(w io.Writer) {
	body := append(int32Bytes(1), int32Bytes(1)...)
	writeMessage(w, 'K', body)
}

func writeReady(w io.Writer) {
	writeMessage(w, 'Z', []byte{'I'})
}

func writeSelectOne(w io.Writer) {
	var field []byte
	field = appendCString(field, "one")
	field = append(field, int32Bytes(0)...)
	field = append(field, int16Bytes(0)...)
	field = append(field, int32Bytes(23)...)
	field = append(field, int16Bytes(4)...)
	field = append(field, int32Bytes(-1)...)
	field = append(field, int16Bytes(0)...)
	rowDesc := append(int16Bytes(1), field...)
	writeMessage(w, 'T', rowDesc)

	row := append(int16Bytes(1), int32Bytes(1)...)
	row = append(row, '1')
	writeMessage(w, 'D', row)
	writeMessage(w, 'C', appendCString(nil, "SELECT 1"))
}

func writeError(w io.Writer, message string) {
	body := []byte{'S'}
	body = appendCString(body, "ERROR")
	body = append(body, 'M')
	body = appendCString(body, message)
	body = append(body, 0)
	writeMessage(w, 'E', body)
}

func writeMessage(w io.Writer, typ byte, body []byte) {
	_, _ = w.Write([]byte{typ})
	_, _ = w.Write(int32Bytes(int32(len(body) + 4)))
	_, _ = w.Write(body)
}

func readInt32(r io.Reader) (int32, error) {
	var buf [4]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(buf[:])), nil
}

func int32Bytes(value int32) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(value))
	return buf[:]
}

func int16Bytes(value int16) []byte {
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(value))
	return buf[:]
}

func appendCString(dst []byte, value string) []byte {
	dst = append(dst, value...)
	return append(dst, 0)
}
