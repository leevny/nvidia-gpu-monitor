package main

import (
	"fmt"
	"time"

	"nvidia-gpu-monitor/gpu"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type GPUModel struct {
	walk.Form

	gpuName        *walk.Label
	driverVersion  *walk.Label
	cudaVersion    *walk.Label
	temperature    *walk.Label
	tempBar        *walk.ProgressBar
	fanSpeed       *walk.Label
	fanBar         *walk.ProgressBar
	gpuUtil        *walk.Label
	gpuUtilBar     *walk.ProgressBar
	memory         *walk.Label
	memBar         *walk.ProgressBar
	power          *walk.Label
	powerBar       *walk.ProgressBar
	processTable   *walk.TableView
	processModel   *ProcessModel
	autoRefresh    *walk.PushButton
	autoRefreshOn  bool
	refreshBtn     *walk.PushButton
}

type ProcessModel struct {
	walk.TableModelBase
	items []gpu.ProcessInfo
}

func (m *ProcessModel) RowCount() int {
	return len(m.items)
}

func (m *ProcessModel) Value(row, col int) interface{} {
	if row < 0 || row >= len(m.items) {
		return nil
	}
	p := m.items[row]
	switch col {
	case 0:
		return p.PID
	case 1:
		return p.Type
	case 2:
		return p.ProcessName
	}
	return nil
}

func main() {
	// Check nvidia-smi first
	if err := gpu.CheckNvidiaSMI(); err != nil {
		walk.MsgBox(nil, "错误", "未检测到 NVIDIA 显卡驱动\n\n请确保已安装 NVIDIA 显卡驱动程序\n驱动下载地址：https://www.nvidia.cn/drivers/", walk.MsgBoxIconError)
		return
	}

	m := &GPUModel{
		processModel:  &ProcessModel{},
		autoRefreshOn: true,
	}

	var mainWindow *walk.MainWindow

	err := MainWindow{
		AssignTo: &mainWindow,
		Title:    "NVIDIA GPU Monitor",
		MinSize:  Size{Width: 500, Height: 550},
		Size:     Size{Width: 520, Height: 600},
		Layout:   VBox{Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
		Children: []Widget{
			// GPU Info Section
			Composite{
				Layout: VBox{Spacing: 5},
				Children: []Widget{
					Label{
						AssignTo:    &m.gpuName,
						Text:        "检测中...",
						TextAlignment: AlignCenter,
						Font: Font{Bold: true, PointSize: 12},
					},
					Composite{
						Layout: HBox{Spacing: 20},
						Children: []Widget{
							Label{AssignTo: &m.driverVersion, Text: "Driver: --"},
							Label{AssignTo: &m.cudaVersion, Text: "CUDA: --"},
						},
					},
				},
			},
			// Separator
			HSeparator{},
			// Stats Section
			Composite{
				Layout: Grid{Columns: 2, Spacing: 10},
				Children: []Widget{
					// Temperature
					Composite{
						Layout: VBox{Spacing: 2},
						Children: []Widget{
							Label{AssignTo: &m.temperature, Text: "温度: --"},
							ProgressBar{AssignTo: &m.tempBar, MaxValue: 100},
						},
					},
					// Fan
					Composite{
						Layout: VBox{Spacing: 2},
						Children: []Widget{
							Label{AssignTo: &m.fanSpeed, Text: "风扇: --"},
							ProgressBar{AssignTo: &m.fanBar, MaxValue: 100},
						},
					},
					// GPU Utilization
					Composite{
						Layout: VBox{Spacing: 2},
						Children: []Widget{
							Label{AssignTo: &m.gpuUtil, Text: "GPU使用率: --"},
							ProgressBar{AssignTo: &m.gpuUtilBar, MaxValue: 100},
						},
					},
					// Memory
					Composite{
						Layout: VBox{Spacing: 2},
						Children: []Widget{
							Label{AssignTo: &m.memory, Text: "显存: --"},
							ProgressBar{AssignTo: &m.memBar, MaxValue: 100},
						},
					},
					// Power
					Composite{
						Layout: VBox{Spacing: 2},
						Children: []Widget{
							Label{AssignTo: &m.power, Text: "功耗: --"},
							ProgressBar{AssignTo: &m.powerBar, MaxValue: 100},
						},
					},
				},
			},
			// Separator
			HSeparator{},
			// Process List
			Label{Text: "GPU 进程:", Font: Font{Bold: true}},
			TableView{
				AssignTo:         &m.processTable,
				AlternatingRowBG: true,
				Columns: []TableViewColumn{
					{Title: "PID", Width: 60},
					{Title: "类型", Width: 50},
					{Title: "进程名", Width: 350},
				},
				Model: m.processModel,
			},
			// Control Buttons
			Composite{
				Layout: HBox{Spacing: 10},
				Children: []Widget{
					PushButton{
						AssignTo: &m.refreshBtn,
						Text:     "刷新",
						OnClicked: func() {
							m.updateGPUInfo()
						},
					},
					PushButton{
						AssignTo:  &m.autoRefresh,
						Text:      "自动刷新: 开",
						OnClicked: m.toggleAutoRefresh,
					},
				},
			},
		},
	}.Create()

	if err != nil {
		walk.MsgBox(nil, "错误", "创建窗口失败: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	m.Form = mainWindow

	// Initial update
	m.updateGPUInfo()

	// Start auto-refresh ticker
	go m.startAutoRefresh()

	mainWindow.Run()
}

func (m *GPUModel) toggleAutoRefresh() {
	m.autoRefreshOn = !m.autoRefreshOn
	if m.autoRefreshOn {
		m.autoRefresh.SetText("自动刷新: 开")
	} else {
		m.autoRefresh.SetText("自动刷新: 关")
	}
}

func (m *GPUModel) startAutoRefresh() {
	ticker := time.NewTicker(2 * time.Second)
	for range ticker.C {
		if m.autoRefreshOn {
			m.updateGPUInfo()
		}
	}
}

func (m *GPUModel) updateGPUInfo() {
	info, err := gpu.GetGPUInfo()
	if err != nil {
		return
	}

	m.gpuName.SetText(info.GPUName)
	m.driverVersion.SetText(fmt.Sprintf("Driver: %s", info.DriverVersion))
	m.cudaVersion.SetText(fmt.Sprintf("CUDA: %s", info.CUDAVersion))

	m.temperature.SetText(fmt.Sprintf("温度: %d°C", info.Temperature))
	m.tempBar.SetValue(info.Temperature)

	m.fanSpeed.SetText(fmt.Sprintf("风扇: %d%%", info.FanSpeed))
	m.fanBar.SetValue(info.FanSpeed)

	m.gpuUtil.SetText(fmt.Sprintf("GPU使用率: %d%%", info.GPUUtilization))
	m.gpuUtilBar.SetValue(info.GPUUtilization)

	m.memory.SetText(fmt.Sprintf("显存: %d/%d MiB (%d%%)", info.MemoryUsed, info.MemoryTotal, info.MemoryPercent))
	m.memBar.SetValue(info.MemoryPercent)

	m.power.SetText(fmt.Sprintf("功耗: %d/%d W", info.PowerUsage, info.PowerCap))
	if info.PowerCap > 0 {
		m.powerBar.SetValue(info.PowerUsage * 100 / info.PowerCap)
	}

	// Update process list
	m.processModel.items = info.Processes
	m.processModel.PublishRowsReset()
}
