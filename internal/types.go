package internal

import "math/rand"


type Object struct {
	ID int
	Refs []int // refer to references to other objects
	Marked bool // determines if object is marked to be garbage collected
}

type Heap struct {
	Objects map[int]*Object
	NextID int // this is because i am using integer based ids so this ensures idempotency/uniqueness
	MaxSize int
}

type Roots struct {
	Set map[int]struct{}
	Heap *Heap 
}


type Simulator struct {
	Heap *Heap
	Roots *Roots
	Config SimConfig
	
}

type SimConfig struct {
	 GCInterval int // after how many ticks should the GC run
	 MaxRefsPerObject int // maximum refs an object can reference..In the real world this constraints might be cause of hardware or OS
	 DefaultRefsPerObject int // this is the initial number of references attached on object creation
	 MaxHeapSize int
	 Rand *rand.Rand // for randomization
}
