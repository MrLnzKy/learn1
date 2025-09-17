package main

import (
	"bufio"
	"fmt"
	"strings"
)

type task struct{
	Text string
	Done bool
}

var todos []task

func addTask(reader *bufio.Reader){
	fmt.Println("enter task :")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	todos = append(todos, task{Text: text, Done: false})
	savetask()
	fmt.Println("Task Added!!!")
}

func listTask(){
	if len(todos)==0{
		fmt.Println("no task yet")
		return
	}
	fmt.Println("\n Your Task")
	for i, task := range todos{
		status := "X"
		if task.Done{
			status ="V"
		}
		fmt.Printf("%d. [%s] %s\n", i+1, status, task.Text)
	}
}

func markTaskDone(reader *bufio.Reader){
	if len(todos)== 0{
		fmt.Println("not taks to mark")
		return
	}
	listTask()
	fmt.Println("enter task number to mark as done")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	var index int
	fmt.Sscanf(input, "%d", &index)

	if index < 1 || index > len(todos){
		fmt.Println("Invalid task number")
		return
	}
	todos[index-1].Done = true
	savetask()
	fmt.Println("task mark as done")
}

func deleteTask(reader *bufio.Reader){
	if len(todos)== 0 {
		fmt.Println("no task to delete")
		return
	}
	listTask()
	fmt.Print("enter task number to delete: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	var index int
	fmt.Sscanf(input, "%d", &index)

	if index < 1 || index > len(todos){
		fmt.Println("invalid task number")
		return
	}

	deleted := todos[index-1]
	todos = append(todos[:index-1], todos[index:]... )
	savetask()
	fmt.Printf("task \"%s\" deleted.\n", deleted.Text)
}

func unmarkTask(reader *bufio.Reader){
	if len(todos) == 0 {
		fmt.Println("no task to unmark")
		return
	}
	listTask()
	fmt.Println("enter task number to unmark")
	input, _:= reader.ReadString('\n')
	input = strings.TrimSpace(input)

	var index int
	fmt.Sscanf(input, "%d", &index)

	if index < 0 || index > len(todos){
		fmt.Println("invalid task number")
		return
	}
	if !todos[index-1].Done{
		fmt.Println("task is already not marked as done")
		return
	}
	todos[index-1].Done = false
	savetask()
	fmt.Println("task unmarked as done")
}