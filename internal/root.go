package internal


func NewRoot(heap *Heap)*Roots{
	return &Roots{
		Set: make(map[int]struct{}),
		Heap: heap,
	}
}



func (r *Roots) Add(id int)error{
	if _,err := validateObject(id,r.Heap); err != nil{
		return err
	}
	r.Set[id] = struct{}{}
	return nil
}

func (r *Roots) Remove(id int)error{
	if _,err := validateObject(id,r.Heap); err != nil{
		return err
	}
	delete(r.Set,id)
	return nil
}