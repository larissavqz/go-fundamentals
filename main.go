package main

import "fmt"

func main() {
	title := "Estudar Go"
	done := false
	priority := 2
	hours := 1.5

	if done {
		fmt.Printf("Tarefa %v concluída!\n", title)
	} else {
		fmt.Printf("Tarefa %v pendente!\n", title)
	}

	if priority > 1 {
		fmt.Println("Prioridade alta!")
	} else {
		fmt.Println("Prioridade baixa!")
	}

	if hours > 2 {
		fmt.Println("Tarefa longa!")
	} else {
		fmt.Println("Tarefa curta!")
	}

	for i := 0; i < 5; i++ {
		fmt.Printf("Iteração %d\n", i)
	}

	done = true

	fmt.Println(taskLabel(title, done))

	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Erro:", err)
	} else {
		fmt.Println("Divisão de 10 por 0:", result)
	}

	fmt.Println("Prioridade alta?", isHighPriority(priority))

	valid, err := isValidTitle(title)
	if err != nil {
		fmt.Println("Erro:", err)
	} else {
		fmt.Println("Título válido?", valid)
	}

	task := Task{
		ID: 1,
		Title: "Estudar structs em Go",
		Done: false,
		Priority: 2,
		Description: "Estudar como criar e usar structs em Go",
	}

	task2 := Task{
		ID: 2,
		Title: "Estudar interfaces em Go",
		Done: true,
		Priority: 1,
		Description: "Estudar como criar e usar structs em Go2",
	}

	fmt.Println("Tarefa 1:", task)
	fmt.Println("Tarefa 2:", task2)
	fmt.Println("Tarefa 1 desc:", task.Description)
	fmt.Println("Tarefa 2 desc:", task2.Description)

	printTask(task)

	task.Reopen()
	fmt.Println("Tarefa 1 após reabrir:", task)

	task.Complete()
	fmt.Println("Tarefa 1 após concluir:", task)

	tasks := []Task{task, task2}
	
	tasks = append(tasks, Task{ID: 3, Title: "Estudar slice em Go", Priority: 3, Description: "Estudar como criar e usar slice em Go", Done: false},
						Task{ID: 4, Title: "Estudar slice em Go", Priority: 5, Description: "Estudar como criar e usar slice em Go", Done: false})

	for _, t := range tasks {
		printTask(t)
	}

	tasksByPriority := make(map[int]int)
	for _, t := range tasks {
		tasksByPriority[t.Priority]++
	}

	for priority, quantity := range tasksByPriority {
		fmt.Printf("Prioridade %d: %d tarefas\n", priority, quantity)
	}

	fmt.Println("Tarefas por prioridade:", tasksByPriority)

	counts := map[string]int{
		"pending": 2,
		"done": 1,
	}

	fmt.Println(counts["pending"])

	tasksSlice := []Task{}

	tasksSlice = append(tasksSlice, 
		Task{ID: 4, Title: "Estudar map em Go", Description: "Estudar como criar e usar map em Go", Done: false, Priority: 1},
		Task{ID: 5, Title: "Estudar map em Go5", Description: "Estudar como criar e usar map em Go", Done: true, Priority: 1},
	)
	println("Tarefas pendentes:")
	for _, t := range tasksSlice {
		if !t.Done {
			printTask(t)
		}
	}

	task, err = findTaskByID(tasksSlice, 6)
	if err != nil {
		fmt.Println("Erro:", err)
	} else {
		printTask(task)
	}

}	


type Task struct {
	ID	   int64
	Title  string
	Done   bool
	Priority int
	Description string
}

func taskLabel (title string, done bool) string {
	if done {
		return "[x] " + title
	}
	return "[ ] " + title
}

func divide (a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("não é possível dividir por zero")
	}
	return a / b, nil
}

func isHighPriority(priority int) bool {
	return priority > 1
}

func isValidTitle(title string) (bool, error) {
	if len(title) == 0 {
		return false, fmt.Errorf("o título não pode ser vazio")
	}
	return true, nil
}

func printTask(t Task) {
	fmt.Println("ID:", t.ID)
	fmt.Println("Título:", t.Title)
	fmt.Println("Concluída:", t.Done)
	fmt.Println("Prioridade:", t.Priority)
	fmt.Println("Descrição:", t.Description)
}

func (t *Task) Reopen()	{
	t.Done = false
}

func (t *Task) Complete() {
	t.Done = true
}

func findTaskByID(tasks []Task, id int64) (Task, error) {
	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, fmt.Errorf("tarefa com ID %d não encontrada", id)
}

 