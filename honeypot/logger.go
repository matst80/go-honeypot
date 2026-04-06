package honeypot

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

type Event struct {
	Timestamp   time.Time `json:"timestamp"`
	RemoteIP    string    `json:"remote_ip"`
	RemotePort  int       `json:"remote_port"`
	LocalPort   int       `json:"local_port"`
	ProcessName string    `json:"process_name,omitempty"`
	ProcessID   int       `json:"process_id,omitempty"`
	PayloadHex  string    `json:"payload_hex,omitempty"`
	PayloadText string    `json:"payload_text,omitempty"`
}

type Logger struct {
	file *os.File
}

func NewLogger(filename string) (*Logger, error) {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &Logger{file: f}, nil
}

func (l *Logger) LogEvent(e Event) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = l.file.Write(data)
	if err != nil {
		log.Printf("Failed to write to log: %v", err)
	}
	return err
}

func (l *Logger) Close() {
	l.file.Close()
}
