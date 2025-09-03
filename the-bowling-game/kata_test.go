package main

import "testing"

func TestKata(t *testing.T) {
	t.Run("rolling 3 balls", func(t *testing.T) {
		var game Game
		game = InitBowlingGame()
		game.Roll(3)
		expectedScore := 3
		gotScore := game.Score()

		if expectedScore != gotScore {
			t.Errorf("expected score to be %v but got %v", expectedScore, gotScore)
		}
	})

	t.Run("rolling 5 balls", func(t *testing.T) {
		var game Game
		game = InitBowlingGame()
		game.Roll(5)
		expectedScore := 5
		gotScore := game.Score()

		if expectedScore != gotScore {
			t.Errorf("expected score to be %v but got %v", expectedScore, gotScore)
		}
	})
}
