package monitor

import (
	"errors"

	monitorBusiness "github.com/armylong/armylong-go/internal/business/monitor"
	monitorCs "github.com/armylong/armylong-go/internal/cs/monitor"
)

// MonitorController 系统监控控制器
// 提供CPU、内存、磁盘、网络、GPU、进程、端口的监控接口
type MonitorController struct{}

// ============================================================================
// CPU监控接口
// ============================================================================

// ActionGetCPUInfo 获取CPU基本信息
// 返回CPU型号、核心数、频率等信息
func (c *MonitorController) ActionGetCPUInfo(req *monitorCs.BaseRequest) (*monitorCs.CPUInfo, error) {
	return monitorBusiness.CPUBusiness.GetCPUInfo()
}

// ActionGetCPUUsage 获取CPU使用率
// 返回总体和各核心的CPU使用率，需要等待1秒采样
func (c *MonitorController) ActionGetCPUUsage(req *monitorCs.BaseRequest) (*monitorCs.CPUUsage, error) {
	return monitorBusiness.CPUBusiness.GetCPUUsage()
}

// ActionGetCPUProcesses 获取CPU占用进程列表
// sortBy: 排序字段，支持: cpu, memory, pid, time
// sortDirection: 排序方向，支持: asc, desc (默认desc)
// limit: 返回数量限制，<=0 表示不限制
func (c *MonitorController) ActionGetCPUProcesses(req *monitorCs.SortLimitRequest) (*monitorCs.CPUProcessListResponse, error) {
	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "cpu"
	}

	sortDirection := req.SortDirection
	if sortDirection == "" {
		sortDirection = monitorCs.SortDirectionDesc
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}

	processes, err := monitorBusiness.CPUBusiness.GetCPUProcesses(sortBy, sortDirection, limit)
	if err != nil {
		return nil, err
	}

	return &monitorCs.CPUProcessListResponse{
		List:  processes,
		Total: len(processes),
	}, nil
}

// ============================================================================
// 内存监控接口
// ============================================================================

// ActionGetMemoryInfo 获取内存信息
// 返回物理内存和交换空间的使用情况
func (c *MonitorController) ActionGetMemoryInfo(req *monitorCs.BaseRequest) (*monitorCs.MemoryInfo, error) {
	return monitorBusiness.MemoryBusiness.GetMemoryUsage()
}

// ============================================================================
// 磁盘监控接口
// ============================================================================

// ActionGetDiskInfo 获取磁盘信息
// 返回各磁盘分区的容量、已使用、空闲等信息
func (c *MonitorController) ActionGetDiskInfo(req *monitorCs.BaseRequest) (*monitorCs.DiskListResponse, error) {
	disks, err := monitorBusiness.DiskBusiness.GetDiskUsage()
	if err != nil {
		return nil, err
	}

	return &monitorCs.DiskListResponse{
		List:  disks,
		Total: len(disks),
	}, nil
}

// ============================================================================
// 网络监控接口
// ============================================================================

// ActionGetNetworkBandwidth 获取实时网络带宽
// 返回各网络接口的发送/接收速率
// 注意：首次调用返回基础数据，第二次调用开始计算速率
func (c *MonitorController) ActionGetNetworkBandwidth(req *monitorCs.BaseRequest) (*monitorCs.NetworkBandwidthListResponse, error) {
	bandwidths, err := monitorBusiness.NetworkBusiness.GetNetworkBandwidth()
	if err != nil {
		return nil, err
	}

	return &monitorCs.NetworkBandwidthListResponse{
		List:  bandwidths,
		Total: len(bandwidths),
	}, nil
}

// ActionGetNetworkProcesses 获取网络占用进程列表
// sortBy: 排序字段，支持: usage, connections, port
// sortDirection: 排序方向，支持: asc, desc (默认desc)
// limit: 返回数量限制，<=0 表示不限制
func (c *MonitorController) ActionGetNetworkProcesses(req *monitorCs.SortLimitRequest) (*monitorCs.NetworkProcessListResponse, error) {
	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "usage"
	}

	sortDirection := req.SortDirection
	if sortDirection == "" {
		sortDirection = monitorCs.SortDirectionDesc
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}

	processes, err := monitorBusiness.NetworkBusiness.GetNetworkProcesses(sortBy, sortDirection, limit)
	if err != nil {
		return nil, err
	}

	return &monitorCs.NetworkProcessListResponse{
		List:  processes,
		Total: len(processes),
	}, nil
}

