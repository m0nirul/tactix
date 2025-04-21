package ecs

type Entity struct {
    ID       int
    components map[reflect.Type]Component
}

func NewEntity(id int) *Entity {
    return &Entity{ID: id, components: make(map[reflect.Type]Component)}
}

func (e *Entity) AttachComponent(c Component) {
    e.components[reflect.TypeOf(c)] = c
}

func (e *Entity) DetachComponent(c Component) {
    delete(e.components, reflect.TypeOf(c))
}

func (e *Entity) GetComponent(t reflect.Type) Component {
    return e.components[t]
}