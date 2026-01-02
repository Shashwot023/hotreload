package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Shashwot023/hotreload"
)

func main() {
	filePath := "./test.txt"

	fmt.Println("🚀 Starting hotreload test...")
	fmt.Printf("📁 Watching: %s\n", filePath)
	fmt.Println("📝 Edit test.txt to see changes detected")
	fmt.Println("⌨️  Press Ctrl+C to stop\n")

	watcher, err := hotreload.New(
		filePath,
		onFileChange,
		hotreload.WithDebug(false),
		hotreload.WithDebounceDelay(200*time.Millisecond),
	)
	if err != nil {
		log. Fatalf("❌ Failed to create watcher: %v", err)
	}

	if err := watcher.Start(); err != nil {
		log. Fatalf("❌ Failed to start watcher: %v", err)
	}
	defer watcher.Stop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n👋 Shutting down...")
}

func onFileChange(oldContent, newContent string) error {
	fmt.Println("🔥 FILE CHANGED!")
	
	if oldContent == "" {
		fmt.Println("📄 Initial content:")
	} else {
		fmt.Println("📄 Old content:")
		fmt.Printf("   %q\n", oldContent)
		fmt.Println()
		fmt.Println("📄 New content:")
	}
	
	fmt. Printf("   %q\n", newContent)
	
	return nil
}
