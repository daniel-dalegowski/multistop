# multistop

A simple terminal app for running several named stopwatches at once.

Each stopwatch can be started, paused, reset, renamed or deleted on its own.
Times are shown as `HH:MM:SS.cc`, and a green or red dot shows whether each
one is running.

![multistop running three named stopwatches](docs/demo.gif)


Stopwatches are saved after every change to
`$XDG_STATE_HOME/multistop/state.json` (by default
`~/.local/state/multistop/state.json`) and restored when you start the app again.
Stopwatches don't count while the app is closed: any that were running come
back paused at the time they had reached when you quit. (If the app is killed
without warning, such as by closing its terminal, they stop within a second
of that.)

Use `multistop -state <file>` to keep a separate set of stopwatches in another file.

## Building

### With Home Manager

I install this in home manager, for which `nix/module.nix` provides a module:

```nix
{
  imports = [ /path/to/multistop/nix/module.nix ];
  programs.multistop.enable = true;
}
```

### With Go

Requires Go 1.24 or newer. To install it to `$GOBIN` (by default `~/go/bin`):

```sh
go install github.com/daniel-dalegowski/multistop@latest
```

Or, from a clone of this repository:

```sh
go build
./multistop
```

## Special Thanks to the Following Libraries

- [Bubble Tea](https://github.com/charmbracelet/bubbletea): TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles): text input
- [Lip Gloss](https://github.com/charmbracelet/lipgloss): styling

## License

MIT. See [LICENSE](LICENSE).
