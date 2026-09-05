package tcpframe

import (
	"encoding/binary"
	"fmt"
	"io"
)

const MaxFrameSize = 8 * 1024 * 1024

func Read(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size == 0 {
		return nil, fmt.Errorf("empty frame")
	}
	if size > MaxFrameSize {
		return nil, fmt.Errorf("frame too large: %d > %d", size, MaxFrameSize)
	}
	body := make([]byte, int(size))
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body, nil
}

func Write(w io.Writer, body []byte) error {
	if len(body) == 0 {
		return fmt.Errorf("empty frame")
	}
	if len(body) > MaxFrameSize {
		return fmt.Errorf("frame too large: %d > %d", len(body), MaxFrameSize)
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(body)))
	if err := writeFull(w, header[:]); err != nil {
		return err
	}
	return writeFull(w, body)
}

func writeFull(w io.Writer, body []byte) error {
	for len(body) > 0 {
		n, err := w.Write(body)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		body = body[n:]
	}
	return nil
}
