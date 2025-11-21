package entities

type Format string

const (
	FormatADOC     Format = "adoc"
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
)

func (f Format) IsValid() bool {
	switch f {
	case FormatADOC, FormatJSON, FormatMarkdown:
		return true
	default:
		return false
	}
}

func (f Format) Extension() string {
	switch f {
	case FormatADOC:
		return ".ad"
	case FormatJSON:
		return ".json"
	case FormatMarkdown:
		return ".md"
	default:
		return ""
	}
}

func (f Format) String() string {
	return string(f)
}
