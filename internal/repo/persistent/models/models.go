package models

import "github.com/skudra-go/ant"

type Record struct {
	ID  int64
	Doc []byte
}

func (Record) Configure(b *ant.ModelBuilder[Record]) {
	b.Table("staff")
}

type AppDB struct {
	ant.Context
	Records ant.Table[Record]
}
