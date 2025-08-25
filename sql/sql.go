package sqldb

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Store struct {
	instance *sql.DB
	err      error
}

func (s *Store) Open(path string) (func() error, error) {
	s.instance, s.err = sql.Open("sqlite", path)
	return s.instance.Close, s.err
}

func (s *Store) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return s.instance.Query(query, args...)
}

func (s *Store) Exec(query string, args ...interface{}) (sql.Result, error) {
	return s.instance.Exec(query, args...)
}
