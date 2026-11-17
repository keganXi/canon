package db 

import (
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

func (c *Config) TestData(t *testing.T) {
	err := c.Open()
	if err != nil {
		t.Fatal(err)
	}

	defer c.db.Close() 

	rows, err := c.db.Query("select count(*) as total from verses")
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


