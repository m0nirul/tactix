package ecs

import "reflect"

type Component interface{}

type Health struct {
    Value int
}

func (h *Health) Type() reflect.Type {
    return reflect.TypeOf(h)
}