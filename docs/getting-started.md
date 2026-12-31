# Getting Started, A Developer's Guide

[Tech Stack](#tech-stack) - [Prerequisites](#prerequisites) - [Development Server](#development-server) - [Code Contributions](#code-contribution) - [Next Steps](#next-steps)

## Philosophy
OpenSplit was created to provide a cross-platform speedrun split timer with a high degree of visual customization via CSS skins.

## Tech Stack
Opensplit uses [Wails v3](https://v3.wails.io/) which provides a native application that uses Go and [React with Typescript](https://react.dev/).
To effectively contribute you'll need some familiarity with both Go and React.

> If something in this guide is inaccurate, out of date, or doesn't work you are highly encouraged to raise an issue or submit a correction

## Prerequisites
#### Follow the installation steps at each link
* [**Go >= 1.26.8**](https://go.dev/doc/install)
  * Add Go’s bin directory to your PATH if you want to run Go-installed tools directly.
  * Windows after using installer: `setx PATH "$($env:PATH);$env:USERPROFILE\go\bin"`
  * Linux: `echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.bashrc && source ~/.bashrc`
  * macOS (zsh): `echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.zshrc && source ~/.zshrc`
* [**Node >= 22.19**](https://nodejs.org/en/download/)
  * [**NVM**](https://github.com/nvm-sh/nvm) or [**NVM for Windows**](https://github.com/coreybutler/nvm-windows) is highly recommended
  * After NVM install:
    * Windows:
        ```
        nvm install lts
        nvm use lts
      ```
    * Linux/macOS:
        ```
        nvm install --lts
        nvm use --lts 
        ```
* [**Wails v3 CLI**](https://v3.wails.io/)
  * install with: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`
  * Run `task bindings` to verify the installation. Task checks PATH first, then Go’s install directory.
* [**Task**](https://github.com/go-task/task)
  * install with `go install github.com/go-task/task/v3/cmd/task@latest`
  * Makefile alternative that runs tasks to make your life a bit easier than shell commands via `Taskfile.yml`
  * Verify: `task --version`
* [**Git**](https://git-scm.com/downloads)
* [**Golang-CI**](https://golangci-lint.run/docs/welcome/install/#binaries)
  * Install with GitBash if you're on Windows
  * Technically optional, but CI runs this and will block PRs until it passes
  * Verify: `golangci-lint --version`

## Linux dependencies

On Ubuntu 24.04, install the desktop libraries and X11 hotkey headers with
`sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev libxi-dev`.
Task uses `XDG_SESSION_TYPE` to select the hotkey provider. Set `WAILS_TAGS=x11` or
`WAILS_TAGS=wayland` to override it.

## Development Server

Run `task bindings` to regenerate the TypeScript bindings in `frontend/bindings`
and the command constants. Both `task dev` and `task build` do this automatically.

* From the checkout root run: `task dev` 
  * Compiles Go backend, generates frontend bindings, and installs all frontend dependencies
  * This can take some time the first time you run it
  * Hot-Reload
    * Changes to frontend (React) are hot-reloaded and instantly viewable in the application
    * Changes to backend (Go) will cause a recompilation and reload of the application
  * If you get en error related to native rollup optional dependencies, make sure you ran `task clean` first.  You only have to do that once.

## Code Contribution
* Use relevant prefixes in your branch naming
  * New features or enhancements: `feat/feature-description`
  * Bugs or other problems: `fix/problem-to-fix`
  * Non-bug project upkeep: `chore/what-needs-doing`
  * Documentation updates: `docs/new-docs-page`
* Add unit test coverage against mock interface implementations for new Go features, 
no coverage needed for Wails internals or concrete implementations (e.g. OS filesystem hooks)
* Rebase main before creating PRs
* `task fmt` and `task lint` before creating PRs
* PRs must pass lint and unit tests before merge.
* All merges to main must be squash commits


## Next Steps
Get to know the [Architecture](architecture.md) of OpenSplit
