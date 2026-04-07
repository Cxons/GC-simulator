package internal

import (
	"errors"
	"fmt"
	"math/rand"
)


func validateObjectRefs(refs[]int, heap *Heap)[]int{
	validRefs := make([]int,0)

	for _,ref := range refs{
		if _,exists := heap.Objects[ref]; exists{
			validRefs = append(validRefs, ref)
		}
	}	
	return validRefs
}

func validateObject(id int,heap *Heap)(*Object,error){
	obj,exists := heap.Objects[id]
	if(!exists){
		return nil,errors.New("object does not exist in heap")
	}
	return obj,nil
}

// again -1 for non existence 
func findIndexInIntSlice(num int, slice []int)int{
	for idx, val := range slice{
		if val == num {
			return idx
		}
	}
	return -1
}

func LocalRand()*rand.Rand{
	src := rand.NewSource(1)
	return rand.New(src)
}

func printError(err error) {
    if err != nil {
        fmt.Printf("❌ Error: %v\n", err)
    }
}