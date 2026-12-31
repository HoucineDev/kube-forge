package terminal

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The sample handshake from RFC 6455 section 1.3.
func TestComputeAcceptMatchesRFC6455Example(t *testing.T) {
	got := computeAccept("dGhlIHNhbXBsZSBub25jZQ==")
	if want := "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="; got != want {
		t.Fatalf("computeAccept = %q, want %q", got, want)
	}
}

func TestWriteThenReadFrameRoundTrip(t *testing.T) {
	// One payload per length encoding: 7-bit, 16-bit extended and 64-bit extended.
	for _, size := range []int{0, 1, 125, 126, 65535, 65536} {
		payload := bytes.Repeat([]byte{0xAB}, size)
		var buf bytes.Buffer
		if err := writeFrame(&buf, 0x2, payload); err != nil {
			t.Fatalf("size %d: writeFrame: %v", size, err)
		}
		opcode, got, err := readFrame(bufio.NewReader(&buf))
		if err != nil {
			t.Fatalf("size %d: readFrame: %v", size, err)
		}
		if opcode != 0x2 {
			t.Errorf("size %d: opcode = %#x, want 0x2", size, opcode)
		}
		if !bytes.Equal(got, payload) {
			t.Errorf("size %d: payload mismatch (got %d bytes)", size, len(got))
		}
	}
}

func TestWriteFrameSetsFinBitAndNeverMasks(t *testing.T) {
	var buf bytes.Buffer
	if err := writeFrame(&buf, 0x1, []byte("hi")); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if b[0] != 0x81 {
		t.Errorf("first byte = %#x, want 0x81 (FIN + text)", b[0])
	}
	if b[1]&0x80 != 0 {
		t.Error("server frames must not be masked")
	}
}

// Browsers always mask client frames; readFrame must undo the mask.
func TestReadFrameUnmasksClientFrame(t *testing.T) {
	mask := [4]byte{0x11, 0x22, 0x33, 0x44}
	plain := []byte("kubectl get pods")
	frame := []byte{0x81, 0x80 | byte(len(plain))}
	frame = append(frame, mask[:]...)
	for i, c := range plain {
		frame = append(frame, c^mask[i%4])
	}
	opcode, got, err := readFrame(bufio.NewReader(bytes.NewReader(frame)))
	if err != nil {
		t.Fatal(err)
	}
	if opcode != 0x1 || string(got) != string(plain) {
		t.Fatalf("got opcode %#x payload %q", opcode, got)
	}
}

func TestReadFrameRejectsOversizedFrame(t *testing.T) {
	hdr := []byte{0x82, 127}
	ext := make([]byte, 8)
	binary.BigEndian.PutUint64(ext, (1<<20)+1)
	_, _, err := readFrame(bufio.NewReader(bytes.NewReader(append(hdr, ext...))))
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v, want frame too large", err)
	}
}

func TestReadFrameReportsTruncatedInput(t *testing.T) {
	cases := map[string][]byte{
		"empty":             {},
		"header only":       {0x81},
		"missing ext len":   {0x81, 126, 0x00},
		"missing mask":      {0x81, 0x82, 0x01},
		"short payload":     {0x81, 0x05, 'a', 'b'},
		"short masked body": {0x81, 0x83, 1, 2, 3, 4, 'a'},
	}
	for name, in := range cases {
		if _, _, err := readFrame(bufio.NewReader(bytes.NewReader(in))); err == nil {
			t.Errorf("%s: expected an error", name)
		} else if err != io.EOF && err != io.ErrUnexpectedEOF {
			t.Errorf("%s: err = %v, want EOF/ErrUnexpectedEOF", name, err)
		}
	}
}

func TestHandlerRejectsBeforeUpgrade(t *testing.T) {
	cases := []struct {
		name    string
		allowed func() bool
		headers map[string]string
		want    int
	}{
		{"locked session", func() bool { return false }, map[string]string{"Upgrade": "websocket", "Sec-WebSocket-Key": "x"}, http.StatusForbidden},
		{"not a websocket request", nil, nil, http.StatusBadRequest},
		{"missing key", func() bool { return true }, map[string]string{"Upgrade": "websocket"}, http.StatusBadRequest},
		// httptest.ResponseRecorder cannot be hijacked, so a valid request stops here.
		{"no hijack support", nil, map[string]string{"Upgrade": "WebSocket", "Sec-WebSocket-Key": "x"}, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		Handler([]string{"true"}, "", tc.allowed).ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.name, rec.Code, tc.want)
		}
	}
}
