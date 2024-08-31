package ecs

type Entity interface {
    ID() int
    AddComponent(interface{})
    GetComponent(interface{}) interface{}
}