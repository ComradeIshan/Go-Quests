package enum

type OrderState int

const (
	StateCreated OrderState = iota
	StatePaid
	StatePacked
	StateShipped
	StateDelivered
	StateCancelled
	StateReturned
)

func (s OrderState) String() string {
	// TODO: implement
	states := map[OrderState]string{
		StateCreated : "created",
		StatePaid : "paid",
		StatePacked : "packed",
		StateShipped : "shipped",
		StateDelivered : "delivered",
		StateCancelled : "cancelled",
		StateReturned : "returned",
	}
	return states[s]
}

func NextState(current OrderState, action string) OrderState {
	// TODO: implement
	switch current {
	case StateCreated:
		switch action{
		case "pay":
			return StatePaid
		case "cancel":
			return StateCancelled
		}
	case StatePaid:
		switch action{
		case "pack":
			return StatePacked
		
	    case "cancel":
			return StateCancelled
		}
	case StatePacked:
		switch action{
		case "ship":
			return StateShipped
		}
	case StateShipped:
		switch action{
		case "deliver":
			return StateDelivered 
		
	    case "return":
			return StateReturned
		}

    case StateDelivered :
		switch action {
		case "return":
			return StateReturned
			
		}
	case StateCancelled, StateReturned:
		return current
	default:
		panic("Unknown order state")
	}
	return current
}
