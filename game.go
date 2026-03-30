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

	go func() {
		select {}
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
	selections := []int{}

	for i := g.Min; i <= g.Max; i++ {
		selections = append(selections, i)
	}

	for _, player := range g.Players {

		var data = struct {
			PlayerID          string
			RemainingAttempts int
			WS                string
			Selections        []int
			GameID            string
		}{
			player.ID,
			g.MaxTries,
			fmt.Sprintf("/ws/%s/%s", g.ID, player.ID),
			selections,
			g.ID,
		}

		writer, err := player.conn.NextWriter(websocket.TextMessage)
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			continue
		}

		err = gameTableTemplate.Execute(writer, &data)
		if err != nil {
			fmt.Printf("Error Executing Game Table: %+v\n data: %+v\n", err, data)
			continue
		}

		writer.Close()
	}

}

func (g *Game) GetPlayer(playerID string) *Player {
	for _, player := range g.Players {
		if player.ID == playerID {
			return player
		}
	}
	return nil
}

func (g *Game) Guess(guess int, playerId string) (bool, error) {
	p := g.GetPlayer(playerId)
	if p == nil {
		return false, fmt.Errorf("Player with the given ID (%s) is not part of the game.", playerId)
	}

	if len(p.Guesses) >= g.MaxTries {
		return false, fmt.Errorf("Player can't try anymore.")
	}

	isCorrect := false

	p.setClosestGuess(guess, g.target)
	p.Guesses = append(p.Guesses, guess)

	if guess == g.target {
		isCorrect = true
	}

	return isCorrect, nil
}

func (g *Game) HasAllPlayerGuessed() bool {
	for _, player := range g.Players {
		if len(player.Guesses) < g.MaxTries {
			return false
		}
	}
	return true
}

func (g *Game) EndGame() {
	closestGuess := g.Players[0].closestGuess
	winner := g.Players[0]

	for _, p := range g.Players[1:] {
		closest := calcClosestGuess(p.closestGuess, closestGuess, g.target)
		if closest == -1 {
			g.NotifyDraw()
			return
		}

		if closest == p.closestGuess {
			winner = p
		}

		closestGuess = closest
	}

	g.Winner = winner
	g.NotifyWinner(g.Winner)
}

func (g *Game) NotifyDraw() {

	for _, player := range g.Players {
		var data = struct {
			RemainingAttempts int
			Selections        []int
			Target            int
		}{
			RemainingAttempts: g.MaxTries - len(player.Guesses),
			Target:            g.target,
		}

		for _, selection := range player.Guesses {
			data.Selections = append(data.Selections, selection)
		}

		writer, err := player.conn.NextWriter(websocket.TextMessage)
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			continue
		}

		err = drawTableTemplate.Execute(writer, &data)
		if err != nil {
			fmt.Printf("Error Executing: %+v\n", err)
			continue
		}

		writer.Close()
	}
}

func (g *Game) NotifyWinner(winner *Player) {
	var data = struct {
		PlayerID   string
		PlayerName string
		Target     int
		Players    []Player
	}{
		winner.ID,
		winner.Name,
		g.target,
		[]Player{},
	}

	for _, player := range g.Players {
		data.Players = append(data.Players, *player)
	}

	for _, player := range g.Players {
		writer, err := player.conn.NextWriter(websocket.TextMessage)
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			continue
		}

		err = endGameWinnerTemplate.Execute(writer, &data)
		if err != nil {
			fmt.Printf("Error Executing: %+v\n", err)
			continue
		}

		writer.Close()
	}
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
