package httpserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
)

// ErrorLogger logs failed HTTP requests once, after recovery and error handling.
// error_code is the HTTP status. No headers, query parameters, or request bodies are logged.
func ErrorLogger() gin.HandlerFunc { return errorLogger(os.Stderr, time.Now) }

func errorLogger(output io.Writer, now func() time.Time) gin.HandlerFunc {
	var mu sync.Mutex
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return func(c *gin.Context) {
		writer := &errorResponseWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()
		status := writer.Status()
		if status < 400 {
			return
		}
		message := http.StatusText(status)
		var envelope struct {
			Message string `json:"message"`
		}
		if !writer.truncated && json.Unmarshal(writer.body, &envelope) == nil && envelope.Message != "" {
			message = envelope.Message
		}
		// Prefer route templates, so identifiers and user input stay out of logs.
		path := c.FullPath()
		if path == "" {
			path = "<unmatched>"
		}
		clean := func(value string) string {
			return strings.Map(func(r rune) rune {
				if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
					return ' '
				}
				return r
			}, value)
		}
		line := fmt.Sprintf("%s %s %s %d %s\n", now().In(loc).Format("02-01-2006"), clean(c.Request.Method), clean(path), status, clean(message))
		mu.Lock()
		defer mu.Unlock()
		_, _ = io.WriteString(output, "\x1b[31m"+strings.TrimSuffix(line, "\n")+"\x1b[0m\n")
	}
}

type errorResponseWriter struct {
	gin.ResponseWriter
	body      []byte
	truncated bool
}

func (w *errorResponseWriter) Write(data []byte) (int, error) {
	if w.Status() >= 400 {
		const limit = 8192
		if len(w.body)+len(data) <= limit {
			w.body = append(w.body, data...)
		} else {
			w.truncated = true
		}
	}
	return w.ResponseWriter.Write(data)
}
func (w *errorResponseWriter) WriteString(data string) (int, error) { return w.Write([]byte(data)) }
