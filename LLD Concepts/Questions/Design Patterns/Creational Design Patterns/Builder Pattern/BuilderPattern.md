# Builder Design Pattern

### Builder Pattern Ka Concept
- Agar tumhe ek complex object create karna hai, jisme multiple properties aur methods hain, toh uss object ko ek hi baar mein create karna mushkil ho sakta hai. Builder pattern allow karta hai ki tum ek object ko chhote-chhote steps mein build karo.
- Unlike other creational patterns, Builder doesn’t require products to have a common interface. That makes it possible to produce different products using the same construction process.
- Builder pattern is a creational design pattern that separates the construction of a complex object from its representation
- Builder pattern is useful when the object creation is a complex process and the same steps are repeated multiple times.  

Builder pattern samajhne ke liye hum ek real-world example use karte hain. Socho tumhe ek ghar banana hai. Ek normal ghar mein walls, roof, floor, windows, doors, etc. hoti hain. Lekin ab tum chahte ho ki ghar mein garage bhi ho aur ek swimming pool bhi ho. Ab tumne kisi builder ko contract diya ghar banane ka. Us builder ne alag-alag kaam ke liye alag-alag log assign kar diye, jaise ek banda garage banayega, doosra pool, aur teesra walls.  

Bilkul aise hi Builder pattern kaam karta hai. Is pattern mein object creation ka code uske class se alag kar diya jata hai aur alag objects, jo builders kehlaate hain, unmein shift kar diya jata hai.

### Builder Pattern Ko Implement Karne Ke Steps:
- **Builder Interface**: Builder interface define karein jo builder class ko implement karna h
- **Builder Class**: Builder class mein object creation ka code likhein
- **Director Class**: Director class mein builder interface ka object banayein aur use kare
- **Client Class**: Client class mein director class ka object banayein aur use kare

1. Define Common Construction Steps
Pehle aapko yeh ensure karna hai ki aap apne products ke liye common construction steps clearly define kar sakte ho. Agar aapke paas different products hain jinke banane ke steps almost same hain, toh Builder pattern use kar sakte hain.  
```
Example:
Agar aapko do types ke ghar banane hain, ek Normal House aur ek Igloo House, toh dono mein kuch common steps honge jaise ki Window Type, Door Type, aur Number of Floors.
```
2. Base Builder Interface
In common steps ko ek base interface mein declare kar do. Is interface mein woh steps declare honge jo har type ka house banate waqt follow kiye jaayenge.
```
Example:
Hum ek IBuilder interface banate hain jisme methods declare karte hain jaise setWindowType(), setDoorType(), aur setNumFloor().

type IBuilder interface {
    setWindowType()
    setDoorType()
    setNumFloor()
    getHouse() House
}
```
3. Concrete Builders
Ab har product ke representation ke liye ek concrete builder class banai jaayegi. Yeh classes IBuilder interface ko implement karengi aur apne specific product ke steps define karengi.
```
Hum do builders banate hain - NormalBuilder aur IglooBuilder. Dono apne respective ghar ke liye specific steps define karenge.

type NormalBuilder struct {
    windowType string
    doorType   string
    floor      int
}

func newNormalBuilder() *NormalBuilder {
    return &NormalBuilder{}
}

func (b *NormalBuilder) setWindowType() {
    b.windowType = "Wooden Window"
}

func (b *NormalBuilder) setDoorType() {
    b.doorType = "Wooden Door"
}

func (b *NormalBuilder) setNumFloor() {
    b.floor = 2
}

func (b *NormalBuilder) getHouse() House {
    return House{
        doorType:   b.doorType,
        windowType: b.windowType,
        floor:      b.floor,
    }
}
```
4. Fetching the Result
Har builder class mein ek method hona chahiye jo construction ke baad result (final product) return kare. Yeh method aapko interface mein declare karna zaroori nahi hai, kyunki har product ka return type alag ho sakta hai.
```
Example:
getHouse() method hum define karte hain jo House structure return karta hai.
```
5. Director Class
Director class ka kaam hota hai different products ko build karna using the same builder object. Yeh class construction process ko organize karne mein help karti hai.
```
Example:
Hum ek Director class banate hain jo ek builder object ko accept karta hai aur usko use karke House banata hai.

type Director struct {
    builder IBuilder
}

func newDirector(b IBuilder) *Director {
    return &Director{
        builder: b,
    }
}

func (d *Director) setBuilder(b IBuilder) {
    d.builder = b
}

func (d *Director) buildHouse() House {
    d.builder.setDoorType()
    d.builder.setWindowType()
    d.builder.setNumFloor()
    return d.builder.getHouse()
}
```
6. Client Code
Client code mein aap builder aur director objects banate ho. Client ko construction start karne se pehle builder object ko director ko pass karna padta hai. Phir director use builder se product banata hai.
```
func main() {
    normalBuilder := getBuilder("normal")
    iglooBuilder := getBuilder("igloo")

    director := newDirector(normalBuilder)
    normalHouse := director.buildHouse()

    fmt.Printf("Normal House Door Type: %s\n", normalHouse.doorType)
    fmt.Printf("Normal House Window Type: %s\n", normalHouse.windowType)
    fmt.Printf("Normal House Num Floor: %d\n", normalHouse.floor)

    director.setBuilder(iglooBuilder)
    iglooHouse := director.buildHouse()

    fmt.Printf("\nIgloo House Door Type: %s\n", iglooHouse.doorType)
    fmt.Printf("Igloo House Window Type: %s\n", iglooHouse.windowType)
    fmt.Printf("Igloo House Num Floor: %d\n", iglooHouse.floor)
}
```

### Pros:
- Complex Objects Ka Simplified Creation: Aap complex objects ko easily create kar sakte ho bina code ko mess kare.
- Code Reusability: Same builder object ko reuse kar sakte ho different products banane ke liye.
- Better Readability: Code ka structure clear hota hai aur samajhna asaan hota hai.

### Cons:
- Overhead: Agar aapko simple objects create karne hain toh Builder pattern unnecessary lag sakta hai.
- Maintenance: Complex products ke liye multiple builders manage karna mushkil ho sakta hai.