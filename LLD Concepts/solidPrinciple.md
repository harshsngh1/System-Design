# SOLID Princples
SOLID is an acronym that stands for five design principles of object-oriented programming (OOP) that ensure that the code is maintainable, flexible, and scalable. The SOLID principles are:
1.  **Single Responsibility Principle (SRP)**:
A class should have only one reason to change, meaning it should have only one responsibility. This responsibility should be cohesive and focused. If a class has multiple responsibilities, changing one part of the class may affect the other parts, leading to fragile and difficult-to-maintain code. The SRP encourages separating responsibilities into different classes, so changes in one responsibility don't impact others.  
A class or function should do only one thing. If it has more than one job, it should be split into separate classes or functions. This makes the code easier to manage and change.  

**Example:**  
Let's say you have a program that manages user information. Initially, you might have a single class that both saves user data and sends emails:
```
package main

import (
	"fmt"
	"os"
)

type User struct {
	Name  string
	Email string
}

func (u *User) Save() error {
	file, err := os.Create(u.Name + ".txt")
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(fmt.Sprintf("Name: %s\nEmail: %s", u.Name, u.Email))
	return err
}

func (u *User) SendWelcomeEmail() {
	fmt.Printf("Sending welcome email to %s at %s\n", u.Name, u.Email)
}
```
This class is doing two things: saving user data and sending emails. If you need to change the way emails are sent, you'll have to modify this class, even though the saving logic hasn't changed.  
**Refactored Example (Following SRP):**
```
package main

import (
	"fmt"
	"os"
)

type User struct {
	Name  string
	Email string
}

type UserRepository struct{}

func (repo *UserRepository) Save(user *User) error {
	file, err := os.Create(user.Name + ".txt")
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(fmt.Sprintf("Name: %s\nEmail: %s", user.Name, user.Email))
	return err
}

type UserNotifier struct{}

func (notifier *UserNotifier) SendWelcomeEmail(user *User) {
	fmt.Printf("Sending welcome email to %s at %s\n", user.Name, user.Email)
}
```
Now, the UserRepository handles saving, and UserNotifier handles sending emails. Each class has a single responsibility.  

2.  **Open/Closed Principle (OCP)**:
A class should be open for extension but closed for modification. This means that the behavior of a class can be extended without altering its existing code. Instead of modifying a class directly, you should extend its functionality by using techniques like inheritance, composition, or interfaces. This way, you preserve the stability of existing code (which might be tested and in production) while allowing new behaviors to be added in a controlled manner.  
Your code should be easy to extend with new features without needing to change existing code. This helps avoid breaking things that are already working.
**Example:**
Imagine you have a class that calculates discounts for products:
```
package main

import "fmt"

type Product struct {
	Price float64
}

func (p *Product) ApplyDiscount(discountType string) float64 {
	if discountType == "seasonal" {
		return p.Price * 0.9
	} else if discountType == "clearance" {
		return p.Price * 0.5
	}
	return p.Price
}

func main() {
	product := Product{Price: 100}
	fmt.Println("Final Price:", product.ApplyDiscount("seasonal"))
}
```
This class calculates the discount based on the type. If you want to add a new discount type, you’d have to modify the ApplyDiscount method, which could lead to errors.  
**Refactored Example (Following OCP):**
```
package main

import "fmt"

type Product struct {
	Price float64
}

type Discount interface {
	Apply(p *Product) float64
}

type SeasonalDiscount struct{}

func (s SeasonalDiscount) Apply(p *Product) float64 {
	return p.Price * 0.9
}

type ClearanceDiscount struct{}

func (c ClearanceDiscount) Apply(p *Product) float64 {
	return p.Price * 0.5
}

func main() {
	product := Product{Price: 100}

	seasonal := SeasonalDiscount{}
	fmt.Println("Seasonal Discount Price:", seasonal.Apply(&product))

	clearance := ClearanceDiscount{}
	fmt.Println("Clearance Discount Price:", clearance.Apply(&product))
}
```
Now, if you need to add a new discount type, you can create a new class that implements the Discount interface without modifying the existing code.  

3.  **Liskov Substitution Principle (LSP)**:
Subtypes should be substitutable for their base types. This means that objects of a derived class should be able to replace objects of the base class without affecting the correctness of the program. The derived class should meet the expectations of the base class, ensuring that it adheres to the behaviors defined by the base class. In other words, if you can substitute an instance of a subclass wherever the superclass is expected without causing errors or altering the correct behavior, then the Liskov Substitution Principle is satisfied.  
If you have a class that works, any subclass of that class should work as well. You should be able to replace the parent class with a child class without causing problems.  

**Example:**  
Let’s say you have a Bird class and a Penguin class that inherits from Bird:
```
package main

import "fmt"

type Bird struct{}

func (b Bird) Fly() {
	fmt.Println("Flying!")
}

type Penguin struct {
	Bird
}

func main() {
	bird := Bird{}
	bird.Fly()

	penguin := Penguin{}
	penguin.Fly() // This doesn’t make sense because penguins can’t fly
}
```
Here, Penguin inherits the Fly method from Bird, but penguins can't fly! This violates the Liskov Substitution Principle because you can’t replace Bird with Penguin without breaking the code.  
**Refactored Example (Following LSP):**  
```
package main

import "fmt"

type Bird interface {
	Move()
}

type Sparrow struct{}

func (s Sparrow) Move() {
	fmt.Println("Flying!")
}

type Penguin struct{}

func (p Penguin) Move() {
	fmt.Println("Swimming!")
}

func main() {
	var bird Bird

	bird = Sparrow{}
	bird.Move() // Outputs: Flying!

	bird = Penguin{}
	bird.Move() // Outputs: Swimming!
}
```
Now, each bird type does what it’s supposed to do. You can replace Sparrow with Penguin without breaking the code, which follows the Liskov Substitution Principle.  

