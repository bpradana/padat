package padat

import (
	"encoding/binary"
	"io"
)

func appendInt(b []byte, v int) []byte { return binary.AppendUvarint(b, uint64(v)) }

func intSize(v int) int {
	n := 1
	for v >= 128 {
		n++
		v >>= 7
	}
	return n
}

// readVar enforces unsigned LEB128 minimality and rejects overflow.
func readVar(r io.ByteReader) (uint64, int, error) {
	var n uint64
	for i := 0; i < 10; i++ {
		b, err := r.ReadByte()
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return 0, 0, ErrFormat
		}
		if err != nil {
			return 0, 0, err
		}
		if i == 9 && b > 1 {
			return 0, 0, ErrFormat
		}
		n |= uint64(b&127) << (7 * i)
		if b < 128 {
			if i > 0 && b == 0 {
				return 0, 0, ErrFormat
			}
			return n, i + 1, nil
		}
	}
	return 0, 0, ErrFormat
}

type cursor struct {
	data []byte
	pos  int
	bad  bool
}

func (c *cursor) ReadByte() (byte, error) {
	if c.pos == len(c.data) {
		return 0, io.EOF
	}
	b := c.data[c.pos]
	c.pos++
	return b, nil
}

func (c *cursor) u(limit int) int {
	if c.bad || c.pos >= len(c.data) || limit < 0 {
		c.bad = true
		return 0
	}
	if b := c.data[c.pos]; b < 0x80 {
		c.pos++
		if int(b) <= limit {
			return int(b)
		}
		c.bad = true
		return 0
	}
	return c.long(limit)
}

func (c *cursor) long(limit int) int {
	n, width := binary.Uvarint(c.data[c.pos:])
	if width <= 0 || c.data[c.pos+width-1] == 0 || n > uint64(limit) {
		c.bad = true
		return 0
	}
	c.pos += width
	return int(n)
}

func (c *cursor) take(n int) []byte {
	if c.bad || n < 0 || n > len(c.data)-c.pos {
		c.bad = true
		return nil
	}
	b := c.data[c.pos : c.pos+n]
	c.pos += n
	return b
}

func (c *cursor) byte() byte {
	if c.pos >= len(c.data) {
		c.bad = true
		return 0
	}
	b := c.data[c.pos]
	c.pos++
	return b
}

func (c *cursor) done() bool { return !c.bad && c.pos == len(c.data) }
