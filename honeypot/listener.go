package honeypot

import (
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

// PrintableText returns the string with non-printable characters removed or escaped
func PrintableText(data []byte) string {
	res := make([]byte, 0, len(data))
	for _, b := range data {
		if b >= 32 && b <= 126 {
			res = append(res, b)
		} else if b == '\n' || b == '\r' || b == '\t' {
			res = append(res, b)
		} else {
			res = append(res, '.')
		}
	}
	return string(res)
}

func StartListener(port int, timeout time.Duration, logger *Logger) {
	addr := fmt.Sprintf(":%d", port)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("Failed to start listener on port %d: %v", port, err)
		return
	}
	defer l.Close()
	log.Printf("Listening on port %d...", port)

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("Accept error on port %d: %v", port, err)
			continue
		}
		go handleConnection(conn, port, timeout, logger)
	}
}

func handleConnection(conn net.Conn, localPort int, timeout time.Duration, logger *Logger) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().(*net.TCPAddr)
	remoteIP := remoteAddr.IP.String()
	remotePort := remoteAddr.Port

	event := Event{
		Timestamp:  time.Now(),
		RemoteIP:   remoteIP,
		RemotePort: remotePort,
		LocalPort:  localPort,
	}

	// Try checking process for local IPs
	if remoteIP == "127.0.0.1" || remoteIP == "::1" || remoteIP == "127.0.0.53" {
		procName, procID, err := GetProcessForPort(remotePort, remoteIP)
		if err == nil {
			event.ProcessName = procName
			event.ProcessID = procID
		}
	}

	// Read payload
	conn.SetReadDeadline(time.Now().Add(timeout))
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	
	if n > 0 {
		payload := buf[:n]
		event.PayloadHex = hex.EncodeToString(payload)
		event.PayloadText = PrintableText(payload)
	}

	if err != nil && err != io.EOF {
		// Ignore timeout error if it occurs after not receiving data
	}

	// Log event
	if err := logger.LogEvent(event); err != nil {
		log.Printf("Log error: %v", err)
	}
}
