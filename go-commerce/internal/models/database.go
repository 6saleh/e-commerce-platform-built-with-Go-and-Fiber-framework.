package models

import "database/sql"

// Database interface for dependency injection
type Database interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
	Prepare(query string) (*sql.Stmt, error)
	Begin() (*sql.Tx, error)
	Close() error
}

// DatabaseWrapper wraps sql.DB to implement our interface
type DatabaseWrapper struct {
	*sql.DB
}

func NewDatabaseWrapper(db *sql.DB) Database {
	return &DatabaseWrapper{db}
}

// GetSQLDB extracts the underlying *sql.DB from Database interface
func GetSQLDB(db Database) *sql.DB {
	if wrapper, ok := db.(*DatabaseWrapper); ok {
		return wrapper.DB
	}
	return nil
}