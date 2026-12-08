package padat

// A decoded history window is split only when the ring wraps. Appending a
// verified block no longer shifts all the older bytes in the window.
type decodedHistory struct {
	data       []byte
	next, size int
}

func (h *decodedHistory) add(block []byte) {
	if len(h.data) == 0 {
		return
	}
	first := copy(h.data[h.next:], block)
	copy(h.data, block[first:])
	h.next = (h.next + len(block)) & (MaxWindowSize - 1)
	h.size = min(h.size+len(block), MaxWindowSize)
}

type historyView struct{ older, newer []byte }

func (h *decodedHistory) view() historyView {
	if h.size <= h.next {
		return historyView{newer: h.data[h.next-h.size : h.next]}
	}
	return historyView{older: h.data[MaxWindowSize-(h.size-h.next):], newer: h.data[:h.next]}
}

func (h historyView) size() int { return len(h.older) + len(h.newer) }

// copyFrom copies at most the remaining history. When a match spans into
// the current block the caller resumes with the append-only output prefix.
func (h historyView) copyFrom(dst []byte, offset int) int {
	if offset >= len(h.older) {
		return copy(dst, h.newer[offset-len(h.older):])
	}
	first := copy(dst, h.older[offset:])
	return first + copy(dst[first:], h.newer)
}
