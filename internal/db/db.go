package db

import (
	"log"
	"strconv"
	"database/sql"
	"sync"
	_ "github.com/mattn/go-sqlite3"
)


type Content struct {
	Verse string 
	Text string
}


type Book struct {
	Book string 
	Content []Content 
}


type DBConfig struct {
	once sync.Once
	db *sql.DB 
}


func (c *DBConfig) GetDB() *sql.DB {
	return c.db
}


func (c *DBConfig) Init() {
	c.once.Do(func() {
		db, err := sql.Open("sqlite3", "./internal/db/kjv.db")
		if err != nil {
			log.Fatal(err)	
		}
		c.db = db
	})
}


func (c *DBConfig) GetBook(v string) (Book, error) {
	rows, err := c.db.Query("SELECT book, verse, content from bible_fts WHERE book = ?", v)
	if err != nil {
		return Book{}, err 
	}

	defer rows.Close()

	books := Book{}
	subContent := Content{}
	for rows.Next() {
		var book string 
		var verse int 
		var content string
		if err = rows.Scan(&book, &verse, &content); err != nil {
			return Book{}, err
		}
		books.Book = book 
		subContent.Verse = strconv.Itoa(verse) 
		subContent.Text = content
		books.Content = append(books.Content, subContent)
	}
	return books, nil
}


func (c *DBConfig) AllBooks() (map[string]string, error) {
	rows, err := c.db.Query("SELECT book, content FROM bible_fts")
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

