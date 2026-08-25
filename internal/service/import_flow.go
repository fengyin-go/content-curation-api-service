package service

import "collection/internal/importer"

type ImportFlow struct {
	parser *importer.Parser
	cache  map[string][]byte
}

func NewImportFlow(parser *importer.Parser) *ImportFlow {
	return &ImportFlow{parser: parser, cache: make(map[string][]byte)}
}

func (f *ImportFlow) Import(key, title string) {
	item := f.parser.Parse(title)
	f.cache[key] = append([]byte(nil), item.Title...)
}

func (f *ImportFlow) Cached(key string) string {
	return string(append([]byte(nil), f.cache[key]...))
}
