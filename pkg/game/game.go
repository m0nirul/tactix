package game

import (
	"fmt"
)

type Game struct {
}

func NewGame() *Game {
	return &Game{}
}

func (g *Game) String() string {
	return "Tactix Game"
}
