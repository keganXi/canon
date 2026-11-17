package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

type Config struct {
	db *sql.DB
	rows sql.DB
}


func (c *Config) Open() error {
	db, err := sql.Open("sqlite3", "./kjv.sql")
	if err != nil {
		return err
	} 
	c.db = db
	return nil
}


