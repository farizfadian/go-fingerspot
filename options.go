package fingerspot

import "time"

const (
	DefaultPort    = 80
	DefaultKey     = "0"
	DefaultTimeout = 10 * time.Second
)

// Logger defines the interface for logging.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// Options holds configuration for a device connection.
type Options struct {
	Port    int
	Key     string
	Timeout time.Duration
	Logger  Logger
}

// Option is a function that configures Options.
type Option func(*Options)

// WithPort sets the device port (default: 80).
func WithPort(port int) Option {
	return func(o *Options) {
		o.Port = port
	}
}

// WithKey sets the communication key (default: "0").
func WithKey(key string) Option {
	return func(o *Options) {
		o.Key = key
	}
}

// WithTimeout sets the HTTP request timeout (default: 10s).
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.Timeout = timeout
	}
}

// WithLogger sets a logger for debug output.
func WithLogger(logger Logger) Option {
	return func(o *Options) {
		o.Logger = logger
	}
}

func defaultOptions() Options {
	return Options{
		Port:    DefaultPort,
		Key:     DefaultKey,
		Timeout: DefaultTimeout,
		Logger:  &nopLogger{},
	}
}

// nopLogger is a no-op implementation of Logger.
type nopLogger struct{}

func (l *nopLogger) Debug(msg string, args ...any) {}
func (l *nopLogger) Info(msg string, args ...any)  {}
func (l *nopLogger) Warn(msg string, args ...any)  {}
func (l *nopLogger) Error(msg string, args ...any) {}
