package taskmanagementsystem

import (
	"fmt"
	"sync"
	"time"
)

// Task Struct
type Task struct {
	ID          string
	Title       string
	Description string
	DueDate     time.Time
	Priority    int
	Status      string
	AssignedTo  []string // List of User IDs
	Reminders   []time.Time
}

// User Struct
type User struct {
	ID    string
	Name  string
	Email string
}

// TaskManager Struct
type TaskManager struct {
	Tasks map[string]*Task
	Users map[string]*User
	Mutex sync.Mutex
}

// SearchTaskStrategy interface
type SearchTaskStrategy interface {
	Search(tasks map[string]*Task) []*Task
}

// SearchByPriority strategy
type SearchByPriority struct {
	Priority int
}

// SearchByDueDate strategy
type SearchByDueDate struct {
	DueDate time.Time
}

// SearchByAssignedUser strategy
type SearchByAssignedUser struct {
	UserID string
}

func (s *SearchByPriority) Search(tasks map[string]*Task) []*Task {
	var results []*Task
	for _, task := range tasks {
		if task.Priority == s.Priority {
			results = append(results, task)
		}
	}
	return results
}
func (s *SearchByDueDate) Search(tasks map[string]*Task) []*Task {
	var results []*Task
	for _, task := range tasks {
		if task.DueDate.Equal(s.DueDate) {
			results = append(results, task)
		}
	}
	return results
}
func (s *SearchByAssignedUser) Search(tasks map[string]*Task) []*Task {
	var results []*Task
	for _, task := range tasks {
		for _, assignedUser := range task.AssignedTo {
			if assignedUser == s.UserID {
				results = append(results, task)
				break
			}
		}
	}
	return results
}
func (tm *TaskManager) SearchTasks(strategy SearchTaskStrategy) []*Task {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	return strategy.Search(tm.Tasks)
}

// Function to generate a unique ID (placeholder function)
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// Create a new task
func (tm *TaskManager) CreateTask(title, description string, dueDate time.Time, priority int) *Task {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	id := generateID()
	task := &Task{
		ID:          id,
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		Priority:    priority,
		Status:      "pending",
	}
	tm.Tasks[id] = task
	return task
}

// Update an existing task
func (tm *TaskManager) UpdateTask(taskID, newTitle, newDescription string, newDueDate time.Time, newPriority int) bool {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	task, exists := tm.Tasks[taskID]
	if !exists {
		return false
	}

	task.Title = newTitle
	task.Description = newDescription
	task.DueDate = newDueDate
	task.Priority = newPriority
	return true
}

// Delete a task
func (tm *TaskManager) DeleteTask(taskID string) bool {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	if _, exists := tm.Tasks[taskID]; exists {
		delete(tm.Tasks, taskID)
		return true
	}
	return false
}

// Assign a task to a user
func (tm *TaskManager) AssignTask(taskID, userID string) bool {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	task, taskExists := tm.Tasks[taskID]
	user, userExists := tm.Users[userID]
	if !taskExists || !userExists {
		return false
	}

	task.AssignedTo = append(task.AssignedTo, user.ID)
	return true
}

// Set a reminder for a task
func (tm *TaskManager) SetReminder(taskID string, reminderTime time.Time) bool {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	task, exists := tm.Tasks[taskID]
	if !exists {
		return false
	}

	task.Reminders = append(task.Reminders, reminderTime)
	return true
}

// Mark a task as completed
func (tm *TaskManager) CompleteTask(taskID string) bool {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	task, exists := tm.Tasks[taskID]
	if !exists {
		return false
	}

	task.Status = "completed"
	return true
}

// Search tasks by priority now if we want to have more searching then we can have multiple functions or we can have a
// a function that takes the search value and param on which we want to search
// Better Option --> strategy pattern
func (tm *TaskManager) SearchTasksByPriority(priority int) []*Task {
	tm.Mutex.Lock()
	defer tm.Mutex.Unlock()

	var results []*Task
	for _, task := range tm.Tasks {
		if task.Priority == priority {
			results = append(results, task)
		}
	}
	return results
}

// Main function to test the Task Manager
func main() {
	// Initialize TaskManager
	taskManager := &TaskManager{
		Tasks: make(map[string]*Task),
		Users: make(map[string]*User),
	}

	// Add some users
	taskManager.Users["u1"] = &User{ID: "u1", Name: "Alice", Email: "alice@example.com"}
	taskManager.Users["u2"] = &User{ID: "u2", Name: "Bob", Email: "bob@example.com"}

	// Create a new task
	task1 := taskManager.CreateTask("Task 1", "Description for Task 1", time.Now().Add(48*time.Hour), 1)
	task2 := taskManager.CreateTask("Task 2", "Description for Task 2", time.Now().Add(24*time.Hour), 2)
	fmt.Printf("Created Task: %+v\n", task1)

	// Update the task
	taskManager.UpdateTask(task1.ID, "Updated Task 1", "Updated Description", time.Now().Add(72*time.Hour), 2)
	fmt.Printf("Updated Task: %+v\n", task1)

	// Assign the task to a user
	taskManager.AssignTask(task1.ID, "u1")
	taskManager.AssignTask(task2.ID, "u1")
	fmt.Printf("Assigned Task: %+v\n", task1)

	// Set a reminder for the task
	taskManager.SetReminder(task1.ID, time.Now().Add(24*time.Hour))
	fmt.Printf("Task with Reminder: %+v\n", task1)

	// Mark the task as completed
	taskManager.CompleteTask(task1.ID)
	fmt.Printf("Completed Task: %+v\n", task1)

	// Search by Priority
	strategyPriority := &SearchByPriority{Priority: 1}
	results := taskManager.SearchTasks(strategyPriority)
	fmt.Printf("Tasks with Priority 1: %+v\n", results)

	// Search by Due Date
	strategyDueDate := &SearchByDueDate{DueDate: time.Now().Add(24 * time.Hour)}
	results = taskManager.SearchTasks(strategyDueDate)
	fmt.Printf("Tasks due in 24 hours: %+v\n", results)

	// Search by Assigned User
	strategyAssignedUser := &SearchByAssignedUser{UserID: "u1"}
	results = taskManager.SearchTasks(strategyAssignedUser)
	fmt.Printf("Tasks assigned to User u1: %+v\n", results)

	// // Search tasks by priority
	// results := taskManager.SearchTasksByPriority(2)
	// fmt.Printf("Tasks with Priority 2: %+v\n", results)

	// Delete the task
	taskManager.DeleteTask(task1.ID)
	fmt.Printf("Deleted Task, Task Exists: %v\n", taskManager.Tasks[task1.ID])
}
