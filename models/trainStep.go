package models
type TrainStep struct {
	Type EdgeType
	From StationID
	To StationID
	Start Time
	End Time
}
