package game

import (
    "tactix/pkg/ecs"
)

type Game struct {
    world *ecs.World
}

func NewGame() *Game {
    return &Game{
        world: ecs.NewWorld(),
    }
}

func (g *Game) Update(dt float64) {
    g.world.Update(dt)
}