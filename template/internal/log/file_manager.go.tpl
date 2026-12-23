package log

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FileManager struct {
	mu             sync.Mutex
	currentFile    *os.File
	logPath        string
	nextSwitchTime time.Time
}

func NewFileManager(logPath string) *FileManager {
	fm := &FileManager{
		logPath: logPath,
	}
	fm.rotate()
	return fm
}

func (l *FileManager) Write(p []byte) (n int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if time.Now().After(l.nextSwitchTime) {
		l.rotate()
	}
	if l.currentFile == nil {
		return 0, fmt.Errorf("log file is not open")
	}

	return l.currentFile.Write(p)
}

func (l *FileManager) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.currentFile == nil {
		return nil
	}
	err := l.currentFile.Close()
	l.currentFile = nil
	return err
}

func (l *FileManager) rotate() {
	if l.currentFile != nil {
		_ = l.currentFile.Close()
		l.currentFile = nil
	}

	now := time.Now()
	l.nextSwitchTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(24 * time.Hour)

	if dir := filepath.Dir(l.logPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("failed to create log directory: %v", err)
		}
	}

	logPath := fmt.Sprintf("%s.%s", l.logPath, now.Format("2006-01-02"))
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("failed to open log file: %v", err)
	}

	l.currentFile = f
}
