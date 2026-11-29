# IAMSODONE 🌸

A voice-first daily planner. Speak or type your to-dos, get a simple schedule, then check off tasks and watch your cherry blossom tree bloom.

## Run on your Mac

1. Install Go 1.22 or newer from [go.dev/dl](https://go.dev/dl/) (or with Homebrew: `brew install go`).
2. In Terminal, run:

   ```sh
   git clone https://github.com/iamacouchpotato/IAMSODONE.git
   cd IAMSODONE
   go run .
   ```

3. Leave Terminal running and open **http://localhost:8080** in your browser. Allow microphone access for voice input. If voice recognition is unavailable, type your tasks.

> The GitHub repository is the source code, not the live website. The Go server must be running on your computer for `/api/plan` to create a schedule; GitHub Pages alone cannot run this Go backend.

## Tests

```sh
go test ./...
```

## How the prototype works

- Go serves the page and creates a schedule locally. No account, external AI, or API key is needed.
- Browser speech recognition transcribes voice; support varies by browser. Check the transcript before generating the schedule.
- Task durations are estimates based on simple keywords, tasks stay in the order you said them, the day starts at 9 AM, and a short break is added after roughly 90 minutes of focus.
- Check off tasks as you finish them to grow the cherry blossom tree. Your progress lives in the current page session.
- Your task text is sent only to the Go server running on your computer.
