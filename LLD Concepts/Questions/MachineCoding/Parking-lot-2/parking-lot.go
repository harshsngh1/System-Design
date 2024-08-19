package parking_lot

import (
	"errors"
	"fmt"
	"sync"
)

type VehicleType int

const (
	TwoWheeler VehicleType = iota
	FourWheeler
	Truck
)

type Vehicle struct {
	licensePlate string
	vehicleType  VehicleType
}

type ParkingSpot struct {
	Id       string
	Occupied bool
	vehicle  *Vehicle
	Type     VehicleType
}

type ParkingLevel struct {
	Id    string
	Spots map[string]*ParkingSpot
}

type ParkingLot struct {
	levels map[string]*ParkingLevel
	mutex  sync.Mutex
}

func NewParkingLot(level map[string]*ParkingLevel) *ParkingLot {
	return &ParkingLot{
		levels: level,
	}
}

func createSpots(numSpots int) map[string]*ParkingSpot {
	spots := make(map[string]*ParkingSpot, numSpots)
	for i := 0; i < numSpots; i++ {
		spots[fmt.Sprintf("%d", i)] = &ParkingSpot{
			Id:       fmt.Sprintf("%d", i),
			Occupied: false,
			Type:     FourWheeler,
		}
	}
	return spots
}

func NewParkingLevel(id string, numSpots int) *ParkingLevel {
	return &ParkingLevel{
		Id:    id,
		Spots: createSpots(numSpots),
	}
}

func (pl *ParkingLot) AssignSpot(vehicle *Vehicle) (*ParkingSpot, error) {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	for _, level := range pl.levels {
		for _, spot := range level.Spots {
			if !spot.Occupied && spot.Type == vehicle.vehicleType {
				spot.Occupied = true
				spot.vehicle = vehicle
				return spot, nil
			}
		}
	}
	return nil, errors.New("no available spot for the vehicle type")
}

func (pl *ParkingLot) ReleaseSpot(spotID string) error {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	for _, level := range pl.levels {
		if spot, exists := level.Spots[spotID]; exists {
			if !spot.Occupied {
				return errors.New("spot is already free")
			}
			spot.Occupied = false
			spot.vehicle = nil
			return nil
		}
	}
	return errors.New("spot not found")
}

func (pl *ParkingLot) CheckAvailability(vehicleType VehicleType) int {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	count := 0
	for _, level := range pl.levels {
		for _, spot := range level.Spots {
			if !spot.Occupied && spot.Type == vehicleType {
				count++
			}
		}
	}
	return count
}

func main() {
	// Create parking levels with spots
	levels := map[string]*ParkingLevel{
		"level-1": NewParkingLevel("level-1", 100),
		"level-2": NewParkingLevel("level-2", 150),
	}

	// Create a parking lot
	parkingLot := NewParkingLot(levels)

	// Create a vehicle
	vehicle := &Vehicle{
		licensePlate: "ABC123",
		vehicleType:  FourWheeler,
	}

	// Assign a spot to the vehicle
	spot, err := parkingLot.AssignSpot(vehicle)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Vehicle assigned to spot: %s\n", spot.Id)
	}

	// Check availability
	available := parkingLot.CheckAvailability(FourWheeler)
	fmt.Printf("Available spots for four-wheelers: %d\n", available)

	// Release the spot
	err = parkingLot.ReleaseSpot(spot.Id)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Spot released successfully")
	}
}
