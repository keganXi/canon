package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)


func Open() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./internal/db/kjv.sqlite")
	if err != nil {
		return nil, err
	} 
	return db, nil
}


func GetChapters(db *sql.DB) (map[int]string, error) {
	rows, err := db.Query("SELECT DISTINCT chapter, text FROM verses")
	if err != nil {
		return nil, err 
	}
	
	defer rows.Close()
	
	chapters := make(map[int]string)

	for rows.Next(){
		var chapter int
		var text string
		if err = rows.Scan(&chapter, &text); err != nil {
			return nil, err
		}
		// add to slice
		chapters[chapter] = text
	}
	return chapters, nil 
}

