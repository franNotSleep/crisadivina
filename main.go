package main

import (
	"fmt"
	"log"
	"strconv"
	"net/http"
)

var (
// codeMapGame map[string]*Game = map[string]*Game{}
)

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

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
		fmt.Printf("Game: %+v\n", newGame);
	})

	http.HandleFunc("GET /create-match", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/html")

		html := `
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<form hx-post="/create-match">
				<div style="input-setup-container">
					<input
						name="min"
						type="number"
						class="form-control custom-input"
						placeholder="desde"
					/>

					<input
						name="max"
						type="number"
						class="form-control custom-input"
						placeholder="hasta"
					/>
					<button type="submit" class="crisadivina-btn">start match</button>
				</div>
			</form>
		`

		w.Write([]byte(html))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
