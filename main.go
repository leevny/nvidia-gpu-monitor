package main

import (
	"fmt"
	"time"

	"nvidia-gpu-monitor/gpu"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("com.nvidia.gpumonitor")
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("NVIDIA GPU Monitor")
	w.Resize(fyne.NewSize(500, 600))

	// Create UI components
	gpuNameLabel := widget.NewLabelWithStyle("检测中...", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	driverLabel := widget.NewLabel("Driver: --")
	cudaLabel := widget.NewLabel("CUDA: --")

	// GPU stats labels with progress bars
	tempLabel := widget.NewLabel("温度: --")
	tempBar := widget.NewProgressBar()
	tempBar.Min = 0
	tempBar.Max = 100

	fanLabel := widget.NewLabel("风扇: --")
	fanBar := widget.NewProgressBar()
	fanBar.Min = 0
	fanBar.Max = 100

	gpuUtilLabel := widget.NewLabel("GPU使用率: --")
	gpuUtilBar := widget.NewProgressBar()
	gpuUtilBar.Min = 0
	gpuUtilBar.Max = 100

	memLabel := widget.NewLabel("显存: --")
	memBar := widget.NewProgressBar()
	memBar.Min = 0
	memBar.Max = 100

	powerLabel := widget.NewLabel("功耗: --")
	powerBar := widget.NewProgressBar()
	powerBar.Min = 0
	powerBar.Max = 100

	// Process list
	processList := widget.NewList(
		func() int {
			return 0 // Will be updated dynamically
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			// Will be updated dynamically
		},
	)

	var currentProcesses []gpu.ProcessInfo
	processList.Length = func() int {
		return len(currentProcesses)
	}
	processList.CreateItem = func() fyne.CanvasObject {
		return widget.NewLabel("")
	}
	processList.UpdateItem = func(id widget.ListItemID, obj fyne.CanvasObject) {
		if id < len(currentProcesses) {
			p := currentProcesses[id]
			obj.(*widget.Label).SetText(fmt.Sprintf("  %6d  %-8s  %s", p.PID, p.Type, p.ProcessName))
		}
	}

	// Refresh button
	refreshBtn := widget.NewButtonWithIcon("刷新", theme.ViewRefreshIcon(), func() {
		updateGPUInfo(gpuNameLabel, driverLabel, cudaLabel,
			tempLabel, tempBar, fanLabel, fanBar,
			gpuUtilLabel, gpuUtilBar, memLabel, memBar,
			powerLabel, powerBar, processList, &currentProcesses)
	})

	// Auto-refresh toggle (默认开启)
	autoRefresh := true
	autoRefreshBtn := widget.NewButtonWithIcon("自动刷新: 开", theme.MediaPlayIcon(), nil)
	autoRefreshBtn.OnTapped = func() {
		autoRefresh = !autoRefresh
		if autoRefresh {
			autoRefreshBtn.SetText("自动刷新: 开")
			autoRefreshBtn.SetIcon(theme.MediaPlayIcon())
		} else {
			autoRefreshBtn.SetText("自动刷新: 关")
			autoRefreshBtn.SetIcon(theme.MediaPauseIcon())
		}
	}

	// Layout - GPU Info Card
	gpuInfoCard := container.NewVBox(
		gpuNameLabel,
		container.NewGridWithColumns(2, driverLabel, cudaLabel),
	)

	// Stats sections
	tempSection := container.NewVBox(tempLabel, tempBar)
	fanSection := container.NewVBox(fanLabel, fanBar)
	gpuUtilSection := container.NewVBox(gpuUtilLabel, gpuUtilBar)
	memSection := container.NewVBox(memLabel, memBar)
	powerSection := container.NewVBox(powerLabel, powerBar)

	statsGrid := container.NewGridWithColumns(2,
		tempSection, fanSection,
		gpuUtilSection, memSection,
		powerSection,
	)

	// Process header
	processHeader := widget.NewLabel("  PID      类型      进程名")
	processHeader.Importance = widget.HighImportance

	// Control bar
	controlBar := container.NewHBox(refreshBtn, autoRefreshBtn)

	// Main content
	content := container.NewBorder(
		container.NewVBox(
			container.NewPadded(gpuInfoCard),
			container.NewPadded(statsGrid),
			processHeader,
		),
		container.NewPadded(controlBar),
		nil, nil,
		processList,
	)

	w.SetContent(content)

	// Initial update
	go updateGPUInfo(gpuNameLabel, driverLabel, cudaLabel,
		tempLabel, tempBar, fanLabel, fanBar,
		gpuUtilLabel, gpuUtilBar, memLabel, memBar,
		powerLabel, powerBar, processList, &currentProcesses)

	// Auto-refresh ticker
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		for range ticker.C {
			if autoRefresh {
				updateGPUInfo(gpuNameLabel, driverLabel, cudaLabel,
					tempLabel, tempBar, fanLabel, fanBar,
					gpuUtilLabel, gpuUtilBar, memLabel, memBar,
					powerLabel, powerBar, processList, &currentProcesses)
			}
		}
	}()

	w.ShowAndRun()
}

func updateGPUInfo(gpuNameLabel, driverLabel, cudaLabel *widget.Label,
	tempLabel *widget.Label, tempBar *widget.ProgressBar,
	fanLabel *widget.Label, fanBar *widget.ProgressBar,
	gpuUtilLabel *widget.Label, gpuUtilBar *widget.ProgressBar,
	memLabel *widget.Label, memBar *widget.ProgressBar,
	powerLabel *widget.Label, powerBar *widget.ProgressBar,
	processList *widget.List, currentProcesses *[]gpu.ProcessInfo) {

	info, err := gpu.GetGPUInfo()
	if err != nil {
		return
	}

	// Update labels
	gpuNameLabel.SetText(info.GPUName)
	driverLabel.SetText(fmt.Sprintf("Driver: %s", info.DriverVersion))
	cudaLabel.SetText(fmt.Sprintf("CUDA: %s", info.CUDAVersion))

	// Update temperature
	tempLabel.SetText(fmt.Sprintf("温度: %d°C", info.Temperature))
	tempBar.SetValue(float64(info.Temperature))

	// Update fan
	fanLabel.SetText(fmt.Sprintf("风扇: %d%%", info.FanSpeed))
	fanBar.SetValue(float64(info.FanSpeed))

	// Update GPU utilization
	gpuUtilLabel.SetText(fmt.Sprintf("GPU使用率: %d%%", info.GPUUtilization))
	gpuUtilBar.SetValue(float64(info.GPUUtilization))

	// Update memory
	memLabel.SetText(fmt.Sprintf("显存: %d/%d MiB (%d%%)", info.MemoryUsed, info.MemoryTotal, info.MemoryPercent))
	memBar.SetValue(float64(info.MemoryPercent))

	// Update power
	powerLabel.SetText(fmt.Sprintf("功耗: %d/%d W", info.PowerUsage, info.PowerCap))
	if info.PowerCap > 0 {
		powerBar.SetValue(float64(info.PowerUsage) / float64(info.PowerCap) * 100)
	}

	// Update process list
	*currentProcesses = info.Processes
	processList.Refresh()
}
