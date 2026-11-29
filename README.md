# IAMSODONE

A voice-first daily planner prototype. Say or type what you need to do; it makes a simple schedule with estimated task lengths and short breaks.

## Run it

You need Go 1.22 or newer. From this folder, run:

```sh
go run .
```

Open [http://localhost:8080](http://localhost:8080). Allow microphone access to use voice input. If voice recognition is unavailable in your browser, type your list instead.

Run the tests with:

```sh
go test ./...
```

## What it does (and doesn't)

- Go serves the app and creates a schedule locally; no account or API key is needed.
- Voice transcription uses the browser Web Speech API, which is not supported in every browser and may require an internet connection.
- The planner estimates task durations with simple keyword rules, preserves the order you said them in, starts at 9 AM, and adds a 10-minute break after about 90 minutes of work. Adjust the estimates to fit your day.
- This is a prototype, not an AI scheduler. Your text is sent only to the Go server running on your machine.

## Project structure

- `main.go` — Go web server and planning endpoint.
- `main_test.go` — planner tests.
- `web/index.html` — responsive interface, colors, and browser voice input.
