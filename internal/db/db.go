package db

import (
	"database/sql"
	"log"
	_ "github.com/mattn/go-sqlite3"
)

type Config struct {
	db *sql.DB
	rows sql.DB
}


func (c *Config) Open() {
	db, err := sql.Open("sqlite3", "./kjv.sql")
	if err != nil {
		log.Fatal(err)
	} 
	c.db = db
}


