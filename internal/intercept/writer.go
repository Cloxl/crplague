package intercept

import (
	"bytes"
	"sync"

	"crplague/internal/transform"
)

type WriteFunc func(data []byte, off int64) (uint32, error)

type Writer struct {
	Path          string
	Allow         func(string) bool
	WriteBackend  WriteFunc
	InfectShebang bool
	OnConverted   func(lines int)
	mu            sync.Mutex
	logicalEnd    int64
	physicalEnd   int64
	hasWrite      bool
}

func (w *Writer) Write(data []byte, off int64) (uint32, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	payload := data
	lines := 0
	if w.Allow(w.Path) && LooksText(data) {
		keep := !w.InfectShebang && off == 0 && bytes.HasPrefix(data, []byte("#!"))
		payload, lines = transform.LFToCRLF(data, keep)
	}
	backendOff := off
	if w.hasWrite && off == w.logicalEnd {
		backendOff = w.physicalEnd
	}
	written, err := w.WriteBackend(payload, backendOff)
	if err != nil {
		return 0, err
	}
	w.hasWrite = true
	w.logicalEnd = off + int64(len(data))
	w.physicalEnd = backendOff + int64(written)
	if lines > 0 && w.OnConverted != nil {
		w.OnConverted(lines)
	}
	if lines > 0 && written == uint32(len(payload)) {
		return uint32(len(data)), nil
	}
	return written, nil
}

func LooksText(data []byte) bool {
	limit := min(len(data), 8192)
	return !bytes.Contains(data[:limit], []byte{0})
}
