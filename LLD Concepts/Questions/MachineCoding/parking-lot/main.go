package parking_lot

import (
	"fmt"
	"time"
)

const (
	car   = "car"
	Bike  = "Bike"
	Truck = "Truck"
)

type Vehicle struct {
	LicensePlate string
	VehicleType  string
}

type ParkingSpot struct {
	SpotId     int
	Isoccupied bool
	Vehicle    *Vehicle
}

type Floor struct {
	FloorId      int
	Spots        []*ParkingSpot
	DisplayBoard *DisplayBoard
}

type DisplayBoard struct {
	VacantSpots int
}

type Gate struct {
	GateId    int
	Attendent *ParkingAttendent
	Entry     bool
}

type ParkingAttendent struct {
	Name string
}

type ParkingTicket struct {
	TicketId  int
	Vehicle   *Vehicle
	FloorId   int
	SpotId    int
	EntryTime time.Time
	ExitTime  *time.Time // as this will be used/updated so we are making it as pointer
	Amount    float64
}

type ParkingLot struct {
	Floor   []Floor
	Gate    []Gate
	Tickets []*ParkingTicket //changes will be made in Parking ticket and values will be added so it is pointer
	// Tickets map[int]*ParkingTicket improvement for using hashmap to improve deletion
	TicketCounter int
	// Mutex         sync.Mutex implementing concurrancy
}

func NewParkingLot(numFloor, parkingSpots, numGates int) *ParkingLot {
	floors := make([]Floor, numFloor)
	for i := 0; i < numFloor; i++ {
		spots := make([]*ParkingSpot, parkingSpots) // as it is used and frequent changes are made in parking spot
		for j := 0; j < parkingSpots; j++ {
			spots[j] = &ParkingSpot{SpotId: j + 1, Isoccupied: false, Vehicle: nil}
		}
		floors[i] = Floor{FloorId: i + 1, Spots: spots, DisplayBoard: &DisplayBoard{VacantSpots: parkingSpots}}
	}

	gates := make([]Gate, numGates)
	for i := 0; i < numGates; i++ {
		gates[i] = Gate{GateId: i + 1, Attendent: &ParkingAttendent{Name: fmt.Sprintf("Attendant  %d", i+1)}, Entry: (i%2 == 0)}
	}

	return &ParkingLot{Floor: floors, Gate: gates, Tickets: []*ParkingTicket{}, TicketCounter: 0} //same as above
	// return &ParkingLot{Floor: floors, Gate: gates, Tickets: make(map[int]*ParkingTicket), TicketCounter: 0} ->enhancement
}

func (p *ParkingLot) ParkVehicle(floorId, spotId int, vehicle *Vehicle) (*ParkingTicket, error) {
	//p.Mutex.Lock()
	// defer p.Mutex.Unlock()  -> concurrancy
	if floorId <= 0 || floorId > len(p.Floor) {
		return nil, fmt.Errorf("invalid floorId")
	}
	floor := &p.Floor[floorId-1]
	if spotId <= 0 || spotId > len(floor.Spots) {
		return nil, fmt.Errorf("invalid spot ID")
	}
	spot := floor.Spots[spotId-1]
	if spot.Isoccupied {
		return nil, fmt.Errorf("spot is already occupied")
	}
	spot.Isoccupied = true
	spot.Vehicle = vehicle
	floor.DisplayBoard.VacantSpots--
	ticket := &ParkingTicket{
		TicketId:  p.TicketCounter + 1,
		Vehicle:   vehicle,
		FloorId:   floorId,
		SpotId:    spotId,
		EntryTime: time.Now(),
	}
	p.Tickets = append(p.Tickets, ticket)
	// p.Tickets[ticket.TicketId] = ticket ->enhancement
	p.TicketCounter++
	return ticket, nil
}

func (p *ParkingLot) RemoveVehicle(floorID, spotID int, ticketID int) error {
	// p.Mutex.Lock()
	// defer p.Mutex.Unlock() -> concurrancy
	if floorID <= 0 || floorID > len(p.Floor) {
		return fmt.Errorf("invalid floor ID")
	}
	floor := &p.Floor[floorID-1]
	if spotID <= 0 || spotID > len(floor.Spots) {
		return fmt.Errorf("invalid spot ID")
	}
	spot := floor.Spots[spotID-1]
	if !spot.Isoccupied {
		return fmt.Errorf("spot is already empty")
	}
	spot.Isoccupied = false
	spot.Vehicle = nil
	floor.DisplayBoard.VacantSpots++

	for _, ticket := range p.Tickets {
		if ticket.TicketId == ticketID {
			exitTime := time.Now()
			ticket.ExitTime = &exitTime
			duration := exitTime.Sub(ticket.EntryTime).Hours()
			ticket.Amount = duration * 10.0
			break
		}
	}
	return nil
}

// If using hashmap enhancememnt
// func (p *ParkingLot) RemoveVehicle(ticketID int) error {
//     ticket, exists := p.Tickets[ticketID]
//     if !exists {
//         return fmt.Errorf("invalid ticket ID")
//     }

//     floor := &p.Floors[ticket.FloorID-1]
//     spot := floor.Spots[ticket.SpotID-1]

//     if !spot.IsOccupied {
//         return fmt.Errorf("spot is already empty")
//     }

//     spot.IsOccupied = false
//     spot.Vehicle = nil
//     floor.DisplayBoard.VacantSpots++

//     exitTime := time.Now()
//     ticket.ExitTime = &exitTime
//     duration := exitTime.Sub(ticket.EntryTime).Hours()
//     ticket.PaidAmount = duration * 10.0 // Assuming $10/hour rate

//     delete(p.Tickets, ticketID)

//     return nil
// }

func (g *Gate) GenerateTicket() bool {
	return g.Entry
}

func (g *Gate) ProcessPayment(ticket *ParkingTicket) float64 {
	if !g.Entry {
		duration := time.Since(ticket.EntryTime).Hours()
		return duration * 10.0 // Assuming $10/hour rate
	}
	return 0
}

func main() {
	parkingLot := NewParkingLot(3, 10, 4)

	Vehicle1 := &Vehicle{LicensePlate: "KA-01-HH-1234", VehicleType: car}
	Vehicle2 := &Vehicle{LicensePlate: "KA-01-HH-9999", VehicleType: Bike}
	// Vehicle3 := &Vehicle{LicensePlate: "KA-01-HH-5671", VehicleType: Truck}

	//park the Vehicle
	ticket1, err := parkingLot.ParkVehicle(1, 1, Vehicle1)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Vehicle 1 parked successfully", ticket1)
	}

	ticket2, err := parkingLot.ParkVehicle(2, 5, Vehicle2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Vehicle 1 parked successfully", ticket2)
	}

	// remove vehicle
	err1 := parkingLot.RemoveVehicle(1, 1, ticket1.TicketId)
	if err1 != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Vehicle removed successfully")
	}

	// Simulate ticket generation and payment processing
	gate := parkingLot.Gate[0] // Assume it's an entry gate
	if gate.GenerateTicket() {
		fmt.Println("Ticket generated")
	}

	exitGate := parkingLot.Gate[1]              // Assume it's an exit gate
	payment := exitGate.ProcessPayment(ticket2) // Assuming vehicle parked for 2 hours
	fmt.Printf("Payment due: $%.2f\n", payment)
}

// we can use a hashmap to improve the addition and deletion of ticket
