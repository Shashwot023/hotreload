package hotreload

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"time"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// Watcher monitors a file and executes a callback when it changes
type Watcher struct {
	filePath string              // Path to file we're watching
	callback CallbackFunc         // Function to call on change
	options  Options              // Configuration (we'll define this next)
	
	// Internal state
	watcher  *fsnotify.Watcher   // The fsnotify watcher
	lastHash string               // SHA256 of last seen content
	stopChan chan struct{}        // Channel to signal stop
}

// CallbackFunc is the function signature users must provide
// oldContent:  previous file content (empty string on first run)
// newContent: current file content
// Returns: error if callback fails
type CallbackFunc func(oldContent, newContent string) error

// New creates a new watcher for the given file
// filePath: path to file to watch
// callback: function to call when file changees
// opts: optional configuration 
func New(filePath string, callback CallbackFunc, opts ...Option) (*Watcher, error) {
	// apply default options first
	options := defaultOptions()

	// then provide user provided options (overrides default)
	for _, opt := range opts {
		opt(&options)
	}

	// validate file exists
	if _, err := os.Stat(filePath); err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	// validate callback provided
	if callback == nil {
		return nil, fmt.Errorf("callback is required")
	}

	// read initial file hash
	initialHash, err := fileHash(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// create the watcher
	w := &Watcher{
		filePath: filePath,
		callback: callback,
		options: options,
		lastHash: initialHash,
		stopChan: make(chan struct{}),
	}
	return w, nil
}

// Start begins watching the file
// return error if watcher can't be created
// runs in background gorutine
func (w *Watcher) Start() error {
	var err error

	// create fsnotify watcher
	w.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}

	// watch the parent directory (not the file directly)
	// this handles atomic replacement made by some text editors
	dir := filepath.Dir(w.filePath)
	if err := w.watcher.Add(dir); err != nil {
		return fmt.Errorf("failed to watch directory: %w", err)
	}

	w.log("Watching file: %s", w.filePath)

	// start watching in background
	go w.watch()

	return nil
}

// stop the watcher
func (w *Watcher) Stop() {
	close(w.stopChan) // signal goroutine to stop 

	if w.watcher != nil {
		w.watcher.Close()
	}
	w.log("Watcher stopped")
}

// watch is the main event loop (runs in gorutine)
func (w *Watcher) watch () {
	fileName := filepath.Base(w.filePath)
	var lastContent string

	for {
		select {
		case <- w.stopChan:
			// stop signal recived
			return

		case event, ok := <- w.watcher.Events:
			if !ok {
				// channel closed
				return
			}

			eventFileName := filepath.Base(event.Name)
			if eventFileName != fileName  {
				continue
			}

			w.logDebug("Event %s on %s", event.Op.String(), event.Name)

			// handle file deletion/recreation
			if event.Op&(fsnotify.Remove | fsnotify.Rename) != 0 {
				w.logDebug("File removed/renamed")
				time.Sleep(w.options.DebounceDelay)

				if !fileExists(w.filePath) {
					w.logDebug("Waiting for file recreation...")
					if ! waitForFile(w.filePath, w.options.RecreateTimeout) {
						w.log("File not recreated after %v", w.options.RecreateTimeout)
						continue
					}
					w.logDebug("File recreated")
				}
			}

			// wait for file write to complete
			time.Sleep(w.options.DebounceDelay)

			// Compute current file hash
			currentHash, err := fileHash(w.filePath)
			if err != nil {
				w.log("Failed to read file: %v", err)
				continue
			}

			// check if content actually changed
			if currentHash == w.lastHash {
				w.logDebug("Event but no content change (hash: %s)", currentHash[:8])
				continue
			}

			// content changed
			w.log("File content changed")

			// read new content
			newContent, err := readFile(w.filePath)
			if err != nil {
				w.log("Failed to read file content: %v", err)
				continue
			}

			// execute user's callback
			if err := w.callback(lastContent, newContent); err != nil {
				w.log("Callback failed: %v", err)
				if !w.options.ContinueOnError {
					continue
				}
			}

			// Update state
			w.lastHash = currentHash
			lastContent = newContent

			w.log("callback executed successfully")

			w.logDebug("Event: %s on %s", event.Op.String(), event.Name)

		case err, ok := <- w.watcher.Errors:
			if !ok {
				return
			}
			w.log("Watcher error: %v", err)
		}
	}
}

// log output a message using the configured logger
func (w *Watcher) log(format string, args ...interface{}) {
	if w.options.Logger != nil {
		w.options.Logger.Printf(format, args...)
	}
}

// logDebug output debug messages only if Debug is enabled
func (w *Watcher) logDebug(format string, args ...interface{}) {
	if w.options.Debug {
		w.log(format, args...)
	}
}

func fileHash(path string) (string, error) {
	data ,err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// check if file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// waitForFile polls until file exists or timeout
func waitForFile(path string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(50*time.Millisecond)
	defer ticker.Stop()

	for time.Now().Before(deadline) {
		if fileExists(path) {
			return true
		}
		<-ticker.C
	}
	return false
}

// readFile reads entire file as string
func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
