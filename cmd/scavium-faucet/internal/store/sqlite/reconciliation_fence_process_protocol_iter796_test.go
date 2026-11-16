package sqlite

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// Protocol regressions are independent of SQLite and exercise the same
// bounded marker reader used for real cross-process ownership tests.
func TestFence796MarkerAfterVerboseHeader(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("=== RUN   TestHelper\nFENCE795_READY:42\n"))
	value, err := readFence795MarkerWithTimeout(reader, "FENCE795_READY:", time.Second)
	if err != nil || value != "42" {
		t.Fatalf("value=%q err=%v", value, err)
	}
}

func TestFence796MarkerMissingFailsClosed(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("=== RUN   TestHelper\n--- FAIL: TestHelper\n"))
	if _, err := readFence795MarkerWithTimeout(reader, "FENCE795_READY:", time.Second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF for child exiting before handshake, got %v", err)
	}
}

func TestFence796MarkerTimeoutBounded(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	started := time.Now()
	if _, err := readFence795MarkerWithTimeout(bufio.NewReader(reader), "FENCE795_READY:", 25*time.Millisecond); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected bounded timeout, got %v", err)
	}
	if time.Since(started) > time.Second {
		t.Fatal("handshake timeout exceeded safety budget")
	}
}

func TestFence796MarkerTooManyLines(t *testing.T) {
	input := strings.Repeat("unrelated line\n", 13) + "FENCE795_READY:1\n"
	if _, err := readFence795MarkerWithTimeout(bufio.NewReader(strings.NewReader(input)), "FENCE795_READY:", time.Second); err == nil {
		t.Fatal("accepted marker after protocol line limit")
	}
}
