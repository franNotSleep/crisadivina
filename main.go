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
	code := gameId[len(gameId)-5:]

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Error upgrading connection: %+v\n", err)
		return
	}

	game := codeMapGame[code]
	fmt.Printf("Listening for game: %+v\n", game)

	for player := range game.NewPlayerCh {
		fmt.Printf("Received: %+v\n", player)
		var data = struct {
			PlayerID   string
			PlayerName string
		}{
			player.ID,
			player.Name,
		}

		writer, err := ws.NextWriter(websocket.TextMessage)
		if err != nil {
			fmt.Printf("Error: %+v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		err = newPlayerTemplate.Execute(writer, &data)
		if err != nil {
			fmt.Printf("Error Executing: %+v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		writer.Close()
	}
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/ws/{gameID}", serveWs)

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

		var data = struct {
			Code string
			WS   string
		}{
			code,
			fmt.Sprintf("/ws/%s", newGame.ID),
		}

		waitingForStartTemplate.Execute(w, &data)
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
			PlayerName string
			PlayerID   string
		}{
			player.Name,
			player.ID,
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
