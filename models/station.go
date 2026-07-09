package models

type Station struct {
	Name            string
	X               uint32
	Y               uint32
	DistanceToEnd   int
	DistanceToStart int
	Capacity        Capacity
}
