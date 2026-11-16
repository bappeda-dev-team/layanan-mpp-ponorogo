package migrations

import "io/fs"

// Names returns ordered schema migrations or seeds from the embedded filesystem.
func Names(seed bool) ([]string, error) {
	pattern := "*.sql"
	if seed {
		pattern = "seeds/*.sql"
	}
	return fs.Glob(Files, pattern)
}