// ActionGetPortInfo 获取端口信息
// port: 端口筛选，0 表示不筛选
// sortBy: 排序字段，支持: port
// sortDirection: 排序方向，支持: asc, desc (默认desc)
// limit: 返回数量限制，<=0 表示不限制
func (c *MonitorController) ActionGetPortInfo(req *monitorCs.PortFilterRequest) (*monitorCs.PortListResponse, error) {
	portFilter := req.Port
	sortBy := req.SortBy

	sortDirection := req.SortDirection
	if sortDirection == "" {
		sortDirection = monitorCs.SortDirectionDesc
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}

	ports, err := monitorBusiness.NetworkBusiness.GetPortsWithFilter(portFilter, sortBy, sortDirection, limit)
	if err != nil {
		return nil, err
	}

	return &monitorCs.PortListResponse{
		List:  ports,
		Total: len(ports),
	}, nil
}

// ============================================================================
// GPU监控接口
// ============================================================================

// ActionGetGPUInfo 获取GPU信息
// 返回所有GPU的型号、显存、使用率、温度等信息
// 支持NVIDIA (nvidia-smi) 和 AMD (rocm-smi/WMIC)
func (c *MonitorController) ActionGetGPUInfo(req *monitorCs.BaseRequest) (*monitorCs.GPUListResponse, error) {
	gpus, err := monitorBusiness.GPUBusiness.GetGPUInfo()
	if err != nil {
		return &monitorCs.GPUListResponse{
			List:  []monitorCs.GPUInfo{},
			Total: 0,
		}, nil
	}

	return &monitorCs.GPUListResponse{
		List:  gpus,
		Total: len(gpus),
	}, nil
}

// ============================================================================
// 进程监控接口
// ============================================================================

// ActionGetProcessList 获取进程列表
// sortBy: 排序字段，支持: cpu, memory, pid, time
// sortDirection: 排序方向，支持: asc, desc (默认desc)
// limit: 返回数量限制，<=0 表示不限制
func (c *MonitorController) ActionGetProcessList(req *monitorCs.SortLimitRequest) (*monitorCs.ProcessListResponse, error) {
	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "cpu"
	}

	sortDirection := req.SortDirection
	if sortDirection == "" {
		sortDirection = monitorCs.SortDirectionDesc
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}

	processes, err := monitorBusiness.ProcessBusiness.GetProcessList(sortBy, sortDirection, limit)
	if err != nil {
		return nil, err
	}

	return &monitorCs.ProcessListResponse{
		List:  processes,
		Total: len(processes),
	}, nil
}

// ============================================================================
// 系统信息接口
// ============================================================================

// ActionGetSystemInfo 获取系统信息
// 返回主机名、操作系统、平台、架构等信息
func (c *MonitorController) ActionGetSystemInfo(req *monitorCs.BaseRequest) (*monitorCs.SystemInfo, error) {
	return monitorBusiness.SystemBusiness.GetSystemInfo()
}

// ActionGetUptime 获取系统运行时间
// 返回系统启动时间和运行时长
func (c *MonitorController) ActionGetUptime(req *monitorCs.BaseRequest) (*monitorCs.UptimeInfo, error) {
	return monitorBusiness.SystemBusiness.GetUptime()
}

// ============================================================================
// 操作类接口 (杀死进程)
// ============================================================================

// ActionKillProcessByPID 按进程ID杀死进程
// pid: 进程ID，必须大于0
func (c *MonitorController) ActionKillProcessByPID(req *monitorCs.KillProcessRequest) (*monitorCs.CommonResponse, error) {
	if req.PID <= 0 {
		return nil, errors.New("无效的进程ID")
	}

	err := monitorBusiness.ProcessBusiness.KillProcess(req.PID)
	if err != nil {
		return nil, err
	}

	return &monitorCs.CommonResponse{
		Success: true,
		Message: "进程已终止",
	}, nil
}

// ActionKillProcessByPort 按端口号杀死占用进程
// port: 端口号，范围 1-65535
func (c *MonitorController) ActionKillProcessByPort(req *monitorCs.KillPortRequest) (*monitorCs.CommonResponse, error) {
	if req.Port <= 0 || req.Port > 65535 {
		return nil, errors.New("无效的端口号")
	}

	err := monitorBusiness.NetworkBusiness.KillProcessByPort(req.Port)
	if err != nil {
		return nil, err
	}

	return &monitorCs.CommonResponse{
		Success: true,
		Message: "占用端口的进程已终止",
	}, nil
}
