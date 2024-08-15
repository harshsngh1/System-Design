# Broad Problem statement: Design a personalised homefeed for an e-commerce platform.

This ecommerce platform has an endless homefeed consisting of cards. Each card contains a brand, category or collection. 
All brands, categories and collections are connected to each other in the form of a graph. 

Each product is tagged to certain categories, brands and collections.
Each click and impression on a product is reported for each customer (identified by guest id and session id). Using these events, we calculate affinity (likes and dislikes) for each customer for brands, collections and categories. 

To generate cards, we try to show the brands, categories and collections with highest ratio of click to impression. We also try to avoid repeating the same brand/collection/category till each one of them has been seen. 

Design an API to get these cards.

Payload : 
{"guestId":"rOCBsefaRHG8VFdjoiebZ5YLaLLlmFo","sessionId":"17138604251467575"}
```
Expected response : 
{
    "Cards": [
        {
            "cardType": "brand/collection/category",
            "Id": "id"
        },
        ...
    ]
}
```

# Solution

## Step-by-Step Solution
### Requirements Analysis
Sabse pehle, requirements ko clearly samajhna zaroori hai. Problem ko parts mein todte hain:
- User ke liye personalized homefeed create karna hai.
- Homefeed cards brand, category, aur collection type ke hone chahiye.
- Brands, categories aur collections graph structure mein connected hain.
- User events (clicks aur impressions) ko track karna hai aur unke basis par affinity calculate karna hai.
- Click-to-impression ratio ke basis par cards select karna hai.
- Repetition avoid karni hai jab tak sab dikh nahi jaate.

### Data Modeling
Ab humein data structures design karne hain jo in sab cheezon ko represent karenge.
- User: guestId, sessionId
- Card: type (brand/category/collection), id
- Event: guestId, sessionId, productId, eventType (click/impression)
- Product: productId, brandId, categoryId, collectionId
- Affinity: guestId, brandId/categoryId/collectionId, clickCount, impressionCount

### System Components
Kuch major components design karne padenge:
- Event Tracker: Clicks aur impressions ko track karega.
- Affinity Calculator: User ke affinity ko calculate karega (click-to-impression ratio).
- Feed Generator: Highest affinity ke basis par cards generate karega aur repetition avoid karega.
- API Handler: Payload ko accept karega aur response generate karega.

### Class and Interfaces
Ab humein classes aur interfaces define karni hain jo in components ko represent karenge
```
// Structs for Data Models
type User struct {
    GuestID   string
    SessionID string
}

type Card struct {
    CardType string
    ID       string
}

type Event struct {
    GuestID     string
    SessionID   string
    ProductID   string
    EventType   string
}

type Product struct {
    ProductID    string
    BrandID      string
    CategoryID   string
    CollectionID string
}

type Affinity struct {
    GuestID     string
    EntityID    string // could be brandId, categoryId, collectionId
    ClickCount  int
    ImpressionCount int
}

// Interface for event tracking
type EventTracker interface {
    TrackEvent(event Event)
}

// Interface for calculating affinity
type AffinityCalculator interface {
    CalculateAffinity(user User) []Affinity
}

// Interface for generating feed
type FeedGenerator interface {
    GenerateFeed(user User, affinities []Affinity) []Card
}
```
### Implementation Details
Ab implementation ki details par focus karte hain:
- Event Tracker : Event ko store aur track karne ke liye.
```
type InMemoryEventTracker struct {
    events []Event
}

func (et *InMemoryEventTracker) TrackEvent(event Event) {
    et.events = append(et.events, event)
}

```
- Affinity Calculator
Clicks aur impressions ke basis par affinity calculate karne ke liye.
```
type SimpleAffinityCalculator struct {
    events []Event
}

func (ac *SimpleAffinityCalculator) CalculateAffinity(user User) []Affinity {
    affinityMap := make(map[string]*Affinity)

    for _, event := range ac.events {
        if event.GuestID == user.GuestID {
            if _, exists := affinityMap[event.ProductID]; !exists {
                affinityMap[event.ProductID] = &Affinity{
                    GuestID: user.GuestID,
                    EntityID: event.ProductID,
                }
            }
            if event.EventType == "click" {
                affinityMap[event.ProductID].ClickCount++
            } else if event.EventType == "impression" {
                affinityMap[event.ProductID].ImpressionCount++
            }
        }
    }

    affinities := []Affinity{}
    for _, aff := range affinityMap {
        affinities = append(affinities, *aff)
    }

    return affinities
}

```
- Feed Generator
Highest affinity waale cards generate karne ke liye aur repetition avoid karne ke liye.
```
type SimpleFeedGenerator struct {
    seenCards map[string]bool
}

func (fg *SimpleFeedGenerator) GenerateFeed(user User, affinities []Affinity) []Card {
    cards := []Card{}
    for _, affinity := range affinities {
        if !fg.seenCards[affinity.EntityID] {
            cardType := "brand" // Or category/collection based on your logic
            card := Card{
                CardType: cardType,
                ID: affinity.EntityID,
            }
            cards = append(cards, card)
            fg.seenCards[affinity.EntityID] = true
        }
    }
    return cards
}
```
- API Handler
Payload ko accept karne aur response return karne ke liye.
```
type APIHandler struct {
    eventTracker     EventTracker
    affinityCalculator AffinityCalculator
    feedGenerator    FeedGenerator
}

func (api *APIHandler) GetHomeFeed(payload map[string]string) map[string][]Card {
    user := User{
        GuestID: payload["guestId"],
        SessionID: payload["sessionId"],
    }
    affinities := api.affinityCalculator.CalculateAffinity(user)
    cards := api.feedGenerator.GenerateFeed(user, affinities)
    return map[string][]Card{"Cards": cards}
}
```
- Main Function
Ab sab components ko ek saath combine karte hain aur main function mein call karte hain.
```
func main() {
    eventTracker := &InMemoryEventTracker{}
    affinityCalculator := &SimpleAffinityCalculator{events: eventTracker.events}
    feedGenerator := &SimpleFeedGenerator{seenCards: make(map[string]bool)}
    apiHandler := &APIHandler{
        eventTracker: eventTracker,
        affinityCalculator: affinityCalculator,
        feedGenerator: feedGenerator,
    }

    payload := map[string]string{
        "guestId": "rOCBsefaRHG8VFdjoiebZ5YLaLLlmFo",
        "sessionId": "17138604251467575",
    }

    response := apiHandler.GetHomeFeed(payload)
    fmt.Printf("%+v\n", response)
}
```