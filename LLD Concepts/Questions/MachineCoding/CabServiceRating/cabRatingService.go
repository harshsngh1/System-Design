package main

import (
	"container/heap"
	"fmt"
)

type CabDriver struct {
	Name         string
	AvgRating    float32
	TotalRides   int
	BlockedRider map[string]bool
}

type RideTaker struct {
	Name          string
	AvgRating     float32
	TotalRides    int
	BlockedDriver map[string]bool
}

type Repository interface {
	GetDriver(name string) (*CabDriver, bool)
	SaveDriver(driver CabDriver)
	GetRider(name string) (*RideTaker, bool)
	SaveRider(rider RideTaker)
}

type Ride struct {
	RiderName    string
	RiderRating  int
	DriverName   string
	DriverRating int
}

type InMemoryRepository struct {
	drivers map[string]CabDriver
	riders  map[string]RideTaker
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		drivers: make(map[string]CabDriver),
		riders:  map[string]RideTaker{},
	}
}

func (repo *InMemoryRepository) GetDriver(name string) (*CabDriver, bool) {
	driver, exists := repo.drivers[name]
	return &driver, exists
}

func (repo *InMemoryRepository) SaveDriver(driver CabDriver) {
	repo.drivers[driver.Name] = driver
}

func (repo *InMemoryRepository) GetRider(name string) (*RideTaker, bool) {
	rider, exists := repo.riders[name]
	return &rider, exists
}

func (repo *InMemoryRepository) SaveRider(rider RideTaker) {
	repo.riders[rider.Name] = rider
}

// Priority queue for matching drivers (Min-Heap by rating)
type DriverHeap []*CabDriver

func (h DriverHeap) Len() int {
	return len(h)
}
func (h DriverHeap) Less(i, j int) bool {
	return h[i].AvgRating > h[j].AvgRating
}
func (h DriverHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *DriverHeap) Push(x interface{}) {
	*h = append(*h, x.(*CabDriver))
}
func (h *DriverHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type CabService struct {
	repo       Repository
	driverHeap *DriverHeap
}

func NewCabService(repo Repository) *CabService {
	h := &DriverHeap{}
	heap.Init(h)
	return &CabService{
		repo:       repo,
		driverHeap: h,
	}
}

func (cs *CabService) PostRideProcess(ride Ride) {
	riderName := ride.RiderName
	riderRating := ride.RiderRating
	driverName := ride.DriverName
	driverRating := ride.DriverRating

	// Update rider information
	rider, exists := cs.repo.GetRider(riderName)
	if !exists {
		cs.repo.SaveRider(RideTaker{Name: riderName, AvgRating: float32(riderRating), TotalRides: 1, BlockedDriver: make(map[string]bool)})
	} else {
		rider.TotalRides++
		rider.AvgRating = ((rider.AvgRating * float32(rider.TotalRides-1)) + float32(riderRating)) / float32(rider.TotalRides)
		if driverRating == 1 {
			rider.BlockedDriver[driverName] = true
		}
		cs.repo.SaveRider(*rider)
	}

	// Update driver information
	driver, exists := cs.repo.GetDriver(driverName)
	if !exists {
		cs.repo.SaveDriver(CabDriver{Name: driverName, AvgRating: float32(driverRating), TotalRides: 1, BlockedRider: make(map[string]bool)})
	} else {
		driver.TotalRides++
		driver.AvgRating = (float32(driverRating) + float32(driver.AvgRating)) / float32(driver.TotalRides)
		if riderRating == 1 {
			driver.BlockedRider[riderName] = true
		}
		cs.repo.SaveDriver(*driver)
		heap.Push(cs.driverHeap, driver) // Add/update driver in heap
	}
}

func (cs *CabService) MatchDriverRider(riderName string) string {
	rider, exists := cs.repo.GetRider(riderName)
	if !exists {
		// Return the best-rated driver
		if len(*cs.driverHeap) > 0 {
			return (*cs.driverHeap)[0].Name
		}
		return "No suitable driver found"
	}

	// Return the best-rated driver who is not blocked by the rider
	for _, driver := range *cs.driverHeap {
		if !rider.BlockedDriver[driver.Name] && driver.AvgRating > rider.AvgRating {
			return driver.Name
		}
	}
	return "No suitable driver found"
}

func main() {
	repo := NewInMemoryRepository()
	cabService := NewCabService(repo)

	// Example usage
	cabService.PostRideProcess(Ride{RiderName: "Alice", RiderRating: 5, DriverName: "Bob", DriverRating: 4})
	fmt.Println(cabService.MatchDriverRider("Alice"))
}

//My implementation is below

// package main

// type CabDriver struct {
// 	Name         string
// 	AvgRating    float32
// 	TotalRides   int
// 	BlockedRider map[string]bool
// }

// type RideTaker struct {
// 	Name          string
// 	AvgRating     float32
// 	TotalRides    int
// 	BlockedDriver map[string]bool
// }

// type Ride struct {
// 	RiderName    string
// 	RiderRating  int
// 	DriverName   string
// 	DriverRating int
// }

// var StoreRiderInfo map[string]RideTaker
// var StoreDriverInfo map[string]CabDriver

// func PostRideProcess(ride Ride) {
// 	riderName := ride.RiderName
// 	riderRating := ride.RiderRating
// 	driverName := ride.DriverName
// 	driverRating := ride.DriverRating

// 	// if driverRating == 1|| riderRating == 1{
// 	// 	UpdateBlockedList(driverName,riderName)
// 	// }

// 	rider, exists := StoreRiderInfo[riderName]
// 	if !exists {
// 		StoreRiderInfo[riderName] = RideTaker{Name: riderName, AvgRating: float32(riderRating), TotalRides: 1, BlockedDriver: make(map[string]bool)}
// 	} else {
// 		rider.TotalRides += 1
// 		rider.AvgRating = ((rider.AvgRating * float32(rider.TotalRides-1)) + float32(riderRating)) / float32(rider.TotalRides)
// 		if driverRating == 1 {
// 			rider.BlockedDriver[driverName] = true
// 		}
// 		StoreRiderInfo[riderName] = rider
// 	}

// 	driver, exists := StoreDriverInfo[driverName]
// 	if !exists {
// 		StoreDriverInfo[driverName] = CabDriver{Name: driverName, AvgRating: float32(driverRating), TotalRides: 1, BlockedRider: make(map[string]bool)}
// 	} else {
// 		driver.TotalRides += 1
// 		driver.AvgRating = (float32(driverRating) + float32(driver.AvgRating)) / float32(driver.TotalRides)
// 		if riderRating == 1 {
// 			driver.BlockedRider[riderName] = true
// 		}
// 		StoreDriverInfo[driverName] = driver
// 	}

// }

// func MatchDriverRider(riderName string) string {
// 	rider, exists := StoreRiderInfo[riderName]
// 	var bestDriver string
// 	var highestRating float32
// 	if !exists {
// 		// return driver with best rating
// 		for key, value := range StoreDriverInfo {
// 			if value.AvgRating > highestRating {
// 				highestRating = value.AvgRating
// 				bestDriver = key
// 			}
// 		}
// 	} else {
// 		// return driver with best rating who is not blocked by rider
// 		for key, value := range StoreDriverInfo {
// 			if value.AvgRating > highestRating && value.AvgRating > rider.AvgRating && !rider.BlockedDriver[key] {
// 				highestRating = value.AvgRating
// 				bestDriver = key
// 			}
// 		}
// 	}
// 	if bestDriver == "" {
// 		return "No suitable driver found"
// 	}
// 	return bestDriver
// }

// func main() {

// }
