package store

import (
	"fmt"
	"os"
)

// Backup writes a consistent copy of the database to path, which must not
// exist. The copy is one compacted file with no -wal or -shm companions,
// so it is safe in a synced folder. It is private to the user.
func (s *Store) Backup(path string) error {
	if err := createPrivate(path); err != nil {
		return fmt.Errorf("back up db: %w", err)
	}
	// VACUUM INTO reads a name starting with "file:" as a URI.
	if _, err := s.db.Exec(`VACUUM INTO ?`, uri(path)); err != nil {
		os.Remove(path)
		return fmt.Errorf("back up db: %w", err)
	}
	return nil
}
