package transform

// LFToCRLF converts LF to CRLF and optionally preserves the first line.
func LFToCRLF(src []byte, preserveFirstLine bool) ([]byte, int) {
	out := make([]byte, 0, len(src)+len(src)/8)
	start := 0
	if preserveFirstLine {
		for i, b := range src {
			if b == '\n' {
				out = append(out, src[:i+1]...)
				start = i + 1
				break
			}
		}
	}
	added := 0
	for i := start; i < len(src); i++ {
		if src[i] == '\n' && (i == 0 || src[i-1] != '\r') {
			out = append(out, '\r')
			added++
		}
		out = append(out, src[i])
	}
	return out, added
}
