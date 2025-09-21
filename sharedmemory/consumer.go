package sharedmemory

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

func Consumer() {
	const (
		name = "/Users/Evan/Workspace/shared-memory-demo/shm-demo" // Linux shared memory path
		SIZE = 4096
	)

	// Open the shared memory object
	shmFd, err := unix.Open(name, unix.O_RDONLY, 0666)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cons: Shared memory failed: %v\n", err)
		os.Exit(1)
	}
	defer unix.Close(shmFd)

	// Map memory
	shmBase, err := unix.Mmap(shmFd, 0, SIZE, unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cons: Map failed: %v\n", err)
		os.Exit(1)
	}
	defer unix.Munmap(shmBase)

	display("cons", shmBase, 64)
	fmt.Printf("%s", shmBase)

	// Unmap and close handled by defer

	// Remove the shared memory segment
	if err := os.Remove(name); err != nil {
		fmt.Fprintf(os.Stderr, "cons: Error removing %s: %v\n", name, err)
		os.Exit(1)
	}

	for {
		msg := string(shmBase)
		fmt.Printf("Consumer read: %s", msg)
		time.Sleep(time.Duration(10) * time.Second)
	}
}
