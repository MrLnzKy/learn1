package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

func loadtask(){
	data, err := ioutil.ReadFile("task.txt")
	if err != nil{
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines{
		parts := strings.SplitN(line, "|", 2)
		if len(parts)!=2{
			continue
		}
		done := parts[0] == "1"
		todos = append(todos, task{
			Text: parts[1],
			Done: done,
		})
	}
}

func savetask(){
	lines := []string{}
	for _, task := range todos{
		doneFlag := "0"
		if task.Done{
			doneFlag = "1"
		}
		lines = append(lines, doneFlag+"|"+task.Text)
	}
	content := strings.Join(lines, "\n")
	err := ioutil.WriteFile("task.txt", []byte(content), 0644)
	if err != nil{
		fmt.Println("error saving task:", err)
	}
}