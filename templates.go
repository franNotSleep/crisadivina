package main

import (
	"html/template"
)

var (
	waitingForAdminTemplate = template.Must(template.New("").Parse(`
	<h1 class="play-bold">Cris Adivina | Lobby</h1>
	<div class="player">
		<div class="player-image">
			<img style="width:100;height:100%;" src="https://api.dicebear.com/9.x/pixel-art/svg?seed={{.PlayerID}}" />
		</div>
		<p class="play-regular">{{.PlayerName}}</p>
			<p class="play-regular">Waiting for admin to start...</p>
	</div>
	`))

	waitingForStartTemplate = template.Must(template.New("").Parse(`
      <h1 class="play-bold">Cris Adivina | Lobby</h1>
			<p class="play-regular">Code: {{.Code}}</p>
			<p class="play-regular">Waiting for players to join...</p>
			<div id="playersContainer" ws-connect="{{.WS}}" class="players-container"></div>
			<button type="submit" class="crisadivina-btn">start</button>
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
)
