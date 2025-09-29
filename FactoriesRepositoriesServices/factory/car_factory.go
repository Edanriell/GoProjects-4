package main

import (
	"errors"
	"log"
)

//	The factory pattern is typically used in object-oriented programming and is defined as an object with
//	the primary responsibility of creating other objects

type Car interface {
	BeepBeep()
}

type BMW struct {
	heatedSeatSubscriptionEnabled bool
}

func (B BMW) BeepBeep() {
	panic("implement me")
}

type Tesla struct {
	autoPilotEnabled bool
}

func (t Tesla) BeepBeep() {
	panic("implement me")
}

func BuildCar(carType string) (Car, error) {
	switch carType {
	case "bmw":
		return BMW{heatedSeatSubscriptionEnabled: true}, nil
	case "tesla":
		return Tesla{autoPilotEnabled: true}, nil
	default:
		return nil, errors.New("unknown car type")
	}
}

func main() {
	myCar, err := BuildCar("tesla")
	if err != nil {
		log.Fatal(err)
	}
	// do something with myCar
	_ = myCar
}

//	Factories are a great way to standardize the creation of complex structs and can be useful as your
//	application grows in complexity. Factories also provide encapsulation (that is, hiding the internal details
//	of an object from the caller and only exposing the minimal interface they need). Finally, factories can
//	help ensure business invariants are enforced at the time of object creation, which can dramatically
//	simplify our domain model.
