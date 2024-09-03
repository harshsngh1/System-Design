package hotelmanagement

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type RoomType int

const (
	Single RoomType = iota
	Double
	Deluxe
	Suite
)

type RoomStatus int

const (
	Available RoomStatus = iota
	Booked
	Occupied
)

type ReservationStatus int

const (
	Confirmed ReservationStatus = iota
	Cancelled
)

type PaymentMethod int

const (
	Cash PaymentMethod = iota
	CreditCard
	OnlinePayment
)

type Room struct {
	ID     string
	Type   RoomType
	Price  float64
	Status RoomStatus
	mu     sync.Mutex
}

func NewRoom(id string, roomType RoomType, price float64) *Room {
	return &Room{
		ID:     id,
		Type:   roomType,
		Price:  price,
		Status: Available,
	}
}

func (r *Room) Book() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == Available {
		r.Status = Booked
		return nil
	}
	return errors.New("room is not available for booking")
}

func (r *Room) CheckIn() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == Booked {
		r.Status = Occupied
		return nil
	}
	return errors.New("room is not booked")
}

func (r *Room) CheckOut() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == Occupied {
		r.Status = Available
		return nil
	}
	return errors.New("room is not occupied")
}

type Guest struct {
	ID          string
	Name        string
	Email       string
	PhoneNumber string
}

func NewGuest(id, name, email, phoneNumber string) *Guest {
	return &Guest{
		ID:          id,
		Name:        name,
		Email:       email,
		PhoneNumber: phoneNumber,
	}
}

type Reservation struct {
	ID           string
	Guest        *Guest
	Room         *Room
	CheckInDate  time.Time
	CheckOutDate time.Time
	Status       ReservationStatus
	mu           sync.Mutex
}

func NewReservation(guest *Guest, room *Room, checkInDate, checkOutDate time.Time) *Reservation {
	return &Reservation{
		ID:           generateReservationID(),
		Guest:        guest,
		Room:         room,
		CheckInDate:  checkInDate,
		CheckOutDate: checkOutDate,
		Status:       Confirmed,
	}
}

func (r *Reservation) Cancel() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == Confirmed {
		r.Status = Cancelled
		return r.Room.CheckOut()
	}
	return errors.New("reservation is not confirmed")
}

type Payment interface {
	ProcessPayment(amount float64) bool
}

type CreditCardPayment struct{}

func (p *CreditCardPayment) ProcessPayment(amount float64) bool {
	// Simulate payment processing
	return true
}

type CashPayment struct{}

func (p *CashPayment) ProcessPayment(amount float64) bool {
	// Simulate payment processing
	return true
}

type HotelManagementSystem struct {
	Guests       map[string]*Guest
	Rooms        map[string]*Room
	Reservations map[string]*Reservation
	mu           sync.Mutex
}

func NewHotelManagementSystem() *HotelManagementSystem {
	return &HotelManagementSystem{
		Guests:       make(map[string]*Guest),
		Rooms:        make(map[string]*Room),
		Reservations: make(map[string]*Reservation),
	}
}

func (hms *HotelManagementSystem) AddGuest(guest *Guest) {
	hms.mu.Lock()
	defer hms.mu.Unlock()
	hms.Guests[guest.ID] = guest
}

func (hms *HotelManagementSystem) AddRoom(room *Room) {
	hms.mu.Lock()
	defer hms.mu.Unlock()
	hms.Rooms[room.ID] = room
}

func (hms *HotelManagementSystem) BookRoom(guestID, roomID string, checkInDate, checkOutDate time.Time) (*Reservation, error) {
	hms.mu.Lock()
	defer hms.mu.Unlock()

	guest, exists := hms.Guests[guestID]
	if !exists {
		return nil, errors.New("guest not found")
	}

	room, exists := hms.Rooms[roomID]
	if !exists {
		return nil, errors.New("room not found")
	}

	if room.Status != Available {
		return nil, errors.New("room is not available")
	}

	if err := room.Book(); err != nil {
		return nil, err
	}

	reservation := NewReservation(guest, room, checkInDate, checkOutDate)
	hms.Reservations[reservation.ID] = reservation
	return reservation, nil
}

func (hms *HotelManagementSystem) CheckIn(reservationID string) error {
	hms.mu.Lock()
	defer hms.mu.Unlock()

	reservation, exists := hms.Reservations[reservationID]
	if !exists {
		return errors.New("reservation not found")
	}

	return reservation.Room.CheckIn()
}

func (hms *HotelManagementSystem) CheckOut(reservationID string, payment Payment) error {
	hms.mu.Lock()
	defer hms.mu.Unlock()

	reservation, exists := hms.Reservations[reservationID]
	if !exists {
		return errors.New("reservation not found")
	}

	room := reservation.Room
	amount := room.Price * float64(reservation.CheckOutDate.Sub(reservation.CheckInDate).Hours()/24)

	if !payment.ProcessPayment(amount) {
		return errors.New("payment failed")
	}

	if err := room.CheckOut(); err != nil {
		return err
	}

	delete(hms.Reservations, reservationID)
	return nil
}

func generateReservationID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func main() {
	hms := NewHotelManagementSystem()

	// Add guests
	hms.AddGuest(NewGuest("G001", "John Doe", "john@example.com", "1234567890"))
	hms.AddGuest(NewGuest("G002", "Jane Smith", "jane@example.com", "9876543210"))

	// Add rooms
	hms.AddRoom(NewRoom("R001", Single, 100.0))
	hms.AddRoom(NewRoom("R002", Double, 200.0))

	// Book room
	checkInDate := time.Now()
	checkOutDate := checkInDate.Add(3 * 24 * time.Hour)
	reservation, err := hms.BookRoom("G001", "R001", checkInDate, checkOutDate)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Booking successful:", reservation.ID)
	}

	// Check-in
	if err := hms.CheckIn(reservation.ID); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Checked in successfully:", reservation.ID)
	}

	// Check-out
	payment := &CreditCardPayment{}
	if err := hms.CheckOut(reservation.ID, payment); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Checked out successfully:", reservation.ID)
	}
}
