package ecs

type World struct {
    entities []*Entity
    systemManager *SystemManager
}

func NewWorld() *World {
    return &World{
        systemManager: NewSystemManager(),
    }
}

func (w *World) RegisterSystem(system System) {
    w.systemManager.RegisterSystem(system)
}

func (w *World) Update(dt float64) {
    w.systemManager.Update(dt)
}