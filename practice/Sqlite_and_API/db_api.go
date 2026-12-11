package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type ClassroomData struct {
	id        int
	classroom string
	roomType  *sql.NullString
	size      int
}

type PostData struct {
	Classroom string  `json:"classroom"`
	RoomType  *string `json:"roomType"`
	Size      int     `json:"size"`
}

func (class ClassroomData) String() string {
	if class.roomType == nil {
		return fmt.Sprintf("%d   %s   NULL   %d\n", class.id, class.classroom, class.size)
	}
	return fmt.Sprintf("%d   %s   %s   %d\n", class.id, class.classroom, class.roomType.String, class.size)
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	mux := http.NewServeMux()
	db, err := sql.Open("sqlite3", "classrooms.db")
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		return
	}
	mux.HandleFunc("GET /classrooms", func(w http.ResponseWriter, req *http.Request) {
		var res *sql.Rows
		res, err = db.Query(`
			SELECT *  FROM Classrooms
		`)
		if err != nil {
			w.WriteHeader(500)
			_, _ = w.Write([]byte("query to database failed\n"))
			log.Error("failed to get data from database", "error", err, "method", req.Method)
			return
		}
		defer res.Close()
		data := make(map[int]map[string]any)
		for res.Next() {
			var class ClassroomData
			err = res.Scan(&class.id, &class.classroom, &class.roomType, &class.size)
			if err != nil {
				w.WriteHeader(500)
				_, _ = w.Write([]byte("couldn't read the whole data\n"))
				log.Error("error while reading data from database", "error", err, "method", req.Method)
				return
			}
			data[class.id] = map[string]any{
				"classroom": class.classroom,
				"roomType":  class.roomType.String,
				"size":      class.size,
			}
		}
		resp, _ := json.Marshal(data)
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(resp)
		if err != nil {
			w.WriteHeader(500)
			_, _ = w.Write([]byte("error while writing data"))
			log.Error("failed to write output", "error", err, "method", req.Method)
			return
		}
		w.WriteHeader(200)
		log.Info("successfully extracted data from database", "method", req.Method)
	})
	mux.HandleFunc("GET /classrooms/{room}", func(w http.ResponseWriter, req *http.Request) {
		room := req.PathValue("room")
		if len(room) != 4 || room[0:1] != "R" {
			w.WriteHeader(200)
			_, _ = w.Write([]byte("no such room in the university\n"))
			log.Info("user asked for incorrect room", "method", req.Method, "room", room)
			return
		}
		var floor, roomNumber int
		floor, err = strconv.Atoi(room[1:2])
		if err != nil || floor < 2 || floor > 4 {
			w.WriteHeader(200)
			_, _ = w.Write([]byte("incorrect floor number\n"))
			log.Info("user asked for incorrect room", "method", req.Method, "room", room)
			return
		}
		roomNumber, err = strconv.Atoi(room[2:])
		if err != nil || roomNumber < 1 || roomNumber > 10 {
			w.WriteHeader(200)
			_, _ = w.Write([]byte("incorrect room on the floor\n"))
			log.Info("user asked for incorrect room", "method", req.Method, "room", room)
			return
		}
		var res *sql.Rows
		res, err = db.Query(`
			SELECT * FROM Classrooms WHERE classroom = ?
		`, room)
		if err != nil {
			w.WriteHeader(500)
			fmt.Println("query to database failed")
			log.Error("failed to get data from database", "method", req.Method, "room", room)
			return
		}
		defer res.Close()
		data := make([]ClassroomData, 0)
		for res.Next() {
			var class ClassroomData
			err = res.Scan(&class.id, &class.classroom, &class.roomType, &class.size)
			if err != nil {
				w.WriteHeader(500)
				_, _ = w.Write([]byte("couldn't read whole data\n"))
				log.Error("error while reading data from database", "error", err, "method", req.Method,
					"room", room)
				return
			}
			data = append(data, class)
		}
		if len(data) == 0 {
			w.WriteHeader(400)
			_, _ = w.Write([]byte("no such room in the university"))
			log.Error("did not find room in the database", "method", req.Method, "room", room)
			return
		}
		if len(data) != 1 {
			panic(fmt.Sprintf("two rooms with name %s", room))
		}
		resp, _ := json.Marshal(map[string]any{
			"id":        data[0].id,
			"classroom": data[0].classroom,
			"roomType":  data[0].roomType.String,
			"size":      data[0].size,
		})
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(resp)
		if err != nil {
			w.WriteHeader(500)
			_, _ = w.Write([]byte("couldn't write data\n"))
			log.Error("error while writing data", "error", err, "method", req.Method, "room", room)
			return
		}
		w.WriteHeader(200)
		log.Info("successfully found room", "method", req.Method, "room", room)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, req *http.Request) {
		resp, _ := json.Marshal(map[string]string{
			"message": "server works",
		})
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(resp)
		if err != nil {
			w.WriteHeader(500)
			log.Error("error while writing data in health endpoint", "error", err, "method", req.Method)
		} else {
			w.WriteHeader(200)
			log.Info("healthcheck finished successfully", "method", req.Method)
		}
	})
	mux.HandleFunc("POST /classrooms", func(w http.ResponseWriter, req *http.Request) {
		var data PostData
		err = json.NewDecoder(req.Body).Decode(&data)
		if err != nil {
			w.WriteHeader(400)
			_, _ = w.Write([]byte("incorrect input"))
			log.Error("incorrect json input in add", "error", err, "method", req.Method)
			return
		}
		fmt.Println(data.Classroom, data.RoomType, data.Size)
		_, err = db.Exec(`
			INSERT INTO Classrooms (classroom, roomType, size)
			VALUES (?, ?, ?)
		`, data.Classroom, data.RoomType, data.Size)
		if err != nil {
			w.WriteHeader(500)
			_, _ = w.Write([]byte("couldn't add data to database"))
			log.Error("error while inserting into database", "error", err, "method", req.Method)
		}
		w.WriteHeader(200)
		log.Info("successfully added data into database", "method", req.Method)
	})
	mux.HandleFunc("POST /classrooms/{room}", func(w http.ResponseWriter, req *http.Request) {
		var data []byte
		data, err = io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(400)
			_, _ = w.Write([]byte("incorrect input"))
			log.Error("incorrect input in delete", "error", err, "method", req.Method)
			return
		}
		var id int64
		id, err = strconv.ParseInt(string(data), 10, 32)
		_, err = db.Exec(`
			DELETE FROM Classrooms WHERE id = ?
		`, id)
		if err != nil {
			w.WriteHeader(500)
			_, _ = w.Write([]byte("couldn't delete data from database"))
			log.Error("error while deleting from database", "error", err, "method", req.Method)
		}
		w.WriteHeader(200)
		log.Info("successfully deleted data from database", "method", req.Method)
	})
	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err = <-serverErr:
		if err != nil && errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			return
		}
	case <-ctx.Done():
		log.Info("shut down server")
	}
	shutDownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = server.Shutdown(shutDownCtx); err != nil {
		log.Error("failed to shut down server", "error", err)
		server.Close()
	}
	log.Info("Server closed")
}
