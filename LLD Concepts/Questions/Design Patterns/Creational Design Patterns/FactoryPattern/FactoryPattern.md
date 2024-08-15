# Factory Design Pattern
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
### Applicability (Kab Istemaal Karein)
- Jab Object Types pehle se nahi pata ho: Factory Method ka use tab karein jab aapko yeh pehle se nahi pata hota ki kis type ke objects aapko create karne hain.
- Code ko Extend karna ho: Agar aap apne product creation logic ko baaki code se alag rakhte hain, to aap easily naye products add kar sakte hain bina existing code ko modify kiye.
- Library ya Framework ko Extend Karna: Factory Method users ko framework ke internal components ko extend karne ka ek way provide karta hai. Aap apne subclass bana ke factory method ko override kar sakte hain aur nayi functionality add kar sakte hain.