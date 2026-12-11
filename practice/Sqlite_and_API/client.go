package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func HealthCheck(client *http.Client) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Get("http://localhost:8080/health")
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	statusCode, body = resp.StatusCode, string(data)
	return statusCode, body, err
}

func GetAllClassrooms(client *http.Client) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Get("http://localhost:8080/classrooms")
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	statusCode, body = resp.StatusCode, string(data)
	return statusCode, body, err
}

func GetParticularClassroom(client *http.Client, room string) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Get(fmt.Sprintf("http://localhost:8080/classrooms/%s", room))
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	statusCode, body = resp.StatusCode, string(data)
	return statusCode, body, err
}

type InputData struct {
	Classroom string `json:"classroom"`
	RoomType  string `json:"roomType"`
	Size      int    `json:"size"`
}

func AddNewClassroom(client *http.Client, classroom string, roomType string,
	size int) (statusCode int, body string, err error) {
	var jsonData []byte
	jsonData, err = json.Marshal(map[string]any{
		"classroom": classroom,
		"roomType":  roomType,
		"size":      size,
	})
	if err != nil {
		return 404, "", err
	}
	var resp *http.Response
	resp, err = client.Post("http://localhost:8080/classrooms", "encoding/json",
		bytes.NewBuffer(jsonData))
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var outputData []byte
	outputData, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	return resp.StatusCode, string(outputData), nil
}

func DeleteClassroom(client *http.Client, room string, id int) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Post(fmt.Sprintf("http://localhost:8080/classrooms/%s", room), "text/plain",
		strings.NewReader(strconv.Itoa(id)))
	if err != nil {
		return 500, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	return resp.StatusCode, string(data), nil
}

func main() {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	scanner := bufio.NewScanner(os.Stdin)
	var err error
	for scanner.Scan() {
		data := scanner.Text()
		args := strings.Split(data, " ")
		if len(args) < 2 {
			fmt.Println("input is too small")
			continue
		}
		if args[0] != "./client" {
			fmt.Println("incorrect input, first item should be ./client but is", args[0])
			continue
		}
		switch {
		case len(args) == 2 && args[1] == "healthcheck":
			statusCode, resp, queryErr := HealthCheck(&client)
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		case len(args) == 2 && args[1] == "list":
			statusCode, resp, queryErr := GetAllClassrooms(&client)
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		case len(args) == 3 && args[1] == "get_classroom":
			statusCode, resp, queryErr := GetParticularClassroom(&client, args[2])
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		case len(args) == 4 && args[1] == "delete":
			var id int
			id, err = strconv.Atoi(args[3])
			if err != nil {
				fmt.Println("unknown id =", args[3])
				continue
			}
			statusCode, resp, queryErr := DeleteClassroom(&client, args[2], id)
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		case len(args) == 5 && args[1] == "add":
			var size int
			size, err = strconv.Atoi(args[4])
			if err != nil {
				fmt.Println("unknown value for size", size)
				continue
			}
			statusCode, resp, queryErr := AddNewClassroom(&client, args[2], args[3], size)
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		default:
			fmt.Println("unknown query")
		}
	}
	if err = scanner.Err(); err != nil {
		fmt.Println("error while reading:", err)
	}
}
