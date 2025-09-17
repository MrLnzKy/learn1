package main

import (
	"bufio"
	"strings"
	"testing"
)

func testaddTask(t *testing.T){
	todos = []task{}

	input := "learn Go\n"
	reader := bufio.NewReader(strings.NewReader(input))
	addTask(reader)

	if len(todos) !=1{
		t.Errorf("expected 1 task, got %d", len(todos))
	}
	if todos[0].Text != "learn Go"{
		t.Errorf("expected task text 'learn Go', got '%s'", todos[0].Text)

	}
	if todos[0].Done{
		t.Errorf("expected task to be not done, but it was done")
	}
}

func testmarktaskDone(t *testing.T){
	todos = []task{{Text: "test task", Done: false}}

	input := "1\n"
	reader := bufio.NewReader(strings.NewReader(input))
	markTaskDone(reader)

	if !todos[0].Done{
		t.Errorf("excepted task to be marked as done, but it wasnt")
	}
}