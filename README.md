# IAMSODONE

A voice-first daily planner. Speak or type your tasks, make a schedule, and check off tasks to bloom a tree made entirely from dots.

## Start with Docker

Install and open Docker Desktop, clone this repository, then from the project directory run:

```sh
docker compose up --build
```

Open **http://localhost:8080**. Stop the app with `Ctrl+C`. To run it in the background, use `docker compose up --build -d`; stop it with `docker compose down`.

## Start without Docker

With Go 1.22 or newer installed, run:

```sh
go run .
```

Then open **http://localhost:8080**.

## Tests

```sh
go test ./...
```

Voice recognition depends on browser support and microphone permissions. Task times are estimates; the plan begins at 9 AM and adds a short break after roughly 90 minutes of focus. The planner uses simple rules, not an AI model.
