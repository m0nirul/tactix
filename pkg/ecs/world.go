package ecs

import (
	"errors"
	"sync"
)

type World struct {
	entities map[uint64]*Entity
	components map[reflect.Type]map[uint64]Component
	systems []System
	mutex sync.RWMutex
}

func NewWorld() *World {
	return &World{
		entities: make(map[uint64]*Entity),
		components: make(map[reflect.Type]map[uint64]Component),
	}
}

func (w *World) AddEntity(e *Entity) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if _, ok := w.entities[e.ID]; ok {
		return errors.New("entity already exists")
	}
	w.entities[e.ID] = e
	return nil
}

func (w *World) RemoveEntity(id uint64) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if _, ok := w.entities[id]; !ok {
		return errors.New("entity does not exist")
	}
	delete(w.entities, id)
	for _, cmps := range w.components {
		delete(cmps, id)
	}
	return nil
}

func (w *World) AddComponent(e *Entity, c Component) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	typeKey := reflect.TypeOf(c)
	if _, ok := w.components[typeKey]; !ok {
		w.components[typeKey] = make(map[uint64]Component)
	}
	w.components[typeKey][e.ID] = c
	return nil
}

func (w *World) RemoveComponent(e *Entity, typeKey reflect.Type) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if cmps, ok := w.components[typeKey]; ok {
		delete(cmps, e.ID)
	}
	return nil
}