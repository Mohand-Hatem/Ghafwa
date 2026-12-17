package catalog

import "gorm.io/gorm"

// store reads and writes catalog data in PostgreSQL.
// It is private to the module: other packages go through Module.
type store struct {
	db *gorm.DB
}

func newStore(db *gorm.DB) *store {
	return &store{db: db}
}
