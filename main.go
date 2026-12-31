package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	altScreenEnter = "\x1b[?1049h"
	altScreenExit  = "\x1b[?1049l"
	cursorHide     = "\x1b[?25l"
	cursorShow     = "\x1b[?25h"
	clearScreen    = "\x1b[2J\x1b[H"
	resetColor     = "\x1b[0m"
	bold           = "\x1b[1m"

	// Linux termios ioctl constants (amd64/arm64)
	tcgets = 0x5401
	tcsets = 0x5402

	icanon = 0x0002
	echo   = 0x0008
	isig   = 0x0001
	vmin   = 6
	vtime  = 5
)

type termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Line   uint8
	Cc     [32]uint8
	Ispeed uint32
	Ospeed uint32
}

var palettes = [][]string{
	// Rainbow
	{"\x1b[31m", "\x1b[33m", "\x1b[32m", "\x1b[36m", "\x1b[34m", "\x1b[35m"},
	// Winter
	{"\x1b[97m", "\x1b[96m", "\x1b[36m", "\x1b[94m", "\x1b[34m"},
	// Neon
	{"\x1b[95m", "\x1b[91m", "\x1b[93m", "\x1b[92m", "\x1b[96m"},
}

var paletteNames = []string{"Rainbow", "Winter", "Neon"}

