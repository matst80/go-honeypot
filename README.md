# Go Honeypot

A lightweight, simple honeypot server written in Go. It listens on configured ports and logs incoming connection attempts, capturing the client's IP, payload, and (optionally) the local process ID for local connections.

## Features

- **Multi-port listening**: Monitor multiple ports simultaneously.
- **Payload capture**: Logs the data sent by the client.
- **Process ID retrieval**: On Linux, it attempts to identify the PID of the process making the connection if it's originating from the local machine.
- **Configurable**: Easily adjust ports and timeouts via a JSON configuration file.

## Prerequisites

- Go 1.16 or higher (if building from source)
- `sudo` privileges (required to bind to privileged ports like 22, 80, 443)

## Installation

```bash
git clone https://github.com/matst80/go-honeypot.git
cd go-honeypot
go build -o go-honeypot .
```

## Configuration

Edit `config.json` to specify which ports to monitor and where to log the results.

```json
{
  "ports": [22, 80, 443, 8080],
  "log_file": "honeypot.log",
  "read_timeout_secs": 5
}
```

## Usage

Run the honeypot with `sudo` (to listen on privileged ports):

```bash
sudo ./go-honeypot
```

The server will start listening on the specified ports and log all interactions to the configured log file.

## Example Log Output

```text
2026/04/06 13:00:27 [PORT 80] Connection from 127.0.0.1:45678 (Local PID: 12345) - Data: GET / HTTP/1.1\r\nHost: localhost\r\n...
```

## License

MIT
