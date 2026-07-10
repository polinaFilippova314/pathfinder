package models

type Station struct {
	Name            string
	X               uint16
	Y               uint16
	DistanceToEnd   int
	DistanceToStart int
	Capacity        Capacity
}
