package main

/*"bufio"
"fmt"
"os"
"strings"*/


func main(){
	loadtask()
	startAPI()
	/*reader := bufio.NewReader(os.Stdin)
	loadtask()

	for{
		fmt.Println("\nTodo App")
		fmt.Println("1. add task")
		fmt.Println("2. list task")
		fmt.Println("3. Mark as done")
		fmt.Println("4. Delete task")
		fmt.Println("5. unmark task")
		fmt.Println("6. Exit")
		fmt.Println("enter your choice")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input{
		case "1":
			addTask(reader)
		case "2":
			listTask()
		case "3":
			markTaskDone(reader)
		case "4":
			deleteTask(reader)
		case "5":
			unmarkTask(reader)
		case "6":
			fmt.Println("Bye")
			return
		default:
			fmt.Println("invalid")
		}

	}*/
}
