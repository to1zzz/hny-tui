Я бы убрал лишние бейджи, HTML, декоративные разделители и подробные инструкции. Оставил компактный README в стиле небольшого open-source CLI-проекта.

# hny-tui

An interactive New Year countdown and celebration TUI for Linux, written in Go.

## Features

- Live countdown until New Year.
- Automatic celebration banner on January 1.
- Three color palettes: Rainbow, Winter, Neon.
- Manual celebration toggle.
- No external dependencies.

## Controls

| Key            | Action                  |
| -------------- | ----------------------- |
| `n`            | Toggle celebration mode |
| `c`            | Switch color palette    |
| `q` / `Ctrl+C` | Quit                    |

## Installation

Download the latest binary from [Releases](https://github.com/to1zzz/hny-tui/releases).

Or build from source:

```
git clone https://github.com/to1zzz/hny-tui.git
cd hny-tui
go build -o hny-tui .
```

## Usage

```
./hny-tui
```
