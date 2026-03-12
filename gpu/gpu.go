package gpu

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// GPUInfo holds the parsed GPU information
type GPUInfo struct {
	DriverVersion  string
	CUDAVersion    string
	GPUName        string
	FanSpeed       int // percentage
	Temperature    int // Celsius
	PowerUsage     int // Watts
	PowerCap       int // Watts
	MemoryUsed     int // MiB
	MemoryTotal    int // MiB
	MemoryPercent  int // percentage
	GPUUtilization int // percentage
	Processes      []ProcessInfo
	Timestamp      string
}

// ProcessInfo holds process using GPU
type ProcessInfo struct {
	PID         int
	Type        string
	ProcessName string
	MemoryUsage string
}

// CheckNvidiaSMI checks if nvidia-smi is available
func CheckNvidiaSMI() error {
	cmd := exec.Command("nvidia-smi", "-L")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	return cmd.Run()
}

// GetGPUInfo executes nvidia-smi and parses the output
func GetGPUInfo() (*GPUInfo, error) {
	cmd := exec.Command("nvidia-smi")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run nvidia-smi: %w", err)
	}

	return parseOutput(out.String())
}

func parseOutput(output string) (*GPUInfo, error) {
	info := &GPUInfo{}
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := scanner.Text()

		// Parse driver and CUDA version
		if strings.Contains(line, "NVIDIA-SMI") {
			re := regexp.MustCompile(`NVIDIA-SMI\s+([\d.]+)\s+Driver Version:\s+([\d.]+)\s+CUDA Version:\s+([\d.]+)`)
			matches := re.FindStringSubmatch(line)
			if len(matches) >= 4 {
				info.DriverVersion = matches[2]
				info.CUDAVersion = matches[3]
			}
			// Get timestamp from next line
			if scanner.Scan() {
				info.Timestamp = strings.TrimSpace(scanner.Text())
			}
		}

		// Parse GPU name - match patterns like "NVIDIA GeForce RTX 5080" or "NVIDIA RTX 4090"
		if strings.Contains(line, "NVIDIA") && (strings.Contains(line, "GeForce") || strings.Contains(line, "RTX") || strings.Contains(line, "GTX") || strings.Contains(line, "Quadro") || strings.Contains(line, "Titan")) {
			// Match "NVIDIA" followed by GPU name until multiple spaces or end
			re := regexp.MustCompile(`(NVIDIA\s+(?:GeForce\s+)?(?:RTX|GTX|Quadro|Titan)?\s*\d+\w*)`)
			matches := re.FindStringSubmatch(line)
			if len(matches) >= 2 {
				info.GPUName = strings.TrimSpace(matches[1])
			}
		}

		// Parse fan, temp, power, memory, utilization
		if strings.Contains(line, "%") && strings.Contains(line, "W") {
			// Parse Fan speed
			fanRe := regexp.MustCompile(`(\d+)%`)
			fanMatches := fanRe.FindAllStringSubmatch(line, -1)
			if len(fanMatches) >= 1 && len(fanMatches[0]) >= 2 {
				info.FanSpeed, _ = strconv.Atoi(fanMatches[0][1])
			}

			// Parse Temperature (look for C pattern)
			tempRe := regexp.MustCompile(`(\d+)C`)
			tempMatches := tempRe.FindStringSubmatch(line)
			if len(tempMatches) >= 2 {
				info.Temperature, _ = strconv.Atoi(tempMatches[1])
			}

			// Parse Power (W / W pattern)
			powerRe := regexp.MustCompile(`(\d+)W\s*/\s*(\d+)W`)
			powerMatches := powerRe.FindStringSubmatch(line)
			if len(powerMatches) >= 3 {
				info.PowerUsage, _ = strconv.Atoi(powerMatches[1])
				info.PowerCap, _ = strconv.Atoi(powerMatches[2])
			}

			// Parse Memory (MiB / MiB pattern)
			memRe := regexp.MustCompile(`(\d+)MiB\s*/\s*(\d+)MiB`)
			memMatches := memRe.FindStringSubmatch(line)
			if len(memMatches) >= 3 {
				info.MemoryUsed, _ = strconv.Atoi(memMatches[1])
				info.MemoryTotal, _ = strconv.Atoi(memMatches[2])
				if info.MemoryTotal > 0 {
					info.MemoryPercent = info.MemoryUsed * 100 / info.MemoryTotal
				}
			}

			// Parse GPU Utilization
			utilRe := regexp.MustCompile(`\s+(\d+)%\s+Default`)
			utilMatches := utilRe.FindStringSubmatch(line)
			if len(utilMatches) >= 2 {
				info.GPUUtilization, _ = strconv.Atoi(utilMatches[1])
			}
		}
	}

	// Parse processes
	info.Processes = parseProcesses(output)

	return info, nil
}

func parseProcesses(output string) []ProcessInfo {
	var processes []ProcessInfo
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		// Skip non-process lines
		if !strings.Contains(line, "|") {
			continue
		}
		// Skip header and separator lines
		if strings.Contains(line, "GPU   GI") || strings.Contains(line, "=====") || strings.Contains(line, "Processes:") {
			continue
		}
		// Skip lines without PID (look for numeric PID pattern)
		if !regexp.MustCompile(`\|\s*\d+\s+N/A`).MatchString(line) {
			continue
		}

		// Parse process line using regex
		// Format: | GPU  GI  CI  PID  Type  ProcessName  Memory |
		re := regexp.MustCompile(`\|\s*\d+\s+N/A\s+N/A\s+(\d+)\s+(\S+)\s+(.+?)\s+N/A\s*\|`)
		matches := re.FindStringSubmatch(line)
		if len(matches) >= 4 {
			pid, _ := strconv.Atoi(matches[1])
			processType := matches[2]
			processName := strings.TrimSpace(matches[3])

			if pid > 0 && processName != "" {
				// Truncate long process names
				if len(processName) > 35 {
					processName = "..." + processName[len(processName)-32:]
				}
				processes = append(processes, ProcessInfo{
					PID:         pid,
					Type:        processType,
					ProcessName: processName,
				})
			}
		}
	}

	return processes
}

// GetGPUInfoJSON executes nvidia-smi with JSON output for more reliable parsing
func GetGPUInfoJSON() ([]byte, error) {
	cmd := exec.Command("nvidia-smi", "--query-gpu=name,temperature.gpu,utilization.gpu,utilization.memory,memory.used,memory.total,power.draw,power.limit,fan.speed", "--format=csv")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run nvidia-smi: %w", err)
	}

	return out.Bytes(), nil
}
