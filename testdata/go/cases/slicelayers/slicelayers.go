// Package slicelayers: the record of a slice crosses several calls on the way in (a method of a struct that holds the ledger), and a method that returns the
// slice on the way out (the shape of a ledger that a store fills and a caller scans). The fields of the record stay apart.
package slicelayers

import (
	"archive/zip"

	"example.com/cases/lib"
)

type Row struct {
	Key  string
	Name string
}

type DB struct{ rows []Row }

func (d *DB) Insert(r Row) { d.rows = append(d.rows, r) }
func (d *DB) Scan() []Row  { return d.rows }

type Store struct{ DB *DB }

func (s *Store) Take(name, id string) { s.DB.Insert(Row{Key: id, Name: name}) }

func Direct(zr *zip.Reader) {
	db := &DB{}
	st := &Store{DB: db}
	for _, file := range zr.File {
		st.Take("fixed", file.Name) // @source(direct)
	}
	for _, r := range db.Scan() {
		lib.Sink(r.Key)  // @sink(direct)
		lib.Sink(r.Name) // @sink(none)
	}
}
