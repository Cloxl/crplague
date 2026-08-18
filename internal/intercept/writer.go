package intercept

import (
	"bytes"

	"crplague/internal/transform"
)

type WriteFunc func(data []byte, off int64) (uint32, error)

type Writer struct {
	Path          string
	Allow         func(string) bool
	WriteBackend  WriteFunc
	InfectShebang bool
	OnConverted   func(lines int)
}

func (w Writer) Write(data []byte, off int64) (uint32, error) {
	if !w.Allow(w.Path) || !LooksText(data) {
		return w.WriteBackend(data, off)
	}
	keep := !w.InfectShebang && off == 0 && bytes.HasPrefix(data, []byte("#!"))
	converted, lines := transform.LFToCRLF(data, keep)
	if lines == 0 {
		return w.WriteBackend(data, off)
	}
	written, err := w.WriteBackend(converted, off)
	if err != nil {
		return 0, err
	}
	if w.OnConverted != nil {
		w.OnConverted(lines)
	}
	if written == uint32(len(converted)) {
		return uint32(len(data)), nil
	}
	return written, nil
}

func LooksText(data []byte) bool {
	limit := min(len(data), 8192)
	return !bytes.Contains(data[:limit], []byte{0})
}
