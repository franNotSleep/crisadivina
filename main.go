package main

import (
	"fmt"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"strconv"
)

var (
	codeMapGame map[string]*Game = map[string]*Game{}
	upgrader                     = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

func serveWs(w http.ResponseWriter, r *http.Request) {
	gameId := r.PathValue("gameID")
	playerId := r.PathValue("playerID")

	code := gameId[len(gameId)-5:]

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Error upgrading connection: %+v\n", err)
		return
	}

	game, ok := codeMapGame[code]

	if !ok {
		fmt.Printf("Game was not found.\n")
		return
	}

	p := game.GetPlayer(playerId)
	p.SetConn(ws)
	fmt.Printf("Listening for game: %+v\n", game)
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/ws/{gameID}/{playerID}", serveWs)

	http.HandleFunc("GET /start-match/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		game := codeMapGame[code]

		game.StartMatch()
		w.WriteHeader(http.StatusNoContent)
	})

	http.HandleFunc("POST /create-match", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		minStr := r.Form.Get("min")
		min, err := strconv.Atoi(minStr)
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte("Invalid min int"))
		}

		maxStr := r.Form.Get("max")
		max, err := strconv.Atoi(maxStr)
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte("Invalid max int"))
		}

		newGame := NewGame(min, max)
		code := newGame.ID[len(newGame.ID)-5:]
		codeMapGame[code] = newGame
		fmt.Printf("Game with the code %s: %+v\n", code, codeMapGame[code])
		player := newGame.JoinGame("Admin")

		var data = struct {
			Code       string
			WS         string
			PlayerName string
			PlayerID   string
		}{
			code,
			fmt.Sprintf("/ws/%s/%s", newGame.ID, player.ID),
			player.Name,
			player.ID,
		}

		err = waitingForStartTemplate.Execute(w, &data)
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		code := r.Form.Get("code")
		playerName := r.Form.Get("name")

		if playerName == "" || code == "" {
			w.Write([]byte("Player name or code are not being sent"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		game, ok := codeMapGame[code]
		if !ok {
			fmt.Fprintf(w, "Game with the code %s was not found", code)
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}

		player := game.JoinGame(playerName)

		var data = struct {
			WS      string
			Players []*Player
		}{
			fmt.Sprintf("/ws/%s/%s", game.ID, player.ID),
			game.Players,
		}

		waitingForAdminTemplate.Execute(w, &data)
	})

	http.HandleFunc("GET /join", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		code := query.Get("code")

		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		_, ok := codeMapGame[code]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		html := fmt.Sprintf(`
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<form hx-swap="innerHTML" hx-target="#gameContainer" hx-post="/join">
				<div style="input-setup-container">
					<input
						name="name"
						type="text"
						class="form-control custom-input"
						placeholder="Player name"
					/>
					<input name="code" style="display:none;" value="%s" />
					<button type="submit" class="crisadivina-btn">Ready!</button>
				</div>
			</form>
		`, code)

		w.Write([]byte(html))
	})

	http.HandleFunc("GET /guess/{gameID}/{playerID}/{code}", func(w http.ResponseWriter, r *http.Request) {
		gameId := r.PathValue("gameID")
		playerId := r.PathValue("playerID")
		selection := r.PathValue("code")

		code := gameId[len(gameId)-5:]
		game := codeMapGame[code]
		player := game.GetPlayer(playerId)

		if len(player.Guesses) >= game.MaxTries {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		guess, err := strconv.Atoi(selection)
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			fmt.Fprintf(w, "Invalid guess: %s", selection)
			return
		}

		buttonURL := fmt.Sprintf("/guess/%s/%s/%d", game.ID, player.ID, guess)
		buttonHTML := fmt.Sprintf(`<button hx-get="%s" class="selection-btn active" id="selection-%d">%d</button>`, buttonURL, guess, guess)

		hasWon, err := game.Guess(guess, player.ID)

		if hasWon {
			game.Winner = player
			game.NotifyWinner(player)
			return
		}

		if game.HasAllPlayerGuessed() {
			w.WriteHeader(http.StatusNoContent)
			game.EndGame()
			return
		}

		remainingAttemptsHTML := fmt.Sprintf(`
		<p hx-swap-oob="true" id="remainingAttempts" class="play-regular">Remaining attempts: %d</p>
		`, game.MaxTries-len(player.Guesses))

		w.Write([]byte(buttonHTML))
		w.Write([]byte(remainingAttemptsHTML))
	})

	http.HandleFunc("GET /create-match", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/html")

		html := `
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<form hx-swap="innerHTML" hx-target="#gameContainer" hx-post="/create-match">
				<div style="input-setup-container">
					<input
						name="min"
						type="number"
						class="form-control custom-input"
						placeholder="Minimum"
					/>

					<input
						name="max"
						type="number"
						class="form-control custom-input"
						placeholder="Maximum"
					/>
					<button type="submit" class="crisadivina-btn">start match</button>
				</div>
			</form>
		`

		w.Write([]byte(html))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
