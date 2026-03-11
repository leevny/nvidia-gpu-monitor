package gpu

import (
	"fmt"
	"testing"
)

func TestGetGPUInfo(t *testing.T) {
	info, err := GetGPUInfo()
	if err != nil {
		t.Fatalf("GetGPUInfo failed: %v", err)
	}

	fmt.Printf("GPU Name: %s\n", info.GPUName)
	fmt.Printf("Driver Version: %s\n", info.DriverVersion)
	fmt.Printf("CUDA Version: %s\n", info.CUDAVersion)
	fmt.Printf("Temperature: %d°C\n", info.Temperature)
	fmt.Printf("Fan Speed: %d%%\n", info.FanSpeed)
	fmt.Printf("GPU Utilization: %d%%\n", info.GPUUtilization)
	fmt.Printf("Memory: %d/%d MiB (%d%%)\n", info.MemoryUsed, info.MemoryTotal, info.MemoryPercent)
	fmt.Printf("Power: %d/%d W\n", info.PowerUsage, info.PowerCap)
	fmt.Printf("Processes: %d\n", len(info.Processes))

	if info.GPUName == "" {
		t.Error("GPU Name is empty")
	}
	if info.DriverVersion == "" {
		t.Error("Driver Version is empty")
	}
}
