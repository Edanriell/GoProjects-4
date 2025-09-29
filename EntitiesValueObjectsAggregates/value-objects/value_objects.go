package main

type Point struct {
	x int
	y int
}

func NewPoint(x, y int) Point {
	return Point{
		x: x,
		y: y,
	}
}

const (
	DirectionUnknown = iota
	DirectionNorth
	DirectionSouth
	DirectionEast
	DirectionWest
)

func TrackPlayer() {
	currLocation := NewPoint(3, 4)
	currLocation = Move(currLocation, DirectionNorth)
}

func Move(currLocation Point, direction int) Point {
	switch direction {
	case DirectionNorth:
		return NewPoint(currLocation.x, currLocation.y+1)
	case DirectionSouth:
		return NewPoint(currLocation.x, currLocation.y-1)
	case DirectionEast:
		return NewPoint(currLocation.x+1, currLocation.y)
	case DirectionWest:
		return NewPoint(currLocation.x-1, currLocation.x)
	default:
		//	do a barrel roll
	}
	return currLocation
}

//	We should aim to use value objects as much as possible when modeling our domain. This is because
//	they are the safest constructs we can use when implemented correctly. We do not have to worry about
//	consumers incorrectly modifying our instance in a way we did not intend.
//	If you care only about the values of an object, then it should preferably be a value object. Some other
//	questions to ask yourself to ensure a value object is the right choice for you are:
//	• Is it possible for me to treat this object as immutable?
//	• Does it measure, quantify, or describe a domain concept?
//	• Can it be compared to other objects of the same type by its values?
//	If the answers to all these questions are yes, a value object is probably right for your use case.
