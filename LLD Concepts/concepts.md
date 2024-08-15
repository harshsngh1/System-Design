# LLD Concepts

## Design Patterns in Golang

Design patterns are reusable solutions to common problems that arise during software design. They provide a proven development paradigm that can be applied to a wide range of situations.
- `Creational patterns` provide object creation mechanisms that increase flexibility and reuse of existing code.
- `Structural patterns` explain how to assemble objects and classes into larger structures, while keeping these structures flexible and efficient.
- `Behavioral patterns` take care of effective communication and the assignment of responsibilities between objects.

### Creational Design Patterns

Creational design patterns provide various object creation mechanisms, which increase flexibility and reuse of existing code.
- `Factory Method` : Factory Method is a creational design pattern that provides an interface for creating objects in a superclass, but allows subclasses to alter the type of objects that will be created.
- `Abstract Factory` : Abstract Factory is a creational design pattern that lets you produce families of related objects without specifying their concrete classes.
- `Builder` : Builder is a creational design pattern that lets you construct complex objects step by step. The pattern allows you to produce different types and representations of an object using the same construction code.
- `Prototype` : Prototype is a creational design pattern that lets you copy existing objects without making your code dependent on their classes.
- `Singleton` : Singleton is a creational design pattern that lets you ensure that a class has only one instance, while providing a global access point to this instance.

### Factory Design Pattern
Factory Pattern ka use karke hum object creation ko encapsulate kar sakte hain, jisse hume sirf ek hi jagah pe changes karne padenge jab hum naye transportation methods add karenge.
> Factory Pattern kaise kaam karega?
1. `Interface Banayein`: Pehle ek common interface ya abstract class banayein jo saare transportation types ke liye common hoga. Is example mein, hum Transport naam ka interface banate hain.
```
type Transport interface {
	Deliver()
}
```
2. `Concrete Classes Banayein`: Phir aap Truck aur Ship jaisi classes ko banate hain jo Transport interface ko implement karengi.
```
type Truck struct{}

func (t Truck) Deliver() {
	fmt.Println("Delivering by land in a truck.")
}

type Ship struct{}

func (s Ship) Deliver() {
	fmt.Println("Delivering by sea in a ship.")
}
```
3. `Factory Class Banayein`: Ek factory class banate hain jo transport objects create karne ki responsibility leti hai. Is class ke through aap specific transport ka object create kar sakte hain, bina code ko repeat kiye.
```
package main

import "fmt"

// Step 1: Transport interface define karte hain
type Transport interface {
	Deliver()
}

// Step 2: Truck class banate hain jo Transport interface ko implement karti hai
type Truck struct{}

func (t Truck) Deliver() {
	fmt.Println("Delivering by land in a truck.")
}

// Step 2: Ship class banate hain jo Transport interface ko implement karti hai
type Ship struct{}

func (s Ship) Deliver() {
	fmt.Println("Delivering by sea in a ship.")
}

// Step 3: TransportFactory class banate hain jo Transport object create karti hai
type TransportFactory struct{}

func (f TransportFactory) GetTransport(transportType string) Transport {
	if transportType == "truck" {
		return Truck{}
	} else if transportType == "ship" {
		return Ship{}
	}
	return nil
}

func main() {
	// Factory ka object banate hain
	factory := TransportFactory{}

	// Truck object create karte hain
	truck := factory.GetTransport("truck")
	truck.Deliver()

	// Ship object create karte hain
	ship := factory.GetTransport("ship")
	ship.Deliver()
}
```