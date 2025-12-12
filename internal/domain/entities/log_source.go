package entities

// LogSource represents a log source, which can be either local or remote.
type LogSource struct {
	path     string
	isRemote bool
}

// NewLocal creates a new LogSource pointing to a local source.
func NewLocal(path string) *LogSource {
	return &LogSource{
		path:     path,
		isRemote: false,
	}
}

// NewRemote creates a new LogSource pointing to a remote source (URL).
func NewRemote(url string) *LogSource {
	return &LogSource{
		path:     url,
		isRemote: true,
	}
}

// Path returns the path or URL of the LogSource.
func (l *LogSource) Path() string {
	return l.path
}

// IsRemote returns true if the LogSource is remote, false otherwise.
func (l *LogSource) IsRemote() bool {
	return l.isRemote
}
