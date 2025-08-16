package ecs

type Entity uint

const (
	InvalidEntity Entity = iota
)

func NewEntity() Entity {
	staticEntityCounter++
	return Entity(staticEntityCounter)
}

var staticEntityCounter uint