// Aapko ek weapon management system banana hai jisme aapko alag-alag type ke guns ka object create karna hai jaise AK47 aur Musket.
// Aapka goal hai ki aap factory pattern ka use karke objects create karein taaki naye gun types ko easily add kiya ja sake bina
// existing code ko change kiye.

package main

import "fmt"

// IGun interface banate hain jo saari gun classes ko implement karna padega
type IGun interface {
	setName(name string) // gun ka name set karega
	setPower(power int)  // gun ka power set karega
	getName() string     // gun ka name return karega
	getPower() int       // gun ka power return karega
}

// Gun struct banate hain jo IGun interface ko implement karta hai
type Gun struct {
	name  string // gun ka name
	power int    // gun ka power
}

// Methods ko define karte hain jo Gun struct ke attributes set aur get karenge
func (g *Gun) setName(name string) {
	g.name = name // gun ka name set karna
}

func (g *Gun) getName() string {
	return g.name // gun ka name return karna
}

func (g *Gun) setPower(power int) {
	g.power = power // gun ka power set karna
}

func (g *Gun) getPower() int {
	return g.power // gun ka power return karna
}

// Ak47 struct banate hain jo Gun ko embed karta hai (inheritance jaisa)
type Ak47 struct {
	Gun
}

// individual constructor functions
func newAk47() IGun {
	return &Ak47{
		Gun: Gun{
			name:  "AK47 gun",
			power: 4,
		},
	}
}

// Musket struct banate hain jo Gun ko embed karta hai
type musket struct {
	Gun
}

// individual constructor functions
func newMusket() IGun {
	return &musket{
		Gun: Gun{
			name:  "Musket gun",
			power: 1,
		},
	}
}

// Yeh hai asli Factory Method jo gun type ke basis pe object create karta hai
func getGun(gunType string) (IGun, error) {
	if gunType == "ak47" {
		return newAk47(), nil // "ak47" ke liye Ak47 ka object create karega
	}
	if gunType == "musket" {
		return newMusket(), nil // "musket" ke liye Musket ka object create karega
	}
	return nil, fmt.Errorf("Wrong gun type passed") // Agar invalid gunType ho to error return karega
}

func main() {
	// Factory pattern ka use karke guns create karte hain
	ak47, _ := getGun("ak47")
	musket, _ := getGun("musket")

	// Gun details print karne ke liye helper function ko call karte hain
	printDetails(ak47)
	printDetails(musket)
}

// printDetails function jo gun ka name aur power print karta hai
func printDetails(g IGun) {
	fmt.Printf("Gun: %s", g.getName())
	fmt.Println()
	fmt.Printf("Power: %d", g.getPower())
	fmt.Println()
}

// 1. Common Interface (IGun Interface)
// Code mein IGun ek interface banaya gaya hai jo har gun class ke liye common methods ko define karta hai. Har gun class (Ak47, musket) ko is interface ko implement karna padta hai, jo Factory Pattern ka pehla step hai.
// 2. Factory Method (getGun Function)
// getGun function ek Factory Method hai jo gun type ke basis pe appropriate object create karta hai. Yeh method gunType string ko input le kar, uske basis pe relevant gun ka object (Ak47 ya musket) return karta hai.
// Agar koi valid gunType nahi diya gaya hai, to yeh error return karega, jo ek acha error handling practice hai.
// 3. Product Construction Code Separation
// newAk47() aur newMusket() alag-alag constructor functions hain jo specific gun objects ko create karte hain. Yeh product creation code ko main logic se alag rakhte hain, jo code ko maintainable aur extensible banata hai.
// 4. Easily Extendable
// Agar aapko kal ko ek nayi gun type add karni ho, to aapko sirf ek naye struct, aur uske constructor function (jaise newSniper()) ko define karna padega. Phir getGun method mein ek naya condition add karna hoga.
// Existing code ko bilkul change karne ki zaroorat nahi hogi, bas naye gun type ke liye support add karna hoga.
// 5. Low Coupling
// Creator code (getGun function) aur specific product classes (Ak47, musket) ke beech tight coupling ko avoid kiya gaya hai. Factory Method alag-alag gun types ke creation ko handle karta hai, isse code modular aur loosely coupled ban jata hai.
// 6. Open/Closed Principle
// Yeh code Open/Closed Principle ko follow karta hai, jisme aapko naye gun types add karne ke liye existing code ko modify karne ki zaroorat nahi hoti, sirf extension ki zaroorat hoti hai.
// Summary:
// Yeh code poora Factory Pattern ka implementation hai, aur ismein sabhi key points ko achhe se implement kiya gaya hai. Agar aapko naye gun types add karne hote hain, to aap sirf nayi classes aur constructor functions bana ke is pattern ko extend kar sakte hain, bina purane code ko modify kiye.
