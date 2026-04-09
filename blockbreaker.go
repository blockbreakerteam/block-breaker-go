// Package blockbreaker provides a block breaker game engine.
// Homepage: https://block-breaker-game.com
package blockbreaker

type Game struct{ Score, Lives, Level int }

func New() *Game { return &Game{Score: 0, Lives: 3, Level: 1} }
func (g *Game) Update(dt float64) string { return "playing" }
