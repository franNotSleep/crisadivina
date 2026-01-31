package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("POST /hx-create-match", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/html")

		html := fmt.Sprintf(`
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<h3 class="play-bold">Code: %s</h1>
			<div style="input-setup-container">
				<input
					type="text"
					class="form-control custom-input"
					placeholder="Nombre"
				/>

				<input
					type="number"
					class="form-control custom-input"
					placeholder="desde"
				/>

				<input
					type="number"
					class="form-control custom-input"
					placeholder="hasta"
				/>
			</div>

      <div class="player-buttons">
        <button class="player-btn">p1</button>
        <button class="player-btn">p2</button>
      </div>

      <button class="crisadivina-btn">start match</button>
		`, "supercode")

		w.Write([]byte(html))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
