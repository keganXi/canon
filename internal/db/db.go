package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)


func Open() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./internal/db/kjv.db")
	if err != nil {
		return nil, err
	} 
	return db, nil
}


func GetBooks(db *sql.DB) (map[string]string, error) {
	rows, err := db.Query("SELECT DISTINCT book, content FROM bible_fts")
	if err != nil {
		return nil, err 
	}
	
	defer rows.Close()
	
	books := make(map[string]string)

	for rows.Next(){
		var book string
		var content string
		if err = rows.Scan(&book, &content); err != nil {
			return nil, err
		}
		// add to slice
		books[book] = content
	}
	return books, nil 
}

