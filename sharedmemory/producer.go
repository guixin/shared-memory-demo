package sharedmemory

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

func display(prog string, bytes []byte, n int) {
	fmt.Printf("display: %s\n", prog)
	for i := 0; i < n; i++ {
		fmt.Printf("%02x", bytes[i])
		if (i+1)%16 == 0 {
			fmt.Printf("\n")
		} else {
			fmt.Printf(" ")
		}
	}
	fmt.Printf("\n")
}

func Producer() {
	const (
		name = "/Users/Evan/Workspace/shared-memory-demo/shm-demo"
		SIZE = 4096
	)

	// Create shared memory object
	shmFd, err := unix.Open(name, unix.O_CREAT|unix.O_RDWR, 0666)
	if err != nil {
		fmt.Fprintf(os.Stderr, "prod: Shared memory failed: %v\n", err)
		os.Exit(1)
	}
	defer unix.Close(shmFd)

	// Set size
	if err := unix.Ftruncate(shmFd, SIZE); err != nil {
		fmt.Fprintf(os.Stderr, "prod: Ftruncate failed: %v\n", err)
		os.Exit(1)
	}

	// Map memory
	shmBase, err := unix.Mmap(shmFd, 0, SIZE, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		fmt.Fprintf(os.Stderr, "prod: Map failed: %v\n", err)
		os.Exit(1)
	}
	defer unix.Munmap(shmBase)

	display("prod", shmBase, 64)

	i := 0
	for {
		msg := fmt.Sprintf("Message #%d at %s\n", i, time.Now().Format(time.RFC3339))
		copy(shmBase, make([]byte, SIZE)) // clear previous
		copy(shmBase, msg)
		fmt.Printf("Producer wrote: %s", msg)
		i++
		time.Sleep(time.Duration(10) * time.Second)
	}
}