var happyNewYearBanner = []string{
	`  _   _    _    ____  ____  __   __   _   _ _______        __   __ _____    _    ____  `,
	` | | | |  / \  |  _ \|  _ \ \ \ / /  | \ | | ____\ \      / /   \ \ / / ____|  / \  |  _ \ `,
	` | |_| | / _ \ | |_) | |_) | \ V /   |  \| |  _|  \ \ /\ / /     \ V /|  _|   / _ \ | |_) |`,
	` |  _  |/ ___ \|  __/|  __/   | |    | |\  | |___  \ V  V /       | | | |___ / ___ \|  _ < `,
	` |_| |_/_/   \_\_|   |_|      |_|    |_| \_|_____|  \_/\_/        |_| |_____/_/   \_\_| \_\`,
}

func ioctlTermios(fd uintptr, req uintptr, t *termios) error {
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		req,
		uintptr(unsafe.Pointer(t)),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func enableRawStdin(fd uintptr) (*termios, error) {
	var orig termios

	if err := ioctlTermios(fd, tcgets, &orig); err != nil {
		return nil, err
	}

	raw := orig
	raw.Lflag &^= (icanon | echo | isig)
	raw.Cc[vmin] = 1
	raw.Cc[vtime] = 0

	if err := ioctlTermios(fd, tcsets, &raw); err != nil {
		return nil, err
	}

	return &orig, nil
}

func restoreStdin(fd uintptr, orig *termios) {
	if orig != nil {
		_ = ioctlTermios(fd, tcsets, orig)
	}
}

func colorizeBanner(lines []string, pal []string, offset int) string {
	var sb strings.Builder

	for r, line := range lines {
		runes := []rune(line)

		for c, ch := range runes {
			if ch == ' ' {
				sb.WriteRune(' ')
				continue
			}

			color := pal[(c+r+offset)%len(pal)]
			sb.WriteString(color)
			sb.WriteString(bold)
			sb.WriteRune(ch)
			sb.WriteString(resetColor)
		}

		sb.WriteByte('\n')
	}

	return sb.String()
}

func colorizeText(text string, pal []string, offset int) string {
	var sb strings.Builder
	runes := []rune(text)

	for i, ch := range runes {
		if ch == ' ' {
			sb.WriteRune(' ')
			continue
		}

		color := pal[(i+offset)%len(pal)]
		sb.WriteString(color)
		sb.WriteString(bold)
		sb.WriteRune(ch)
		sb.WriteString(resetColor)
	}

	return sb.String()
}

func nextNewYear(now time.Time) time.Time {
	return time.Date(
		now.Year()+1,
		time.January,
		1,
		0, 0, 0, 0,
		now.Location(),
	)
}

func isNewYearDay(now time.Time) bool {
	return now.Month() == time.January && now.Day() == 1
}

func formatDurationParts(d time.Duration) (days, hours, minutes, seconds int) {
	if d < 0 {
		d = 0
	}

	totalSeconds := int(d.Seconds())

	days = totalSeconds / 86400
	rem := totalSeconds % 86400

	hours = rem / 3600
	rem %= 3600

	minutes = rem / 60
	seconds = rem % 60

	return
}

func render(now time.Time, forceNY bool, palIdx int, frame int) {
	pal := palettes[palIdx]
	celebrate := forceNY || isNewYearDay(now)

	var out strings.Builder

	out.WriteString(clearScreen)

	out.WriteString("\x1b[90m┌────────────────────────────────────────────────────────────────────────────────────────┐\x1b[0m\n")

	modeLabel := "AUTO"
	if forceNY {
		modeLabel = "FORCED (n)"
	}

	header := fmt.Sprintf(
		"  NEW YEAR TUI  |  Local: %s  |  Palette: %s  |  Mode: %s",
		now.Format("2006-01-02 15:04:05"),
		paletteNames[palIdx],
		modeLabel,
	)

	out.WriteString(colorizeText(header, pal, frame/2))
	out.WriteString("\n\x1b[90m└────────────────────────────────────────────────────────────────────────────────────────┘\x1b[0m\n\n\n")

	if celebrate {
		out.WriteString(colorizeBanner(happyNewYearBanner, pal, frame))
		out.WriteString("\n\n")

		msg := fmt.Sprintf(
			"          HAPPY NEW YEAR %d! Wishing you a peaceful, bright, and wonderful year ahead.",
			now.Year(),
		)

		out.WriteString(colorizeText(msg, pal, frame+3))
		out.WriteString("\n")
	} else {
		target := nextNewYear(now)
		d, h, m, s := formatDurationParts(target.Sub(now))

		title := fmt.Sprintf("Time left until New Year %d:", target.Year())
		out.WriteString("  " + colorizeText(title, pal, frame) + "\n\n")

		countdown := fmt.Sprintf(
			"  %d days  %02d hours  %02d minutes  %02d seconds",
			d, h, m, s,
		)

		out.WriteString(colorizeText(countdown, pal, frame*2))
		out.WriteString("\n\n")

		out.WriteString("  \x1b[90mA special New Year banner will appear on January 1st.\x1b[0m\n")
	}

	out.WriteString("\n\n\x1b[90m────────────────────────────────────────────────────────────────────────────────────────\x1b[0m\n")
	out.WriteString("  [\x1b[1mn\x1b[0m] Toggle celebration   [\x1b[1mc\x1b[0m] Switch palette   [\x1b[1mq / Ctrl+C\x1b[0m] Quit\n")

	fmt.Print(out.String())
}

func main() {
	fd := os.Stdin.Fd()

	origTermios, err := enableRawStdin(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "raw stdin failed: %v\n", err)
	}

	fmt.Print(altScreenEnter, cursorHide)

	defer func() {
		fmt.Print(cursorShow, altScreenExit)
		restoreStdin(fd, origTermios)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	keyCh := make(chan byte, 16)

	go func() {
		buf := make([]byte, 1)

		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				return
			}

			if n > 0 {
				keyCh <- buf[0]
			}
		}
	}()

	forceNY := false
	palIdx := 0
	frame := 0

	render(time.Now(), forceNY, palIdx, frame)

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-sigCh:
			return

		case b := <-keyCh:
			switch b {
			case 'q', 'Q', 3:
				return

			case 'n', 'N':
				forceNY = !forceNY
				render(time.Now(), forceNY, palIdx, frame)

			case 'c', 'C':
				palIdx = (palIdx + 1) % len(palettes)
				render(time.Now(), forceNY, palIdx, frame)
			}

		case now := <-ticker.C:
			frame++
			render(now, forceNY, palIdx, frame)
		}
	}
}
