package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type user struct {
	id       int
	username string
	email    string
	age      sql.NullInt64
}

func (u user) String() string {
	age := "NULL"
	if u.age.Valid {
		age = fmt.Sprint(u.age.Int64)
	}
	return fmt.Sprintf("%d %s %s %s", u.id, u.username, u.email, age)
}

func main() {
	path := "./my_database.db"
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := db.Query("SELECT * FROM Users ORDER BY age DESC")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	defer db.Close()
	for rows.Next() {
		var u user
		err = rows.Scan(&u.id, &u.username, &u.email, &u.age)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(u)
	}
}
