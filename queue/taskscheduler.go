package queue

import "fmt"

type Task struct {
	id   int
	work func()
}

type TaskScheduler struct {
	tasks Queue[Task]
}

func (ts *TaskScheduler) AddTask(id int, work func()) {
	ts.tasks.Enqueue(Task{id: id, work: work})
}

func (ts *TaskScheduler) RunTasks() {
	for !ts.tasks.IsEmpty() {
		task, _ := ts.tasks.Dequeue()
		fmt.Printf("Running task %d\n", task.id)
		task.work()
	}
}

func TaskSchedulerDemo() {
	scheduler := &TaskScheduler{}
	scheduler.AddTask(1, func() { fmt.Println("Task 1 completed") })
	scheduler.AddTask(2, func() { fmt.Println("Task 2 completed") })
	scheduler.AddTask(3, func() { fmt.Println("Task 3 completed") })
	scheduler.RunTasks()
}
