package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Status of seats and bookings
const (
	Available = "Available"
	Held      = "Held"
	Booked    = "Booked"

	Pending   = "Pending"
	Completed = "Completed"
)

// User represents a user in the system
type User struct {
	ID             string
	Name           string
	PaymentDetails PaymentDetails
}

// Concert represents a concert event
type Concert struct {
	ID             string
	Artist         string
	Venue          string
	Date           time.Time
	AvailableSeats []*Seat
}

// Seat represents a seat in the concert venue
type Seat struct {
	ID     string
	Row    int
	Number int
	Price  float64
	Status string
}

// Booking represents a booking made by a user
type Booking struct {
	ID            string
	User          *User
	Concert       *Concert
	Seats         []*Seat
	PaymentStatus string
}

// PaymentDetails represents payment information
type PaymentDetails struct {
	CardNumber string
	ExpiryDate string
	CVV        string
}

// WaitingList represents a waiting list entry
type WaitingList struct {
	ID          string
	Concert     *Concert
	User        *User
	RequestTime time.Time
}

// BookingManager manages concert bookings
type BookingManager struct {
	Concerts     map[string]*Concert
	Bookings     map[string]*Booking
	WaitingLists map[string][]*WaitingList
	Mutex        sync.Mutex
}

// NewBookingManager creates a new BookingManager
func NewBookingManager() *BookingManager {
	return &BookingManager{
		Concerts:     make(map[string]*Concert),
		Bookings:     make(map[string]*Booking),
		WaitingLists: make(map[string][]*WaitingList),
	}
}

// BookSeats allows a user to book seats for a specific concert
func (bm *BookingManager) BookSeats(user *User, concertID string, seatIDs []string) (*Booking, error) {
	bm.Mutex.Lock()
	defer bm.Mutex.Unlock()

	concert, exists := bm.Concerts[concertID]
	if !exists {
		return nil, errors.New("concert not found")
	}

	var seats []*Seat
	for _, seatID := range seatIDs {
		seat, err := bm.holdSeat(concert, seatID)
		if err != nil {
			return nil, err
		}
		seats = append(seats, seat)
	}

	booking := &Booking{
		ID:            generateID(),
		User:          user,
		Concert:       concert,
		Seats:         seats,
		PaymentStatus: Pending,
	}

	bm.Bookings[booking.ID] = booking
	return booking, nil
}

// holdSeat checks if a seat is available and marks it as Held
func (bm *BookingManager) holdSeat(concert *Concert, seatID string) (*Seat, error) {
	for _, seat := range concert.AvailableSeats {
		if seat.ID == seatID {
			if seat.Status == Available {
				seat.Status = Held
				return seat, nil
			} else {
				return nil, errors.New("seat already booked or held")
			}
		}
	}
	return nil, errors.New("seat not found")
}

// ProcessPayment processes payment for a booking
func (bm *BookingManager) ProcessPayment(bookingID string, paymentDetails PaymentDetails) error {
	bm.Mutex.Lock()
	defer bm.Mutex.Unlock()

	booking, exists := bm.Bookings[bookingID]
	if !exists {
		return errors.New("booking not found")
	}

	booking.PaymentStatus = Completed

	for _, seat := range booking.Seats {
		seat.Status = Booked
	}

	bm.Bookings[bookingID] = booking
	return nil
}

// AddToWaitingList adds a user to the waiting list for a sold-out concert
func (bm *BookingManager) AddToWaitingList(user *User, concertID string) error {
	bm.Mutex.Lock()
	defer bm.Mutex.Unlock()

	concert, exists := bm.Concerts[concertID]
	if !exists {
		return errors.New("concert not found")
	}

	if !bm.isConcertSoldOut(concert) {
		return errors.New("concert is not sold out, booking is still available")
	}

	waitingList := &WaitingList{
		ID:          generateID(),
		Concert:     concert,
		User:        user,
		RequestTime: time.Now(),
	}

	bm.WaitingLists[concertID] = append(bm.WaitingLists[concertID], waitingList)
	return nil
}

// isConcertSoldOut checks if a concert is sold out
func (bm *BookingManager) isConcertSoldOut(concert *Concert) bool {
	for _, seat := range concert.AvailableSeats {
		if seat.Status == Available {
			return false
		}
	}
	return true
}

// ViewConcerts allows users to view all available concerts
func (bm *BookingManager) ViewConcerts() []*Concert {
	bm.Mutex.Lock()
	defer bm.Mutex.Unlock()

	var concerts []*Concert
	for _, concert := range bm.Concerts {
		concerts = append(concerts, concert)
	}
	return concerts
}

// SearchConcerts allows users to search concerts by artist, venue, date, and time
func (bm *BookingManager) SearchConcerts(criteria map[string]interface{}) []*Concert {
	bm.Mutex.Lock()
	defer bm.Mutex.Unlock()

	var results []*Concert
	for _, concert := range bm.Concerts {
		match := true
		if artist, ok := criteria["artist"]; ok && concert.Artist != artist {
			match = false
		}
		if venue, ok := criteria["venue"]; ok && concert.Venue != venue {
			match = false
		}
		if date, ok := criteria["date"]; ok && concert.Date != date {
			match = false
		}
		if match {
			results = append(results, concert)
		}
	}
	return results
}

// generateID generates a simple unique ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func main() {
	// Create a new booking manager
	bookingManager := NewBookingManager()

	// Create a concert and add it to the booking manager
	concert := &Concert{
		ID:     "concert-1",
		Artist: "The Rolling Stones",
		Venue:  "Madison Square Garden",
		Date:   time.Now().AddDate(0, 1, 0),
		AvailableSeats: []*Seat{
			{ID: "seat-1", Row: 1, Number: 1, Price: 100, Status: Available},
			{ID: "seat-2", Row: 1, Number: 2, Price: 100, Status: Available},
		},
	}
	bookingManager.Concerts[concert.ID] = concert

	// User tries to book a seat
	user := &User{ID: "user-1", Name: "John Doe"}
	booking, err := bookingManager.BookSeats(user, concert.ID, []string{"seat-1"})
	if err != nil {
		fmt.Println("Error booking seats:", err)
		return
	}

	// Process payment for the booking
	err = bookingManager.ProcessPayment(booking.ID, user.PaymentDetails)
	if err != nil {
		fmt.Println("Error processing payment:", err)
		return
	}

	// View available concerts
	concerts := bookingManager.ViewConcerts()
	fmt.Println("Available concerts:", concerts)

	// Search for concerts by artist
	searchCriteria := map[string]interface{}{"artist": "The Rolling Stones"}
	searchedConcerts := bookingManager.SearchConcerts(searchCriteria)
	fmt.Println("Searched concerts:", searchedConcerts)

	// User tries to join waiting list for a sold-out concert
	err = bookingManager.AddToWaitingList(user, concert.ID)
	if err != nil {
		fmt.Println("Error adding to waiting list:", err)
	}
}
