package main

import gc "github.com/Cxons/gcsimulator/internal"


func main(){
	// heap config
	rand := gc.LocalRand()
	config := gc.SimConfig{
		MaxHeapSize: 100,
		MaxRefsPerObject: 10,
		DefaultRefsPerObject: 3,
		GCInterval: 6,
		Rand : rand,
	}
	// create a heap
	heap := gc.Heap{
		Objects: make(map[int]*gc.Object),
		MaxSize: config.MaxHeapSize,
	}
	// create roots struct
	root := gc.Roots{
		Set: make(map[int]struct{}),
		Heap: &heap,
	}

	// now our simulator
	simulator := gc.Simulator{
		Heap: &heap,
		Roots: &root,
		Config: config,
	}

	// run simulation
	simulator.Run()

}