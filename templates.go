package main

import (
	"html/template"
)

var (
	waitingForAdminTemplate = template.Must(template.New("").Parse(`
	<h1 class="play-bold">Cris Adivina | Lobby</h1>
	<div id="playersContainer" ws-connect="{{.WS}}" class="players-container">
	{{ range $player := .Players }}
		<div class="player">
			<div class="player-image">
				<img style="width:100;height:100%;" src="https://api.dicebear.com/9.x/pixel-art/svg?seed={{$player.ID}}" />
			</div>
			<p class="play-regular">{{$player.Name}}</p>
		</div>
	{{ end }}
	</div>
	<p class="play-regular">Waiting for admin to start...</p>
	`))

	waitingForStartTemplate = template.Must(template.New("").Parse(`
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<p class="play-regular">Code: {{.Code}}</p>
			<p class="play-regular">Waiting for players to join...</p>
			<div id="playersContainer" ws-connect="{{.WS}}" class="players-container">
				<div class="player">
					<div class="player-image">
						<img style="width:100;height:100%;" src="https://api.dicebear.com/9.x/pixel-art/svg?seed={{.PlayerID}}" />
					</div>
					<p class="play-regular">{{.PlayerName}}</p>
				</div>
			</div>
			<button hx-get="/start-match/{{.Code}}" class="crisadivina-btn">start</button>
			`))

	newPlayerTemplate = template.Must(template.New("").Parse(`
		<div hx-swap-oob="beforeend:#playersContainer" id="playersContainer">
			<div class="player">
				<div class="player-image">
					<img style="width:100%;height:100%;" src="https://api.dicebear.com/9.x/pixel-art/svg?seed={{.PlayerID}}" />
				</div>
				<p class="play-regular">{{.PlayerName}}</p>
			</div>
		</div>`))

	gameTableTemplate = template.Must(template.New("").Parse(`
			<div id="gameContainer" hx-swap-oob="innerHTML">
				<h1 class="play-bold">Cris Adivina | Match</h1>
				<p id="remainingAttempts" class="play-regular">Remaining attempts: {{.RemainingAttempts}}</p>
				<div id="tableContainer"  class="table-container" ws-connect="{{.WS}}">
					{{ range $selection := .Selections }}
						<button hx-swap="outerHTML" hx-get="/guess/{{$.GameID}}/{{$.PlayerID}}/{{$selection}}" class="selection-btn" id="selection-{{ $selection }}">{{ $selection }}</button>
					{{ end }}
				</div>
			</div>
			`))

	drawTableTemplate = template.Must(template.New("").Parse(`
  <div id="gameContainer" hx-swap-oob="innerHTML" class="game-container">
    <h1 class="play-bold">Cris Adivina</h1>

    <h2 class="play-bold draw-title">
      🤝 Draw! Target <strong>{{ .Target }}</strong>
    </h2>

    <p class="play-regular draw-subtitle">
      No one won this round.
    </p>

    <p class="play-regular">
      Remaining attempts: {{.RemainingAttempts}}
    </p>

    <div class="table-container">
			<p class="play-regular">Selections</p>
      {{ range $selection := .Selections }}
        <button
          hx-swap="outerHTML"
          class="selection-btn">
          {{ $selection }}
        </button>
      {{ end }}
    </div>
  </div>
`))

	endGameWinnerTemplate = template.Must(template.New("").Parse(`
  <div id="gameContainer" hx-swap-oob="innerHTML" class="game-container">
    <h1 class="play-bold">Cris Adivina | End</h1>

    <h2 class="play-bold">Congratulations!</h2>

		<div class="player">
			<div class="player-image">
				<img style="width:100;height:100%;" src="https://api.dicebear.com/9.x/pixel-art/svg?seed={{.PlayerID}}" />
			</div>
			<p class="play-regular">{{.PlayerName}}</p>
			<p class="">{{.Target}}</p>

			{{ range .Players }}
				<div class="table-container">
					<p><strong>{{ .Name }}</strong></p>
					<p class="play-regular">Selections</p>

					{{ range .Guesses }}
						<button
							hx-swap="outerHTML"
							class="selection-btn">
							{{ . }}
						</button>
					{{ end }}
				</div>
			{{ end }}
		</div>
  </div>
`))
)
