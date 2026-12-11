package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type ClassroomData struct {
	id        int
	classroom string
	roomType  *sql.NullString
	size      int
}

func (class ClassroomData) String() string {
	if class.roomType == nil {
		return fmt.Sprintf("%d   %s   NULL   %d", class.id, class.classroom, class.size)
	}
	return fmt.Sprintf("%d   %s   %s   %d", class.id, class.classroom, class.roomType.String, class.size)
}

func main() {
	db, err := sql.Open("sqlite3", "./classrooms.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS Classrooms (
		    id INTEGER PRIMARY KEY,
		    classroom text NOT NULL,
		    roomType text,
		    size INTEGER NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE UNIQUE INDEX classrooms_unique
		ON Classrooms (classroom)
	`)
	/*
		for floor := 2; floor <= 4; floor++ {
			for room := 1; room <= 10; room++ {
				roomString := "R" + strconv.Itoa(floor)
				if room <= 9 {
					roomString += "0" + strconv.Itoa(room)
				} else {
					roomString += strconv.Itoa(room)
				}
				roomType := "office"
				sz := 30
				if room == 2 || room == 3 {
					roomType = "restroom"
					sz = 0
				} else if room == 1 || room == 4 {
					roomType = "lecture room"
					sz = 300
				} else if room == 5 {
					roomType = "big office"
					sz = 80
				}
				_, err = db.Exec(`
						INSERT INTO Classrooms (classroom, roomType, size)
						VALUES (?, ?, ?)
					`, roomString, roomType, sz)
				if err != nil {
					log.Fatal(err)
				}
			}
		}
	*/
	res, err := db.Query(`
		SELECT * FROM Classrooms ORDER BY size
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Close()
	for res.Next() {
		var class ClassroomData
		err = res.Scan(&class.id, &class.classroom, &class.roomType, &class.size)
		fmt.Println(class)
	}
}
