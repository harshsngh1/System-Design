# Designing a Task Management System

## Requirements

- The task management system should allow users to create, update, and delete tasks.
- Each task should have a title, description, due date, priority, and status (e.g., pending, in progress, completed).
- Users should be able to assign tasks to other users and set reminders for tasks.
- The system should support searching and filtering tasks based on various criteria (e.g., priority, due date, assigned user).
- Users should be able to mark tasks as completed and view their task history.
- The system should handle concurrent access to tasks and ensure data consistency.
- The system should be extensible to accommodate future enhancements and new features.

## Solutions and Approach

### TaskManager Struct ka Concept Kaise Aaya:
- Centralized Management: Jab tumhe multiple entities manage karni hoti hain, jaise tasks aur users, toh ek central entity ka hona zaroori hota hai jo in saari cheezon ka management kare. Isi liye TaskManager ko introduce kiya gaya.
- Data Management and Operations: TaskManager ka kaam hai data ko organize karna (e.g., tasks aur users ko store karna) aur operations (e.g., create, update, delete) ko handle karna. Ye ek centralized location provide karta hai jahan se tum saari tasks aur users pe operations perform kar sakte ho.  
- Jab tumhare paas multiple users aur tasks hoti hain, toh inka management karne ke liye tumhe in entities ko kisi centralized storage mein rakhna padta hai.
- TaskManager tumhare tasks aur users ko map ke through store karta hai jisse retrieval aur operations easy ho jate hain.
- Future mein agar tumhe new features add karne ho, jaise task history, notifications, etc., toh tum easily TaskManager mein usko extend kar sakte ho. 

> Note : Agar tum sorted order mein data chahte ho, toh tum additional data structures jese slice ya list ko use kar sakte ho, aur uske according sorting apply kar sakte ho.

My Wrong Approach
```
type Task struct {
	Id          int
	Title       string
	Description string
	DueDate     time.Time
	Priority    int
	Status      string
	Reminder    []time.Time
	CreatedBy   string
	AssignedTo  []User
}
Pros: Good Struct Design: Task struct ka design sahi hai, aur saari required fields tumne cover kar li hain. AssignedTo mein []User dena bhi valid approach hai, kyunki isse tum directly user data ko task ke saath associate kar sakte ho.

cons : 
- AssignedTo Complexity: Directly User struct ko Task ke andar use karna, multiple users ke case mein complexity badha sakta hai. Agar tum AssignedTo ko as []string (User IDs) rakhte, toh zyada scalable aur efficient hota.
- CreatedBy Field: Ye field User ke ID ko hold karegi, jo ki theek hai, but tum User struct ka direct reference na rakh ke ID rakhoge toh ye zyada modular aur efficient hoga.
```
> Strategy pattern use kara hai search ke liye kyuki hamare pass multiple searches hai