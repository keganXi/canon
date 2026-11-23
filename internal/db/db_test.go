package db 

import (
	"github.com/stretchr/testify/assert"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)


func TestData(t *testing.T) {
	db, err := Open()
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
	
	assert.Equal(t, total, 31102)

	chapters, err := GetChapters(db)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(chapters), 8)
}


