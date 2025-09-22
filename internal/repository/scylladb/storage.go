package scylladb

import "github.com/scylladb/gocqlx/v3"

type Storage struct {
	session *gocqlx.Session
}

func New(session *gocqlx.Session) *Storage {
	return &Storage{session: session}
	
}
