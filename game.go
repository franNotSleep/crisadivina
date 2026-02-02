package main

import (
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/oklog/ulid/v2"
	"math"
	"math/rand/v2"
)

type Player struct {
	ID           string
	Name         string
	Guesses      []int
	closestGuess int
	conn         *websocket.Conn
}

func ulidString() string {
	return ulid.Make().String()
}

func createPlayer(name string) *Player {
	return &Player{
		ID:           ulidString(),
		Name:         name,
		Guesses:      []int{},
		closestGuess: -1,
	}
}

func (p *Player) SetConn(conn *websocket.Conn) {
	p.conn = conn
}

func (p *Player) setClosestGuess(guess int, target int) {
	guessFloat := float64(guess)
	targetFloat := float64(target)

	if p.closestGuess < 0 {
		p.closestGuess = guess
	} else if math.Abs(guessFloat-targetFloat) < math.Abs(float64(p.closestGuess)-targetFloat) {
		p.closestGuess = guess
	}
}

type Game struct {
	ID          string
	Players     []*Player
	target      int
	Winner      *Player
	MaxTries    int
	NewPlayerCh chan Player
	EndGameCh   chan any
	StartGameCh chan any
	Min         int
	Max         int
}

var gamesDB = make(map[string]*Game)

func NewGame(min int, max int) *Game {
	target := rand.IntN(max-min) + min
	game := &Game{
		ID:          ulidString(),
		Winner:      nil,
		MaxTries:    3,
		Max:         max,
		Min:         min,
		Players:     []*Player{},
		target:      target,
		NewPlayerCh: make(chan Player),
		EndGameCh:   make(chan any),
		StartGameCh: make(chan any),
	}
	gamesDB[game.ID] = game

	go func() {
		for newPlayer := range game.NewPlayerCh {
			var data = struct {
				PlayerID   string
				PlayerName string
			}{
				newPlayer.ID,
				newPlayer.Name,
			}

			for _, player := range game.Players {
				if player.ID == newPlayer.ID {
					continue
				}

				writer, err := player.conn.NextWriter(websocket.TextMessage)
				if err != nil {
					fmt.Printf("Error: %+v\n", err)
					continue
				}

				err = newPlayerTemplate.Execute(writer, &data)
				if err != nil {
					fmt.Printf("Error Executing: %+v\n", err)
					continue
				}

				writer.Close()
			}
		}
	}()

	return game
}

func GetGame(gameId string) *Game {
	return gamesDB[gameId]
}

func (g *Game) JoinGame(playerName string) *Player {
	player := createPlayer(playerName)
	fmt.Printf("Sending Player: %+v\n", player)

	g.Players = append(g.Players, player)
	g.NewPlayerCh <- *player

	return player
}

func (g *Game) StartMatch() {
	g.StartGameCh <- struct{}{}
}

func (g *Game) GetPlayer(playerID string) *Player {
	for _, player := range g.Players {
		if player.ID == playerID {
			return player
		}
	}
	return nil
}

func (g *Game) Guess(guess int, playerId string) (error, bool) {
	p := g.GetPlayer(playerId)
	if p == nil {
		return fmt.Errorf("Player with the given ID (%s) is not part of the game.", playerId), false
	}

	if len(p.Guesses) >= g.MaxTries {
		return fmt.Errorf("Player can't try anymore."), false
	}

	isCorrect := false

	p.setClosestGuess(guess, g.target)

	if guess == g.target {
		g.endGame()
		isCorrect = true
	}

	return nil, isCorrect
}

func (g *Game) endGame() {
	closestGuess := g.Players[0].closestGuess
	winner := g.Players[0]

	for _, p := range g.Players[1:] {
		closest := calcClosestGuess(p.closestGuess, closestGuess, g.target)
		if closest == -1 {
			return
		}

		if closest == p.closestGuess {
			winner = p
		}

		closestGuess = closest
	}

	g.Winner = winner
}

func calcClosestGuess(guess1 int, guess2 int, target int) int {
	guess1Float := float64(guess1)
	guess2Float := float64(guess2)
	targetFloat := float64(target)
	result1 := math.Abs(guess1Float - targetFloat)
	result2 := math.Abs(guess2Float - targetFloat)

	if result1 == result2 {
		return -1
	} else if result1 < result2 {
		return guess1
	}

	return guess2
}
