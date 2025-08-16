package ecs

import (
	"errors"
	"fmt"
)

type World struct {
	entities map[Entity]map[string]Component
	systems   []System
}

func NewWorld() *World {
	return &World{
		entities: make(map[Entity]map[string]Component),
	}
}

func (w *World) AddEntity(e Entity, components map[string]Component) error {
	if _, ok := w.entities[e]; ok {
		return errors.New("entity already exists")
	}
	w.entities[e] = components
	return nil
}

func (w *World) RemoveEntity(e Entity) error {
	if _, ok := w.entities[e]; !ok {
		return fmt.Errorf("entity %v does not exist", e)
	}
	delete(w.entities, e)
	return nil
}

func (w *World) RegisterSystem(s System) {
	w.systems = append(w.systems, s)
}

func (w *World) Update() {
	for _, s := range w.systems {
		s.Update(w)
	}
}