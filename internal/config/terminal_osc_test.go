package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseOSC11Response(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "rgb with ST terminator",
			in:   "\x1b]11;rgb:ffff/ffff/ffff\x1b\\",
			want: "rgb:ffff/ffff/ffff",
		},
		{
			name: "rgb with BEL terminator",
			in:   "\x1b]11;rgb:1a1b/2a2b/3a3b\x07",
			want: "rgb:1a1b/2a2b/3a3b",
		},
		{
			name: "rgb without terminator consumes to end",
			in:   "leading-junk\x1b]11;rgb:00/00/00",
			want: "rgb:00/00/00",
		},
		{
			name: "no rgb marker returns empty",
			in:   "some unrelated terminal output",
			want: "",
		},
		{
			name: "empty input",
			in:   "",
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := parseOSC11Response(c.in); got != c.want {
				t.Errorf("parseOSC11Response(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestIsColorDark_8BitChannels(t *testing.T) {
	// theme_test.go exercises the common 16-bit-per-channel path.
	// These cases cover the 8-bit channel normalization branch —
	// IsColorDark shifts only when a channel exceeds 255.
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"pure black 8-bit", "rgb:00/00/00", true},
		{"pure white 8-bit", "rgb:ff/ff/ff", false},
		{"dark red 8-bit", "rgb:40/00/00", true},
		{"bright yellow 8-bit", "rgb:ff/ff/00", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsColorDark(c.in); got != c.want {
				t.Errorf("IsColorDark(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestIsColorDark_WrongChannelCount(t *testing.T) {
	// Not three slash-separated channels → the implementation defaults
	// to "dark" for safety on ambiguous input.
	if !IsColorDark("rgb:ff/ff") {
		t.Error("IsColorDark on 2-channel input returned false, want true (safe default)")
	}
}

func TestReadOSC11Response_Pipe(t *testing.T) {
	t.Run("reads until ST terminator", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()
		want := "\x1b]11;rgb:1111/2222/3333\x1b\\"
		if _, err := w.WriteString(want); err != nil {
			t.Fatal(err)
		}
		got, err := readOSC11Response(int(r.Fd()), 200*time.Millisecond)
		if err != nil {
			t.Fatalf("readOSC11Response error = %v", err)
		}
		if string(got) != want {
			t.Fatalf("got %q, want %q", string(got), want)
		}
	})

	t.Run("reads until BEL terminator", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()
		want := "\x1b]11;rgb:aaaa/bbbb/cccc\x07"
		if _, err := w.WriteString(want); err != nil {
			t.Fatal(err)
		}
		got, err := readOSC11Response(int(r.Fd()), 200*time.Millisecond)
		if err != nil {
			t.Fatalf("readOSC11Response error = %v", err)
		}
		if string(got) != want {
			t.Fatalf("got %q, want %q", string(got), want)
		}
	})

	t.Run("times out without blocking", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()
		_, err = readOSC11Response(int(r.Fd()), 20*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "timeout") {
			t.Fatalf("expected timeout error, got %v", err)
		}
	})

	t.Run("caps response at 256 bytes", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()
		if _, err := w.WriteString(strings.Repeat("x", 300)); err != nil {
			t.Fatal(err)
		}
		got, err := readOSC11Response(int(r.Fd()), 200*time.Millisecond)
		if err != nil {
			t.Fatalf("readOSC11Response error = %v", err)
		}
		if len(got) != 256 {
			t.Fatalf("got %d bytes, want 256", len(got))
		}
	})
}
