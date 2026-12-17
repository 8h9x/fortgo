package stomp

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Commands of the frames used by EOS Connect.
const (
	commandConnect    = "CONNECT"
	commandConnected  = "CONNECTED"
	commandSubscribe  = "SUBSCRIBE"
	commandMessage    = "MESSAGE"
	commandError      = "ERROR"
	commandDisconnect = "DISCONNECT"
)

// heartbeat is what is sent between frames to keep the connection alive.
var heartbeat = []byte("\n")

var (
	headerEscaper   = strings.NewReplacer("\\", `\\`, "\r", `\r`, "\n", `\n`, ":", `\c`)
	headerUnescaper = strings.NewReplacer(`\\`, "\\", `\r`, "\r", `\n`, "\n", `\c`, ":")
)

// frame is a STOMP 1.2 frame, see https://stomp.github.io/stomp-specification-1.2.html.
type frame struct {
	Command string
	Headers map[string]string
	Body    []byte
}

// escapesHeaders reports whether special characters are escaped in the headers
// of a frame. The frames of the handshake are exempt for compatibility with
// STOMP 1.0.
func escapesHeaders(command string) bool {
	return command != commandConnect && command != commandConnected
}

func (f frame) encode() []byte {
	var buf bytes.Buffer
	buf.WriteString(f.Command)
	buf.WriteByte('\n')
	for _, name := range slices.Sorted(maps.Keys(f.Headers)) {
		value := f.Headers[name]
		if escapesHeaders(f.Command) {
			name, value = headerEscaper.Replace(name), headerEscaper.Replace(value)
		}
		buf.WriteString(name)
		buf.WriteByte(':')
		buf.WriteString(value)
		buf.WriteByte('\n')
	}
	if _, hasLen := f.Headers["content-length"]; !hasLen && bytes.IndexByte(f.Body, 0) >= 0 {
		buf.WriteString("content-length:")
		buf.WriteString(strconv.Itoa(len(f.Body)))
		buf.WriteByte('\n')
	}
	buf.WriteByte('\n')
	buf.Write(f.Body)
	buf.WriteByte(0)
	return buf.Bytes()
}

// decodeFrames decodes a WebSocket message. It contains any number of frames,
// and none if it is a heartbeat.
func decodeFrames(data []byte) ([]frame, error) {
	var frames []frame
	for {
		data = bytes.TrimLeft(data, "\r\n")
		if len(data) == 0 {
			return frames, nil
		}
		f, rest, err := decodeFrame(data)
		if err != nil {
			return frames, err
		}
		frames = append(frames, f)
		data = rest
	}
}

func decodeFrame(data []byte) (f frame, rest []byte, err error) {
	line, data, ok := cutLine(data)
	if !ok {
		return frame{}, nil, errors.New("incomplete STOMP frame")
	}
	f = frame{Command: line, Headers: make(map[string]string)}

	for {
		line, data, ok = cutLine(data)
		if !ok {
			return frame{}, nil, errors.New("incomplete STOMP frame")
		}
		if line == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			return frame{}, nil, fmt.Errorf("malformed STOMP header in %s frame", f.Command)
		}
		if escapesHeaders(f.Command) {
			name, value = headerUnescaper.Replace(name), headerUnescaper.Replace(value)
		}
		// If a header is repeated the first one is to be used.
		if _, exists := f.Headers[name]; !exists {
			f.Headers[name] = value
		}
	}

	contentLength, ok := f.Headers["content-length"]
	if !ok {
		f.Body, rest, ok = bytes.Cut(data, []byte{0})
		if !ok {
			return frame{}, nil, errors.New("incomplete STOMP frame")
		}
		return f, rest, nil
	}
	length, err := strconv.Atoi(contentLength)
	if err != nil || length < 0 || length >= len(data) || data[length] != 0 {
		return frame{}, nil, fmt.Errorf("invalid STOMP content-length %q", contentLength)
	}
	f.Body = data[:length]
	return f, data[length+1:], nil
}

func cutLine(data []byte) (line string, rest []byte, ok bool) {
	before, rest, ok := bytes.Cut(data, []byte{'\n'})
	return string(bytes.TrimSuffix(before, []byte{'\r'})), rest, ok
}
