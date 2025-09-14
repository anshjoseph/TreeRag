package repository

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func GetSqlConn() (*gorm.DB, error) {
	// Pure-Go driver: modernc.org/sqlite
	db, err := gorm.Open(sqlite.Open("file:test.db?cache=shared&_pragma=journal_mode(WAL)"), &gorm.Config{})
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return db, nil
}
