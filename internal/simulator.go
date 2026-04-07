package internal

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/davecgh/go-spew/spew"
)


func (s *Simulator) Allocate()error{

	// initial refs
	randomRefs := s.randomRefs(s.Config.DefaultRefsPerObject)

	//allocate
	id,err := s.Heap.Allocate(randomRefs)

	if err != nil{
		return err
	}

	// decide a percentage chance that the object created is a root in this case 30 percent
	if rand.Float64() < 0.3 {
		s.Roots.Add(id)
	}

	return nil
}

func (s *Simulator) AddReference()error{
	fmt.Print("adding a reference\n")

	from := s.randomObject(s.Config.Rand)
	if from == nil{
		return errors.New("no object in heap")
	}
	to := s.randomObject(s.Config.Rand)
	if to == nil{
		return errors.New("no object in heap")
	}

	err := s.Heap.AddReference(from.ID,to.ID)
	if err != nil{
		return err
	}
	return nil
}

func (s *Simulator) RemoveReference()error{
	fmt.Printf("removing a reference\n")
	from := s.randomObject(s.Config.Rand)
	if from == nil{
		return errors.New("no object in heap")
	}
	  if len(from.Refs) == 0 {
        return errors.New("object has no references to remove")
    }
	delID := from.Refs[s.Config.Rand.Intn(len(from.Refs))]

	err := s.Heap.RemoveReference(from.ID,delID)
	if err != nil{
		return err
	}
	return nil
}

func (s *Simulator) AddRoot()error{
	fmt.Printf("adding a root\n")

	obj := s.randomObject(s.Config.Rand)
	if obj == nil{
		return errors.New("no object present in heap")
	}
	err := s.Roots.Add(obj.ID)
	
	if err != nil{
		return err
	}
	return nil
}

func (s *Simulator) RemoveRoot()error{
	fmt.Print("removing a root")
	id := s.randomRoot()
	if id == -1{
		return errors.New("no root present in the system")
	}
	err := s.Roots.Remove(id)
	if err != nil {
		return err
	}
	return nil
}

func (s *Simulator) RunGC()error{
	fmt.Printf("running the gc\n")
	// run the mark phase first
	err := s.Heap.Mark(s.Roots)

	spew.Dump(s.Heap.Objects)
	if err != nil{
		return err
	}
	// then the sweep phase
	s.Heap.Sweep()

	spew.Dump(s.Heap.Objects)

	// the clear the marks.. not necessary i am just ensuring proper cleanage
	s.Heap.ClearMarks()
	return nil

}

// this chooses a random action to happen in the simulation
func (s *Simulator) Step()error{
	action := s.Config.Rand.Intn(5) // cause there are currently 5 options
	switch action {
	case 0:
		err := s.Allocate()
		if err != nil{
			return err
		}
	case 1:
		err := s.AddReference()
		if err != nil{
			return err
		}
	case 2:
		err :=s.RemoveReference()
		if err != nil{
			return err
		}
	case 3:
		err := s.AddRoot()
		if err != nil{
			return err
		}
	case 4:
		err := s.RemoveRoot()
		if err != nil{
			return err
		}

	}
	return nil
}


// for running the simulation 
func (s *Simulator) Run(){
	tick := 0

	for {
		tick++

		err := s.Step()
		printError(err)

		// periodic gc
		if tick % s.Config.GCInterval == 0{
			err := s.RunGC()
			printError(err)
		}

		// log the events
		s.logState(tick)

		// print current values in heap and roots
		spew.Dump(s.Heap)
		spew.Dump(s.Roots)

		//  a second
		time.Sleep(1000 * time.Millisecond)
	}
}

// below are helper functions
func (s *Simulator) logState(tick int) {
	fmt.Printf("\n--- Tick %d ---\n", tick)
	fmt.Printf("Objects: %d\n", len(s.Heap.Objects))
	fmt.Printf("Roots: %d\n", len(s.Roots.Set))
}

func (s *Simulator) randomRefs(no int)[]int{
	if len(s.Heap.Objects) == 0{
		return []int{}
	}
	randomRefs := make([]int,0)
	if(no > s.Config.MaxRefsPerObject){
		return randomRefs
	}

	for range no{
		randomRef := s.Heap.Objects[s.Config.Rand.Intn(len(s.Heap.Objects))]
		if randomRef == nil{
			return nil
		}
		val := findIndexInIntSlice(randomRef.ID,randomRefs)
		if val == -1 {
			continue
		}
		randomRefs = append(randomRefs,randomRef.ID)
	}
	return randomRefs
}

func (s *Simulator) randomObject(r *rand.Rand)*Object{
	if len(s.Heap.Objects) == 0{
		return nil
	}
	keys := make([]int,0,len(s.Heap.Objects))
	for key := range s.Heap.Objects{
		keys = append(keys, key)
	}
	id := keys[r.Intn(len(keys))]
	return s.Heap.Objects[id]
}

func (s *Simulator) randomRoot() int {

	if len(s.Roots.Set) == 0{
		return -1
	}
    // Get all keys from the map
    keys := make([]int, 0, len(s.Roots.Set))
    for k := range s.Roots.Set {
        keys = append(keys, k)
    }
    
    randomKey := keys[s.Config.Rand.Intn(len(keys))]
    return randomKey
}