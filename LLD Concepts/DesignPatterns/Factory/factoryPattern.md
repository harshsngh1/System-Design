# Factory Design Pattern
- Factory Pattern basically ek design pattern hai jo object creation ko ek specific method ya class ke through handle karta hai. Iska matlab hai ki agar hume ek naye transportation method (jaise ki Airplane) ka object banana hai, toh hume apne application ke baaki code mein changes nahi karne padenge.  
- Instead, hume sirf Factory class/method mein thoda sa code add karna hoga. Is tarah se, object creation ek centralized place pe ho jata hai aur code maintain karna easy ho jata hai.  

**Example** :  
Maan lijiye hume ek logistics management system banana hai, jisme Truck aur Ship ka use hota hai. Baad mein hume Airplane add karna ho, toh Factory Pattern se yeh bahut aasaan ho jata hai.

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
### Factory Pattern Ka Fayda:
- Ab agar hume ek naye transportation method, jaise ki Airplane, add karna hai, toh sirf TransportFactory function mein change karna hoga. Baaki code automatically Airplane ko handle kar lega.
- Yeh approach se code modular, maintainable, aur extendable ban jata hai.

# Abstract Factory Pattern
Ye factory of factory pattern bol sakte hai jaha pe hum groupting karte hai products ko factory mein and then un factories ke upar ek aur fatory banate hai.  
Abstract Factory Pattern ka concept Factory Pattern se thoda advanced hai. Jahan Factory Pattern ek specific type ka object create karne mein help karta hai, wahin Abstract Factory Pattern multiple related objects ya families of objects ko create karne mein help karta hai, bina yeh specify kiye ki kaunsi exact concrete class use ki ja rahi hai.  

**Example :**
Maan lijiye ki ab humare logistics management system mein hume different vehicle types ke saath different modes ka bhi dhyan rakhna hai, jaise ki LandTransport aur SeaTransport.  
LandTransport ke liye Truck aur Train ho sakte hain, aur SeaTransport ke liye Ship aur Submarine.  
Yahan hum Abstract Factory use karenge jo LandTransportFactory aur SeaTransportFactory ke through related objects create karega.
```
package main

import "fmt"

// Transport interface
type Transport interface {
	Deliver()
}

// Concrete types for Land Transport
type Truck struct{}

func (t Truck) Deliver() {
	fmt.Println("Delivering by Truck on land")
}

type Train struct{}

func (t Train) Deliver() {
	fmt.Println("Delivering by Train on land")
}

// Concrete types for Sea Transport
type Ship struct{}

func (s Ship) Deliver() {
	fmt.Println("Delivering by Ship on sea")
}

type Submarine struct{}

func (s Submarine) Deliver() {
	fmt.Println("Delivering by Submarine on sea")
}

// Abstract Factory interface
type TransportFactory interface {
	CreateLandTransport() Transport
	CreateSeaTransport() Transport
}

// Concrete Factory for Land Transport
type LandTransportFactory struct{}

func (l LandTransportFactory) CreateLandTransport() Transport {
	return Truck{}
}

func (l LandTransportFactory) CreateSeaTransport() Transport {
	return Train{}
}

// Concrete Factory for Sea Transport
type SeaTransportFactory struct{}

func (s SeaTransportFactory) CreateLandTransport() Transport {
	return Ship{}
}

func (s SeaTransportFactory) CreateSeaTransport() Transport {
	return Submarine{}
}

func main() {
	// Using Land Transport Factory
	var factory TransportFactory
	factory = LandTransportFactory{}

	landTransport := factory.CreateLandTransport()
	landTransport.Deliver() // Output: Delivering by Truck on land

	seaTransport := factory.CreateSeaTransport()
	seaTransport.Deliver() // Output: Delivering by Train on land

	// Using Sea Transport Factory
	factory = SeaTransportFactory{}

	landTransport = factory.CreateLandTransport()
	landTransport.Deliver() // Output: Delivering by Ship on sea

	seaTransport = factory.CreateSeaTransport()
	seaTransport.Deliver() // Output: Delivering by Submarine on sea
}
```
### How it Works:
- Transport Interface: Yeh common interface hai jo Deliver method ko define karta hai, jise saare transportation methods implement karte hain.
- Land Transport Types (Truck, Train): Yeh Transport interface ko implement karte hain aur apne specific delivery methods define karte hain.
- Sea Transport Types (Ship, Submarine): Yeh bhi Transport interface ko implement karte hain aur sea-based delivery methods ko define karte hain.
- Abstract Factory Interface (TransportFactory): Yeh interface define karta hai ki CreateLandTransport aur CreateSeaTransport methods hone chahiye. Yeh methods related objects banate hain.
- Concrete Factories (LandTransportFactory, SeaTransportFactory): Yeh classes specific implementations deti hain. LandTransportFactory land-based transports create karta hai, aur SeaTransportFactory sea-based transports create karta hai.

### Abstract Factory Pattern Ka Fayda:
- Families of Objects: Agar aapko related objects create karne hain jo ek saath use hote hain (jaise Truck aur Train land ke liye, aur Ship aur Submarine sea ke liye), toh Abstract Factory Pattern perfect hai.
- Loose Coupling: Yeh pattern aapke code ko loosely coupled banata hai kyunki concrete classes ka knowledge sirf factory classes mein hota hai, baaki code ko sirf interface ke through interact karna hota hai.
- Scalability: Aap easily naye transportation methods ya factories add kar sakte hain bina purane code ko modify kiye.