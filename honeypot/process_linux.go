package honeypot

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var ssUserRegex = regexp.MustCompile(`users:\(\("([^"]+)",pid=(\d+)`)

func GetProcessForPort(remotePort int, remoteIP string) (string, int, error) {
	cmd := exec.Command("ss", "-tanp")
	output, err := cmd.Output()
	if err != nil {
		return "", 0, fmt.Errorf("failed to run ss: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	targetLocalAddr := fmt.Sprintf("%s:%d", remoteIP, remotePort)
	targetLocalAddr6 := fmt.Sprintf("[%s]:%d", remoteIP, remotePort)
	
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		
		localAddr := fields[3] 
		if localAddr == targetLocalAddr || localAddr == targetLocalAddr6 || strings.HasSuffix(localAddr, fmt.Sprintf(":%d", remotePort)) {
			// Extract process info
			matches := ssUserRegex.FindStringSubmatch(line)
			if len(matches) >= 3 {
				pid, _ := strconv.Atoi(matches[2])
				return matches[1], pid, nil
			}
		}
	}
	return "", 0, fmt.Errorf("process not found")
}
