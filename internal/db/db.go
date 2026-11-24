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


func GetChapters(db *sql.DB) (map[int]int, error) {
	rows, err := db.Query("SELECT DISTINCT id, chapter FROM verses LIMIT 8")
	if err != nil {
		return nil, err 
	}
	
	defer rows.Close()
	
	chapters := make(map[int]int)

	for rows.Next(){
		var id int
		var chapter int
		if err = rows.Scan(&id, &chapter); err != nil {
			return nil, err
		}
		// add to slice
		chapters[id] = chapter
	}
	return chapters, nil 
}

