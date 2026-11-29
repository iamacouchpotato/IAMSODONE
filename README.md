# IAMSODONE

A voice-first daily planner. Speak or type your tasks, make a schedule, and check off tasks to bloom a tree made entirely from dots.

## Run on your Mac

```sh
brew install go
# Or install Go 1.22+ from https://go.dev/dl/
git clone https://github.com/iamacouchpotato/IAMSODONE.git
cd IAMSODONE
go run .
```

Keep Terminal open and visit **http://localhost:8080**. The GitHub repository page is only the source code, not the running app.

## If the website says “Load failed”

The app now makes plans in the browser if its Go API is unavailable, including when served as a static site. If you are running the Go app locally, make sure `go run .` is still running and visit `http://localhost:8080` (not the GitHub repository URL). Refresh after pulling the latest changes:

```sh
git pull
go run .
```

## Tests

```sh
go test ./...
```

Voice recognition depends on browser support and microphone permissions. Task times are estimates; the plan begins at 9 AM and adds a short break after roughly 90 minutes of focus. The Go API and browser planner use simple rules, not an AI model.