4.  **Interface Segregation Principle (ISP)**:
- Clients should not be forced to depend on interfaces they do not use.
- Instead of having a large, fat interface, break it down into smaller, more focused interfaces.
- This principle is about the interfaces you create. It’s about making sure that each interface is focused on a specific task or a specific set of tasks. It’s about making sure that each interface is not too broad or too general. It’s about making sure that each interface is not a catch all for everything. It’s about making sure that each interface is focused on a specific task or a set of tasks. It’s about making sure that each interface is not too broad or too general.  
**Example:**
Imagine you have a Worker interface that requires implementing three methods: Work, Eat, and Sleep.
```
package main

import "fmt"

type Worker interface {
	Work()
	Eat()
	Sleep()
}

type HumanWorker struct{}

func (h HumanWorker) Work() {
	fmt.Println("Human working...")
}

func (h HumanWorker) Eat() {
	fmt.Println("Human eating...")
}

func (h HumanWorker) Sleep() {
	fmt.Println("Human sleeping...")
}

type RobotWorker struct{}

func (r RobotWorker) Work() {
	fmt.Println("Robot working...")
}

// RobotWorker must implement Eat and Sleep methods, even though it doesn’t need them.
func (r RobotWorker) Eat() {}
func (r RobotWorker) Sleep() {}

func main() {
	human := HumanWorker{}
	human.Work()
	human.Eat()
	human.Sleep()

	robot := RobotWorker{}
	robot.Work()
}
```
Here, the RobotWorker has to implement Eat and Sleep methods, even though it doesn’t need them. This violates the Interface Segregation Principle.  

**Refactored Example (Following ISP):**
```
package main

import "fmt"

type Worker interface {
	Work()
}

type Eater interface {
	Eat()
}

type Sleeper interface {
	Sleep()
}

type HumanWorker struct{}

func (h HumanWorker) Work() {
	fmt.Println("Human working...")
}

func (h HumanWorker) Eat() {
	fmt.Println("Human eating...")
}

func (h HumanWorker) Sleep() {
	fmt.Println("Human sleeping...")
}

type RobotWorker struct{}

func (r RobotWorker) Work() {
	fmt.Println("Robot working...")
}

func main() {
	human := HumanWorker{}
	human.Work()
	human.Eat()
	human.Sleep()

	robot := RobotWorker{}
	robot.Work()
}
```
Now, RobotWorker only implements the Work method, and HumanWorker implements all the methods it needs. This makes the code cleaner and more flexible.

5.  **Dependency Inversion Principle (DIP)**:
- High-level modules should not depend on low-level modules, but both should depend on abstractions.  
- High-level modules (the main parts of your application) should not depend on low-level modules (the details). Both should depend on abstractions (like interfaces). This means that instead of high-level classes depending directly on low-level classes, they should depend on interfaces or abstract classes. This makes the code more flexible and easier to maintain.  
**Example:**
Suppose you have a WindowsComputer that directly depends on a WiredKeyboard:
```
package main

import "fmt"

type WiredKeyboard struct{}

func (k WiredKeyboard) Type() {
	fmt.Println("Typing on a wired keyboard...")
}

type WindowsComputer struct {
	Keyboard WiredKeyboard
}

func (c WindowsComputer) Start() {
	c.Keyboard.Type()
	fmt.Println("Windows is starting up...")
}

func main() {
	keyboard := WiredKeyboard{}
	computer := WindowsComputer{Keyboard: keyboard}
	computer.Start()
}
```
Here, the WindowsComputer is tightly coupled to WiredKeyboard. If you want to switch to a WirelessKeyboard, you’d have to change the WindowsComputer class.  

**Refactored Example (Following DIP):**
```
package main

import "fmt"

// Abstraction (interface)
type Keyboard interface {
	Type()
}

type WiredKeyboard struct{}

func (k WiredKeyboard) Type() {
	fmt.Println("Typing on a wired keyboard...")
}

type WirelessKeyboard struct{}

func (k WirelessKeyboard) Type() {
	fmt.Println("Typing on a wireless keyboard...")
}

type Computer struct {
	Keyboard Keyboard
}

func (c Computer) Start() {
	c.Keyboard.Type()
	fmt.Println("Computer is starting up...")
}

func main() {
	wiredKeyboard := WiredKeyboard{}
	computer := Computer{Keyboard: wiredKeyboard}
	computer.Start()

	wirelessKeyboard := WirelessKeyboard{}
	computer.Keyboard = wirelessKeyboard
	computer.Start()
}
```
Now, the Computer depends on the Keyboard interface, not on a specific type of keyboard. You can easily switch between different keyboard types without changing the Computer class, following the Dependency Inversion Principle.


SOLID principles are essential for writing clean, maintainable, and scalable code. They help developers to create robust and flexible software systems that are easy to extend and modify.

