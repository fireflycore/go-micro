package sys

import (
	"net"
	"runtime"

	"github.com/fireflycore/go-micro/constant"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

// HostInfo 记录宿主机的系统信息与硬件总量。
type HostInfo struct {
	// 主机名。
	Hostname string `json:"hostname"`
	// Go 运行时识别的操作系统，如 linux 或 darwin。
	OS string `json:"os"`
	// 操作系统发行版，如 Ubuntu 或 CentOS。
	Platform string `json:"platform"`
	// 发行版版本号。
	PlatformVersion string `json:"platform_version"`
	// 操作系统内核版本。
	KernelVersion string `json:"kernel_version"`
	// 处理器架构，如 amd64 或 arm64。
	Arch string `json:"arch"`

	// 操作系统提供的宿主机标识。
	HostId string `json:"host_id"`
	// 具有硬件地址的非回环网卡 MAC 地址列表。
	MacAddrs []string `json:"mac_addrs"`

	// 虚拟化环境，如 KVM、VMware 或 Docker。
	VirtualizationSystem string `json:"virtualization_system"`
	// 当前系统在虚拟化环境中的角色，取值为 guest 或 host。
	VirtualizationRole string `json:"virtualization_role"`

	// 首个处理器的型号。
	CPUModelName string `json:"cpu_model_name"`
	// 逻辑处理器数量。
	CPUCores int `json:"cpu_cores"`

	// 物理内存总量，单位为字节。
	TotalMemory uint64 `json:"total_memory"`

	// 根分区总容量，单位为字节。
	TotalDisk uint64 `json:"total_disk"`
}

// NewHostInfo 采集宿主机的静态信息，采集失败的字段保留零值。
func NewHostInfo() (*HostInfo, error) {
	info := &HostInfo{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	hInfo, err := host.Info()
	if err == nil {
		info.Hostname = hInfo.Hostname
		info.Platform = hInfo.Platform
		info.PlatformVersion = hInfo.PlatformVersion
		info.KernelVersion = hInfo.KernelVersion
		info.HostId = hInfo.HostID
		info.VirtualizationSystem = hInfo.VirtualizationSystem
		info.VirtualizationRole = hInfo.VirtualizationRole
	}

	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			if iface.Flags&net.FlagLoopback == 0 && len(iface.HardwareAddr) > 0 {
				info.MacAddrs = append(info.MacAddrs, iface.HardwareAddr.String())
			}
		}
	}

	cInfos, err := cpu.Info()
	if err == nil && len(cInfos) > 0 {
		info.CPUModelName = cInfos[0].ModelName
	}
	cores, err := cpu.Counts(true)
	if err == nil {
		info.CPUCores = cores
	}

	mInfo, err := mem.VirtualMemory()
	if err == nil {
		info.TotalMemory = mInfo.Total
	}

	// 在 Windows 上，根路径可能指向当前驱动器。
	dInfo, err := disk.Usage("/")
	if err == nil {
		info.TotalDisk = dInfo.Total
	}

	return info, nil
}

// GetSystemType 将运行时操作系统映射为平台类型。
func (ist *HostInfo) GetSystemType() uint32 {
	switch runtime.GOOS {
	case "windows":
		return constant.SystemTypeWindows
	case "linux":
		return constant.SystemTypeLinux
	case "darwin":
		return constant.SystemTypeMacOS
	default:
		return constant.SystemTypeUnspecified
	}
}
