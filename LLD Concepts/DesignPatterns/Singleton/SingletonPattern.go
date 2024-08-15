package main

import (
	"fmt"
	"sync"
)

var lock = &sync.Mutex{}

type single struct {
}

var singleInstance *single

func getInstance() *single {
	if singleInstance == nil {
		lock.Lock()
		defer lock.Unlock()
		if singleInstance == nil {
			fmt.Println("Creting Single Instance Now")
			singleInstance = &single{}
		} else {
			fmt.Println("Single Instance already created-1")
		}
	} else {
		fmt.Println("Single Instance already created-2")
	}
	return singleInstance
}

// Above code ensures that only one instance of the single struct is created. Some point worth noting.

// There is a check at the start for nil singleInstance. This is to prevent the expensive lock operations every time
// getinstance() method is called. If this check fails then it means that singleInstance is already created
// The singleInstance is created inside the lock.
// There is another check for nil singleIinstance after the lock is acquired. This is to make sure that if
// more than one goroutine bypass the first check then only one goroutine is able to create the singleton instance
// otherwise each of the goroutine will create its own instance of the single struct.

func main() {
	for i := 0; i < 100; i++ {
		go getInstance()
	}
	// Scanln is similar to Scan, but stops scanning at a newline and
	// after the final item there must be a newline or EOF.
	fmt.Scanln()
}
