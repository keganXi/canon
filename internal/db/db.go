package db

import (
	"strconv"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)


type Book struct {
	book string 
	verse int 
	content string
}


func Open() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./internal/db/kjv.db")
	if err != nil {
		return nil, err
	} 
	return db, nil
}


func GetBook(db *sql.DB, v string) (map[string]string, error) {
	rows, err := db.Query("SELECT book, verse, content from bible_fts WHERE book = ?", v)
	if err != nil {
		return nil, err 
	}

	defer rows.Close()

	books := make(map[string]string)
	for rows.Next() {
		var book string 
		var verse int 
		var content string
		if err = rows.Scan(&book, &verse, &content); err != nil {
			return nil, err
		}
		books["book"] = book 
		books["verse"] = strconv.Itoa(verse)
		books["content"] = content 
	}

	return books, nil
}


func AllBooks(db *sql.DB) (map[string]string, error) {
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

