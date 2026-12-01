package utils

import (
	"io"
	"net/http"
	"time"
)

// idleWriter moves the write deadline of an answer on before each write.
type idleWriter struct {
	w    io.Writer
	rc   *http.ResponseController
	idle time.Duration
}

// NewIdleWriter wraps an answer that can run for hours, such as a streamed zip. The answer stops only when the browser
// takes no bytes for idle, not after a fixed time. The first deadline starts now.
func NewIdleWriter(w http.ResponseWriter, idle time.Duration) io.Writer {
	iw := idleWriter{w: w, rc: http.NewResponseController(w), idle: idle}
	iw.extend()
	return iw
}

func (iw idleWriter) Write(p []byte) (int, error) {
	iw.extend()
	return iw.w.Write(p)
}

// extend ignores the error of a writer that has no deadline, such as a test recorder.
func (iw idleWriter) extend() {
	_ = iw.rc.SetWriteDeadline(time.Now().Add(iw.idle))
}
