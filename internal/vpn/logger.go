package vpn

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	maxLogSize  = 1024 * 1024 // 1 MB
	maxLogFiles = 3
	logFileName = "vpnmanager.log"
)

type Logger struct {
	mu       sync.Mutex
	file     *os.File
	filePath string
	logDir   string
	size     int64
}

func NewLogger() (*Logger, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	logDir := filepath.Join(configDir, "vpnmanager", "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return nil, err
	}

	l := &Logger{
		logDir:   logDir,
		filePath: filepath.Join(logDir, logFileName),
	}

	if err := l.openFile(); err != nil {
		return nil, err
	}

	return l, nil
}

func (l *Logger) openFile() error {
	f, err := os.OpenFile(l.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}

	l.file = f
	l.size = info.Size()
	return nil
}

func (l *Logger) rotate() error {
	if l.file != nil {
		l.file.Close()
	}

	// Delete oldest log if we have too many
	for i := maxLogFiles - 1; i >= 1; i-- {
		oldPath := filepath.Join(l.logDir, fmt.Sprintf("%s.%d", logFileName, i))
		newPath := filepath.Join(l.logDir, fmt.Sprintf("%s.%d", logFileName, i+1))
		if i == maxLogFiles-1 {
			os.Remove(oldPath)
		} else {
			os.Rename(oldPath, newPath)
		}
	}

	// Rename current log
	if _, err := os.Stat(l.filePath); err == nil {
		os.Rename(l.filePath, filepath.Join(l.logDir, fmt.Sprintf("%s.1", logFileName)))
	}

	return l.openFile()
}

func (l *Logger) Log(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("[%s] %s\n", timestamp, msg)

	n, err := l.file.WriteString(line)
	if err != nil {
		return
	}

	l.size += int64(n)

	if l.size >= maxLogSize {
		l.rotate()
	}
}

func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func (l *Logger) GetLogPath() string {
	return l.filePath
}
