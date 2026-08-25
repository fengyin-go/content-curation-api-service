package importer

type ParsedItem struct {
	Title []byte
}

type Parser struct {
	buffer []byte
}

func (p *Parser) Parse(title string) ParsedItem {
	p.buffer = append(p.buffer[:0], title...)
	return ParsedItem{Title: append([]byte(nil), p.buffer...)}
}
