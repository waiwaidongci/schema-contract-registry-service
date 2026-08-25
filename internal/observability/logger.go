package observability

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

type Logger struct{ base *log.Logger }

func NewLogger() *Logger                                 { return &Logger{base: log.New(os.Stdout, "", 0)} }
func (l *Logger) Info(msg string, fields map[string]any) { l.write("info", msg, fields) }
func (l *Logger) Error(msg string, err error, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["error"] = err.Error()
	l.write("error", msg, fields)
}
func (l *Logger) write(level, msg string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["level"] = level
	fields["message"] = msg
	fields["time"] = time.Now().UTC().Format(time.RFC3339Nano)
	b, _ := json.Marshal(fields)
	l.base.Print(string(b))
}
