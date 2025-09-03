package main

type Game interface {
	Roll(int)
	Score() int
}

type BowlingGame struct {
	Frames    int
	GameScore int
}

func (b *BowlingGame) Roll(balls int) {
	b.GameScore = balls
}

func (b *BowlingGame) Score() int {
	return b.GameScore
}


func InitBowlingGame() *BowlingGame {
	return &BowlingGame{10, 0}
}
