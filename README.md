# NVIDIA GPU Monitor

Windows 桌面显卡监控工具，基于 nvidia-smi。

## 功能

- 实时监控：温度、风扇、GPU使用率、显存、功耗
- 进程列表：显示占用GPU的进程
- 自动刷新：默认2秒刷新一次

## 运行要求

- Windows 10+
- NVIDIA 显卡驱动已安装（包含 nvidia-smi）

## 编译

```bash
go build -ldflags="-s -w -H windowsgui" -o nvidia-gpu-monitor.exe .
```

## 使用

下载exe程序，运行后直接显示GPU监控界面，无需额外配置。
