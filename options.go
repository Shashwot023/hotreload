package hotreload

import (
	"log"
	"time"
)

type Options struct {
	// DebouceDelay is how long to wait after an event before checking the file
	// This prevents processing incomplete writes
	DebounceDelay time.Duration

	// RecreateTime is max time to wait for file to recreation
	RecreateTimeout time.Duration

	//ContinueOnError if true, keeps watching even if callback fails
	ContinueOnError bool

	// debug enebles varbos logging
	Debug bool

	// Logger for output
	Logger Logger
}

// logger interface allows custom logging
type Logger interface {
	Printf(format string, v ...interface{})
}

// Option is a function that modifies Options
type Option func(*Options)

// default options returns defaults
func defaultOptions() Options {
	return Options{
		DebounceDelay:   100 * time.Millisecond, // Wait 100ms after event
		RecreateTimeout: 5 * time.Second,        // Wait 5s for vim recreation
		ContinueOnError: true,                   // Keep watching on errors
		Debug:           false,                  // No debug logs by default
		Logger:          log.Default(),          // Use standard logger
	}
}

// WithDebounceDelay sets how long to wait after an event
func WithDebounceDelay(d time.Duration) Option {
	return func(o *Options) {
		o.DebounceDelay = d
	}
}

// WithRecreateTimeout sets max wait time for file recreation
func WithRecreateTimeout(d time.Duration) Option {
	return func(o *Options) {
		o.RecreateTimeout = d
	}
}

// With ContinueError sets whether to keep watching after callback errors
func WithContinueOnError(continueOnError bool) Option {
	return func(o *Options) {
		o.ContinueOnError = continueOnError
	}
}

// WithDebug enables or disables debug logging
func WithDebug(debug bool) Option {
	return func(o *Options) {
		o.Debug = debug
	}
}

// WithLogger sets a custom logger
func WithLogger(logger Logger) Option {
	return func(o *Options) {
		o.Logger = logger
	}
}
