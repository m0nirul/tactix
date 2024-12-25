package ecs

type System interface {
    Update(dt float64)
}

type SystemManager struct {
    systems []System
}

func NewSystemManager() *SystemManager {
    return &SystemManager{}
}

func (sm *SystemManager) RegisterSystem(system System) {
    sm.systems = append(sm.systems, system)
}

func (sm *SystemManager) Update(dt float64) {
    for _, system := range sm.systems {
        system.Update(dt)
    }
}