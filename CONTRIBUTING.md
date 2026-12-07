# Contributing

GoobKit is one person's hobby project, shared in case it is useful. Issues and pull requests are welcome, but there is **no promise of review time**, and changes that reopen settled design decisions (see `AGENTS.md`) are unlikely to be taken.

## Build and test

Node 20 or newer, Go 1.26 or newer; for the template also the Wails CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`).

```bash
npm install          # once, at the repository root
scripts/check.sh     # every check: npm test, the Go helpers' tests, the template's go vet and go test
npm run gallery      # look at what you changed, light and dark, at http://127.0.0.1:5180
```

`scripts/check.sh` must pass before a pull request. If you changed a component, look at it in the gallery in both columns; if you changed the template, build it with `wails3 build` and open it.

## What matters

- **Tokens only**: no hard-coded colours or sizes in components. A new value is a new token, and `npm test` must cover its contrast.
- **One look everywhere**, icons in one colour, icon buttons with tooltips, and **every feature with its own switch**.
- **Contracts first**: a change to how apps talk to each other starts in `contracts/`, then the Go helpers.
- **Documents are edited in place**: update the README section that describes what you changed, and add a line to "Quirks and limits" if it has one.
- **Say where you tested**: macOS, Linux (which desktop) or Windows, and what you didn't run. "It compiles" is not "it works".
- **No personal data** in code, tests, screenshots or commit messages.
- New dependencies need a licence that allows redistribution and an entry in `THIRD_PARTY.md`.

By contributing you agree that your contribution is licensed under the MIT licence in `LICENSE`.
