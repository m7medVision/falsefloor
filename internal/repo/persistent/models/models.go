package models

import "github.com/skudra-go/ant"

type Record struct {
	ID  int64
	Doc []byte
}

func (Record) Configure(b *ant.ModelBuilder[Record]) {
	b.Table("staff")
}

type DecoyUser struct {
	ID  int64
	Doc []byte
}

func (DecoyUser) Configure(b *ant.ModelBuilder[DecoyUser]) {
	b.Table("decoy_users")
}

type DecoyConfig struct {
	ID  int64
	Doc []byte
}

func (DecoyConfig) Configure(b *ant.ModelBuilder[DecoyConfig]) {
	b.Table("decoy_config")
}

type DecoyLegacyStaff struct {
	ID  int64
	Doc []byte
}

func (DecoyLegacyStaff) Configure(b *ant.ModelBuilder[DecoyLegacyStaff]) {
	b.Table("decoy_legacy_staff")
}

type DecoyHit struct {
	ID  int64
	Doc []byte
}

func (DecoyHit) Configure(b *ant.ModelBuilder[DecoyHit]) {
	b.Table("decoy_hits")
}

type AppDB struct {
	ant.Context
	Records          ant.Table[Record]
	DecoyUsers       ant.Table[DecoyUser]
	DecoyConfig      ant.Table[DecoyConfig]
	DecoyLegacyStaff ant.Table[DecoyLegacyStaff]
	DecoyHits        ant.Table[DecoyHit]
}
