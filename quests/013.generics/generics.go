package generics

type List[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

// Push adds a value to the end of the list.
func (lst *List[T]) Push(v T) {
	// TODO: implement
	newElement := &element[T]{val: v}
	if lst.head == nil {
		lst.head = newElement
		lst.tail = newElement
	} else {
		lst.tail.next = newElement //this connects the current last element to the new element
		lst.tail = newElement
	}
}

// Pop removes the last element and returns it.
func (lst *List[T]) Pop() (T, bool) {
	// TODO: implement
	var zero T
	if lst.head == nil { //this is the usual convention
		return zero, false
	} 
	if lst.head == lst.tail {
		value := lst.tail.val 
		lst.head = nil
		lst.tail = nil
		return value, true
	}
	current := lst.head
	for current.next != lst.tail {
		current = current.next
	}
	Value := lst.tail.val
	current.next = nil
	lst.tail = current
	return Value, true
}

// AllElements returns a slice of all elements in the list.
func (lst *List[T]) AllElements() []T {
	// TODO: implement
	result := []T{}
	current := lst.head
	for current != nil {
		result = append(result, current.val)
		current = current.next
	}
	return result
}
