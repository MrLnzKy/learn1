package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func startAPI(){
	http.HandleFunc("/tasks", handleTask)
	http.HandleFunc("/tasks/", handleTaskAction)

	fmt.Println("server run at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleTask(w http.ResponseWriter, r *http.Request){
	switch r.Method{
		case http.MethodGet:
			json.NewEncoder(w).Encode(todos)
		case http.MethodPost:
			var t task
			if err := json.NewDecoder(r.Body).Decode(&t); err !=nil{
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
			t.Done = false
			todos = append(todos, t)
			savetask()
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(t)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleTaskAction(w http.ResponseWriter, r *http.Request){
	parts := strings.Split(r.URL.Path, "/")
	if len(parts)<3{
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	idStr := parts[2]
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 || id > len(todos){
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	task := &todos[id-1]

	switch r.Method{
		case http.MethodPost:
			if len(parts)<4{
				http.Error(w, "missing action", http.StatusBadRequest)
			return
			}
			action := parts[3]
			if action == "done"{
				task.Done = true
			}else if action == "undone"{
				task.Done = false
			}else{
				http.Error(w, "unknown action", http.StatusBadRequest)
				return
			}
			savetask()
			json.NewEncoder(w).Encode(task)

		case http.MethodDelete:
			todos = append(todos[:id-1], todos[id:]...)
			savetask()
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "metdoh not allowed", http.StatusMethodNotAllowed)
	}

}