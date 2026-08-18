package config

import (
	"path/filepath"
	"strings"
)

var DefaultExtensions = []string{".txt", ".md", ".markdown", ".csv", ".tsv", ".json", ".xml", ".yaml", ".yml", ".toml", ".ini", ".conf", ".cfg", ".log", ".sh", ".bash", ".zsh", ".fish", ".go", ".py", ".js", ".ts", ".css", ".html", ".htm", ".sql"}

type Filter struct {
	extensions map[string]struct{}
}

func NewFilter(csv string) Filter {
	if strings.TrimSpace(csv) == "" {
		csv = strings.Join(DefaultExtensions, ",")
	}
	f := Filter{extensions: make(map[string]struct{})}
	for _, item := range strings.Split(csv, ",") {
		ext := strings.ToLower(strings.TrimSpace(item))
		if ext != "" && ext[0] != '.' {
			ext = "." + ext
		}
		if ext != "" {
			f.extensions[ext] = struct{}{}
		}
	}
	return f
}

func (f Filter) Allows(path string) bool {
	_, ok := f.extensions[strings.ToLower(filepath.Ext(path))]
	return ok
}
