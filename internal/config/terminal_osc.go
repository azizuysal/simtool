package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// QueryTerminalBackgroundColor queries the terminal's background color using OSC 11
func QueryTerminalBackgroundColor() (string, error) {
	// Check if stdin is a terminal
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("not running in a terminal")
	}

	// Save current terminal state
	oldState, err := term.GetState(int(os.Stdin.Fd()))
	if err != nil {
		return "", fmt.Errorf("getting terminal state: %w", err)
	}

	// Ensure we restore terminal on exit
	defer func() {
		_ = term.Restore(int(os.Stdin.Fd()), oldState)
	}()

	// Enter raw mode
	_, err = term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return "", fmt.Errorf("entering raw mode: %w", err)
	}

	// Send OSC 11 query with ST terminator (ESC\)
	_, _ = fmt.Fprintf(os.Stdout, "\033]11;?\033\\")
	_ = os.Stdout.Sync()

	response, err := readOSC11Response(int(os.Stdin.Fd()), 200*time.Millisecond)
	if err != nil {
		return "", err
	}
	_ = term.Restore(int(os.Stdin.Fd()), oldState)
	return parseOSC11Response(string(response)), nil
}

// readOSC11Response reads up to 256 bytes from fd using poll so timeouts never
// leave a blocked goroutine holding stdin.
func readOSC11Response(fd int, timeout time.Duration) ([]byte, error) {
	const maxBytes = 256
	deadline := time.Now().Add(timeout)
	var out []byte
	buf := make([]byte, maxBytes)
	pollFds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}

	for len(out) < maxBytes {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if len(out) > 0 {
				return out, nil
			}
			return nil, fmt.Errorf("timeout waiting for response")
		}
		waitMS := int((remaining + time.Millisecond - 1) / time.Millisecond)
		n, err := unix.Poll(pollFds, waitMS)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return nil, err
		}
		if n == 0 {
			if len(out) > 0 {
				return out, nil
			}
			return nil, fmt.Errorf("timeout waiting for response")
		}
		readN, err := unix.Read(fd, buf[:maxBytes-len(out)])
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return nil, err
		}
		if readN == 0 {
			if len(out) == 0 {
				return nil, fmt.Errorf("unexpected EOF waiting for response")
			}
			return out, nil
		}
		out = append(out, buf[:readN]...)
		if bytes.IndexByte(out, '\x07') >= 0 || bytes.Contains(out, []byte("\x1b\\")) {
			return out, nil
		}
	}
	return out, nil
}

// parseOSC11Response parses the OSC 11 response
// Format: ESC]11;rgb:RRRR/GGGG/BBBB ESC\ or BEL
func parseOSC11Response(response string) string {
	// Look for rgb: pattern
	start := strings.Index(response, "rgb:")
	if start == -1 {
		return ""
	}

	// Find the end (ESC\ or BEL)
	end := len(response)
	for i := start; i < len(response); i++ {
		if response[i] == '\033' || response[i] == '\007' {
			end = i
			break
		}
	}

	return response[start:end]
}

// IsColorDark determines if an RGB color string is dark
func IsColorDark(colorStr string) bool {
	// Parse "rgb:RRRR/GGGG/BBBB" format
	if !strings.HasPrefix(colorStr, "rgb:") {
		return true // Default to dark if we can't parse
	}

	parts := strings.Split(strings.TrimPrefix(colorStr, "rgb:"), "/")
	if len(parts) != 3 {
		return true
	}

	// Parse hex values (often 16-bit per channel)
	var r, g, b uint64
	_, _ = fmt.Sscanf(parts[0], "%x", &r)
	_, _ = fmt.Sscanf(parts[1], "%x", &g)
	_, _ = fmt.Sscanf(parts[2], "%x", &b)

	// Normalize to 0-255 range
	// Terminal colors can be 8-bit (FF) or 16-bit (FFFF)
	if r > 255 {
		r >>= 8
	}
	if g > 255 {
		g >>= 8
	}
	if b > 255 {
		b >>= 8
	}

	// Calculate perceived brightness using ITU-R BT.709 formula
	brightness := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255.0

	// Consider dark if brightness is less than 0.5
	return brightness < 0.5
}
