package tui

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var origTerm syscall.Termios

func EnableRawMode() error {
	var term syscall.Termios
	if _, _, err := syscall.Syscall6(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&term)), 0, 0, 0); err != 0 {
		return err
	}
	origTerm = term
	term.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	term.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	term.Cc[syscall.VMIN] = 0
	term.Cc[syscall.VTIME] = 1
	if _, _, err := syscall.Syscall6(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TCSETS, uintptr(unsafe.Pointer(&term)), 0, 0, 0); err != 0 {
		return syscall.Errno(err)
	}
	return nil
}

func DisableRawMode() {
	syscall.Syscall6(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TCSETS, uintptr(unsafe.Pointer(&origTerm)), 0, 0, 0)
}

func GetTermSize() (width, height int) {
	var ws struct {
		Row, Col, Xpix, Ypix uint16
	}
	if _, _, err := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws))); err != 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}

func ClearScreen() { fmt.Print("\033[2J\033[H") }

func MoveTo(row, col int) { fmt.Printf("\033[%d;%dH", row, col) }

func ShowCursor()  { fmt.Print("\033[?25h") }
func HideCursor()  { fmt.Print("\033[?25l") }

func SetFG(color int) string    { return fmt.Sprintf("\033[38;5;%dm", color) }
func SetBG(color int) string    { return fmt.Sprintf("\033[48;5;%dm", color) }
func SetBold() string           { return "\033[1m" }
func SetDim() string            { return "\033[2m" }
func ResetStyle() string        { return "\033[0m" }

func ReadKey() (string, bool) {
	buf := make([]byte, 8)
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 {
		return "", false
	}

	if n >= 1 && buf[0] == 27 && n < 3 {
		deadline := time.Now().Add(30 * time.Millisecond)
		for n < 3 && time.Now().Before(deadline) {
			m, er := os.Stdin.Read(buf[n:])
			if er != nil {
				break
			}
			if m > 0 {
				n += m
			}
		}
	}

	if n >= 3 && buf[0] == 27 && buf[1] == 91 {
		switch buf[2] {
		case 65:
			return "up", true
		case 66:
			return "down", true
		case 67:
			return "right", true
		case 68:
			return "left", true
		case 53:
			return "pageup", true
		case 54:
			return "pagedown", true
		case 72:
			return "home", true
		case 70:
			return "end", true
		}
	}

	if buf[0] == 27 {
		return "escape", true
	}

	switch buf[0] {
	case 3:
		return "ctrl+c", true
	case 13:
		return "enter", true
	case 127, 8:
		return "backspace", true
	case 9:
		return "tab", true
	default:
		return string(buf[:1]), true
	}
}

func ReadLine(prompt string) (string, bool) {
	fmt.Print(prompt)
	var line []byte
	for {
		buf := make([]byte, 1)
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return "", false
		}
		switch buf[0] {
		case 13, 10:
			fmt.Println()
			return string(line), true
		case 3:
			fmt.Println()
			return "", false
		case 127, 8:
			if len(line) > 0 {
				line = line[:len(line)-1]
				fmt.Print("\b \b")
			}
		default:
			if buf[0] >= 32 {
				line = append(line, buf[0])
				fmt.Print(string(buf[0]))
			}
		}
	}
}
