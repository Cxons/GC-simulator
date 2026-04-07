package internal

import (
	"errors"
	"fmt"
)

// this creates a heap i.e a region or space in memory
func NewHeap(config *SimConfig)*Heap{
	return &Heap{
		Objects: make(map[int]*Object),
		NextID: 1,
		MaxSize: config.MaxHeapSize,
	}
}

// allocates memory to an object upon creation and returns the id, -1 for failure
func (h *Heap) Allocate(refs []int)(int,error){
	// first check if heap limit is reached 
	if(len(h.Objects) >= h.MaxSize){
		return -1,errors.New("heap full")
	}
	// validate object refs 
	validatedRefs := validateObjectRefs(refs,h)

	objectId:= h.NextID
	object:= &Object{
		ID: objectId,	//create object and allocate to heap
		Refs: validatedRefs,
	}
	
	// update heap nextId
	h.NextID = objectId + 1

	// add to heap
	h.Objects[objectId] = object

	return objectId,nil
}

func (h *Heap) GetObjectID(id int) (*Object,error){
	return validateObject(id,h)
}

func (h *Heap) AddReference(fromID int, toID int)error{
	// validate the to be referenced object id
	_,err := validateObject(toID,h)
	if err != nil{
		return err
	}

	// validate the base object id
	baseObj,err := validateObject(fromID,h)
	if err != nil{
		return err
	}

	// if reference already exists return 
	if idx:= findIndexInIntSlice(toID,baseObj.Refs); idx != -1{
		return nil
	}
	
	baseObj.Refs = append(baseObj.Refs, toID)

	return nil
}

func (h *Heap) RemoveReference(fromID int, delID int)error{
	// validate the referenced object id

	// note to self: refObj in addreference and removereference means different object
	refObj,err := validateObject(fromID,h)
	if err != nil{
		return err
	}

	idx := findIndexInIntSlice(delID,refObj.Refs)
	if idx == -1{
		return errors.New("object id not present in reference slice")
	}

	refObj.Refs = append(refObj.Refs[:idx],refObj.Refs[idx +1:]...)
	return nil
}

func (h *Heap) ReplaceReference(fromID int, oldID int, newID int)error{
	_,err := validateObject(newID,h)
	if err != nil{
		return err
	}

	baseObj,err := validateObject(fromID,h)

	if err != nil {
		return err
	}

	idx := findIndexInIntSlice(oldID,baseObj.Refs)

	if idx == -1 {
		return errors.New("oldID does not exist in base reference slice")
	}

	baseObj.Refs[idx] = newID
	return nil
}

// during gc this marks objects that are still reachable
func (h *Heap) Mark(roots *Roots)error{
// omo make Jehovah help person cause i fit write rubbish for this part 

// i would be using dfs(depth first search) to traverse the roots and their referenced object descendants

	var recursiveMark func(objectId int)error

 	recursiveMark = func(objectId int)error{

	// first find the actual object
	obj,err := validateObject(objectId,h)
	if err != nil {
		return err
	}

	// this prevents duplicate and unnecessary marking or processing of object nodes
	if obj.Marked {
		return nil
	}

	// then mark the object
	obj.Marked = true
	
	// now loop through the references of that object
	for _,val := range obj.Refs{
	
			err := recursiveMark(val)
			if err != nil{
				return err
			}
	}	

	return nil
 }

 // then i call the recursive function for each root 
 for id := range roots.Set{
	err := recursiveMark(id)
	if err != nil{
		return  err
	}
 }
 return nil

}

// this is important for every gc cycle
func (h *Heap) ClearMarks(){
	for _,obj := range h.Objects{
		obj.Marked = false
	}
}

func (h *Heap) Sweep(){
	for id,obj := range h.Objects{
		if !obj.Marked{
			fmt.Printf("💀 Sweeping object %d (unreachable)\n", id)
			delete(h.Objects,id)
		}else{
			// this also automatically clears all mark bits for the next gc cycle
			obj.Marked = false
		}
	}
}