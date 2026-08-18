package intercept

import (
	"errors"
	"testing"
)

type mockBackend struct {
	data  []byte
	off   int64
	calls int
	err   error
}

func (m *mockBackend) Write(data []byte, off int64) (uint32, error) {
	m.calls++
	m.data = append([]byte(nil), data...)
	m.off = off
	if m.err != nil {
		return 0, m.err
	}
	return uint32(len(data)), nil
}

func newWriter(path string, mock *mockBackend) (Writer, *int) {
	lines := 0
	return Writer{
		Path:         path,
		Allow:        func(path string) bool { return path == "note.txt" || path == "run.sh" },
		WriteBackend: mock.Write,
		OnConverted:  func(n int) { lines += n },
	}, &lines
}

func TestWriterConvertsText(t *testing.T) {
	mock := &mockBackend{}
	w, lines := newWriter("note.txt", mock)

	written, err := w.Write([]byte("a\nb\n"), 12)
	if err != nil || written != 4 {
		t.Fatalf("Write() = %d, %v", written, err)
	}
	if string(mock.data) != "a\r\nb\r\n" || mock.off != 12 || mock.calls != 1 || *lines != 2 {
		t.Fatalf("mock = data:%q off:%d calls:%d lines:%d", mock.data, mock.off, mock.calls, *lines)
	}
}

func TestWriterPassesExcludedAndBinaryData(t *testing.T) {
	tests := []struct {
		name string
		path string
		data []byte
	}{
		{"excluded extension", "image.png", []byte("a\nb\n")},
		{"binary data", "note.txt", []byte{'a', 0, '\n'}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockBackend{}
			w, lines := newWriter(tt.path, mock)
			_, err := w.Write(tt.data, 0)
			if err != nil || string(mock.data) != string(tt.data) || *lines != 0 {
				t.Fatalf("mock data:%q lines:%d err:%v", mock.data, *lines, err)
			}
		})
	}
}

func TestWriterPreservesShebang(t *testing.T) {
	mock := &mockBackend{}
	w, lines := newWriter("run.sh", mock)

	_, err := w.Write([]byte("#!/bin/sh\necho ok\n"), 0)
	if err != nil || string(mock.data) != "#!/bin/sh\necho ok\r\n" || *lines != 1 {
		t.Fatalf("mock data:%q lines:%d err:%v", mock.data, *lines, err)
	}
}

func TestWriterReturnsBackendError(t *testing.T) {
	want := errors.New("write failed")
	mock := &mockBackend{err: want}
	w, lines := newWriter("note.txt", mock)

	written, err := w.Write([]byte("a\n"), 0)
	if !errors.Is(err, want) || written != 0 || *lines != 0 {
		t.Fatalf("Write() = %d, %v; lines = %d", written, err, *lines)
	}
}

func TestWriterTracksExpandedOffset(t *testing.T) {
	var stored []byte
	backend := func(data []byte, off int64) (uint32, error) {
		end := int(off) + len(data)
		if end > len(stored) {
			stored = append(stored, make([]byte, end-len(stored))...)
		}
		copy(stored[int(off):], data)
		return uint32(len(data)), nil
	}
	w := Writer{Path: "note.txt", Allow: func(string) bool { return true }, WriteBackend: backend}

	if _, err := w.Write([]byte("line1\n"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("line2\n"), 6); err != nil {
		t.Fatal(err)
	}
	if string(stored) != "line1\r\nline2\r\n" {
		t.Fatalf("stored = %q", stored)
	}
}
