package db 

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

func TestData(t *testing.T) {
	db, err := sql.Open("sqlite3", "./kjv.sqlite")
	if err != nil {
		t.Fatal(err)
	}

	defer db.Close() 

	rows, err := db.Query("select count(*) as total from verses")
	if err != nil {
		t.Fatal(err)
	}

	defer rows.Close()

	var total int
	for rows.Next() {
		err = rows.Scan(&total)
		if err != nil {
			t.Fatal(err)
		}
	}

	if total != 31102 {
		t.Fatal(total)
	}

	t.Log(total)
}


