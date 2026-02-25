package logger

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

type PrettyHandler struct {
	output *os.File
}

func (h *PrettyHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *PrettyHandler) Handle(ctx context.Context, r slog.Record) error {
	var levelColor string
	switch r.Level {
	case slog.LevelDebug:
		levelColor = colorPurple
	case slog.LevelInfo:
		levelColor = colorGreen
	case slog.LevelWarn:
		levelColor = colorYellow
	case slog.LevelError:
		levelColor = colorRed
	default:
		levelColor = colorReset
	}

	timestamp := r.Time.Format("15:04:05.000")
	level := fmt.Sprintf("%-5s", r.Level.String())
	msg := r.Message

	attrs := make([]string, 0)
	r.Attrs(func(a slog.Attr) bool {
		if a.Key != "" {
			attrs = append(attrs, fmt.Sprintf("%s=%v", a.Key, a.Value.Any()))
		}
		return true
	})

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s%s%s ", colorGray, timestamp, colorReset))
	sb.WriteString(fmt.Sprintf("%s%s%s ", levelColor, level, colorReset))
	sb.WriteString(fmt.Sprintf("\033[1m%s\033[0m", msg))

	if len(attrs) > 0 {
		sb.WriteString(fmt.Sprintf(" %s%s%s", colorCyan, strings.Join(attrs, " "), colorReset))
	}
	sb.WriteString("\n")

	_, err := h.output.WriteString(sb.String())
	return err
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &PrettyHandler{output: h.output}
}

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	return &PrettyHandler{output: h.output}
}

type Config struct {
	Level     string
	AddSource bool
	JSON      bool
	FilePath  string
	Pretty    bool
}

type FileLogger struct {
	*slog.Logger
	file *os.File
}

func (l *FileLogger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func New(cfg Config) (*FileLogger, error) {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: cfg.AddSource,
	}

	var file *os.File
	var fileHandler slog.Handler

	if cfg.FilePath != "" {
		dir := filepath.Dir(cfg.FilePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}

		var err error
		file, err = os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, err
		}

		if cfg.JSON {
			fileHandler = slog.NewJSONHandler(file, opts)
		} else {
			fileHandler = slog.NewTextHandler(file, opts)
		}
	}

	var consoleHandler slog.Handler
	if cfg.Pretty {
		consoleHandler = &PrettyHandler{output: os.Stdout}
	} else {
		if cfg.JSON {
			consoleHandler = slog.NewJSONHandler(os.Stdout, opts)
		} else {
			consoleHandler = slog.NewTextHandler(os.Stdout, opts)
		}
	}

	var finalHandler slog.Handler
	if fileHandler != nil {
		finalHandler = &multiHandler{handlers: []slog.Handler{fileHandler, consoleHandler}}
	} else {
		finalHandler = consoleHandler
	}

	return &FileLogger{
		Logger: slog.New(finalHandler),
		file:   file,
	}, nil
}

type multiHandler struct {
	handlers []slog.Handler
}

func (h *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, r.Level) {
			if err := handler.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithAttrs(attrs)
	}
	return &multiHandler{handlers: newHandlers}
}

func (h *multiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithGroup(name)
	}
	return &multiHandler{handlers: newHandlers}
}

func Middleware(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			requestLog := log.With(
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("ip", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
			)

			ctx := context.WithValue(r.Context(), "logger", requestLog)
			r = r.WithContext(ctx)

			requestLog.Info("request started")

			ww := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(ww, r)

			duration := time.Since(start)

			requestLog.Info("←",
				slog.Int("status", ww.statusCode),
				slog.Duration("t", duration),
			)
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value("logger").(*slog.Logger); ok {
		return logger
	}
	return slog.Default()
}