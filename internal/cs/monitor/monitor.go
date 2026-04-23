package monitor

// ============================================================================
// 排序方向常量
// ============================================================================

const (
	SortDirectionAsc  = "asc"  // 升序
	SortDirectionDesc = "desc" // 降序 (默认)
)

// ============================================================================
// 基础请求结构体
// ============================================================================

// BaseRequest 基础请求，所有请求的基础结构
type BaseRequest struct {
}

// KillProcessRequest 杀死进程请求
// 用于按进程ID终止进程
type KillProcessRequest struct {
	BaseRequest
	PID int32 `json:"pid" form:"pid"` // 进程ID，必须大于0
}

// KillPortRequest 杀死占用端口进程请求
// 用于按端口号终止占用该端口的进程
type KillPortRequest struct {
	BaseRequest
	Port int `json:"port" form:"port"` // 端口号，范围 1-65535
}

// SortLimitRequest 带排序和限制的请求
// 用于需要排序和分页的列表查询
type SortLimitRequest struct {
	BaseRequest
	SortBy        string `json:"sort_by" form:"sort_by"`                 // 排序字段，具体取值见各接口文档
	SortDirection string `json:"sort_direction" form:"sort_direction"` // 排序方向: asc=升序, desc=降序, 默认desc
	Limit         int    `json:"limit" form:"limit"`                     // 返回数量限制，<=0 表示不限制
}

// PortFilterRequest 端口筛选请求
// 用于端口信息的筛选、排序和分页
type PortFilterRequest struct {
	BaseRequest
	Port          int    `json:"port" form:"port"`                       // 端口筛选，0 表示不筛选
	SortBy        string `json:"sort_by" form:"sort_by"`                 // 排序字段，支持: port
	SortDirection string `json:"sort_direction" form:"sort_direction"` // 排序方向: asc=升序, desc=降序, 默认desc
	Limit         int    `json:"limit" form:"limit"`                     // 返回数量限制，<=0 表示不限制
}

// ============================================================================
// 响应结构体 - 供 business 和 controller 共同使用
// ============================================================================

// CPUInfo CPU信息
// 包含CPU的型号、核心数、频率等基本信息
type CPUInfo struct {
	ModelName     string   `json:"model_name"`     // CPU型号名称，如 "Intel(R) Core(TM) i7-9750H"
	PhysicalCores int      `json:"physical_cores"` // 物理核心数
	LogicalCores  int      `json:"logical_cores"`  // 逻辑核心数(含超线程)
	Frequency     float64  `json:"frequency"`      // 主频 (MHz)
	VendorID      string   `json:"vendor_id"`      // 厂商ID (Intel/AMD)
	CacheSize     int32    `json:"cache_size"`     // 缓存大小 (KB)
	Flags         []string `json:"flags"`          // CPU特性标志，如 avx, sse 等
}

// CPUUsage CPU使用率信息
// 包含整体和各核心的CPU使用率
type CPUUsage struct {
	User         float64   `json:"user"`         // 用户态CPU使用率 (%)
	System       float64   `json:"system"`       // 系统态CPU使用率 (%)
	Idle         float64   `json:"idle"`         // 空闲CPU使用率 (%)
	Nice         float64   `json:"nice"`         // 低优先级进程CPU使用率 (%)
	IOWait       float64   `json:"iowait"`       // IO等待CPU使用率 (%)
	IRQ          float64   `json:"irq"`          // 硬件中断CPU使用率 (%)
	SoftIRQ      float64   `json:"softirq"`      // 软件中断CPU使用率 (%)
	Steal        float64   `json:"steal"`        // 虚拟机偷取CPU时间 (%)
	Guest        float64   `json:"guest"`        // 虚拟机CPU时间 (%)
	TotalUsage   float64   `json:"total_usage"`  // 总CPU使用率 (%)
	PerCoreUsage []float64 `json:"per_core_usage"` // 各核心使用率 (%)
}

// CPUProcessInfo CPU占用进程信息
// 包含进程的CPU和内存使用情况
type CPUProcessInfo struct {
	PID        int32   `json:"pid"`         // 进程ID
	Name       string  `json:"name"`        // 进程名称
	CmdLine    string  `json:"cmd_line"`    // 完整命令行参数
	CPU        float64 `json:"cpu"`         // CPU使用率 (%)
	Memory     float32 `json:"memory"`      // 内存使用率 (%)
	MemoryMB   float32 `json:"memory_mb"`   // 内存使用量 (MB)
	User       string  `json:"user"`        // 运行用户
	StartTime  string  `json:"start_time"`  // 启动时间，格式: "2006-01-02 15:04:05"
	CreateTime int64   `json:"create_time"` // 创建时间戳 (毫秒，用于按时间排序)
}

// CPUProcessListResponse CPU进程列表响应
type CPUProcessListResponse struct {
	List  []CPUProcessInfo `json:"list"`  // 进程列表
	Total int              `json:"total"` // 总数量
}

// MemoryInfo 内存信息
// 包含物理内存和交换空间的使用情况
type MemoryInfo struct {
	Total       uint64  `json:"total"`        // 总内存 (字节)
	Used        uint64  `json:"used"`         // 已使用内存 (字节)
	Free        uint64  `json:"free"`         // 空闲内存 (字节)
	Shared      uint64  `json:"shared"`       // 共享内存 (字节)
	Buffers     uint64  `json:"buffers"`      // 缓冲区 (字节)
	Cached      uint64  `json:"cached"`       // 缓存 (字节)
	Available   uint64  `json:"available"`    // 可用内存 (字节)
	UsedPercent float64 `json:"used_percent"` // 内存使用率 (%)
	SwapTotal   uint64  `json:"swap_total"`   // 交换空间总量 (字节)
	SwapUsed    uint64  `json:"swap_used"`    // 交换空间已使用 (字节)
	SwapFree    uint64  `json:"swap_free"`    // 交换空间空闲 (字节)
}

// DiskInfo 磁盘信息
// 包含单个磁盘分区的容量和使用情况
type DiskInfo struct {
	Device      string  `json:"device"`       // 设备名，如 "/dev/sda1", "/dev/disk1s1"
	MountPoint  string  `json:"mount_point"`  // 挂载点，如 "/", "/home", "/Users"
	FileSystem  string  `json:"file_system"`  // 文件系统类型，如 "ext4", "apfs", "ntfs"
	Total       uint64  `json:"total"`        // 总容量 (字节)
	Used        uint64  `json:"used"`         // 已使用 (字节)
	Free        uint64  `json:"free"`         // 空闲 (字节)
	UsedPercent float64 `json:"used_percent"` // 使用率 (%)
}

// DiskListResponse 磁盘列表响应
type DiskListResponse struct {
	List  []DiskInfo `json:"list"`  // 磁盘列表
	Total int        `json:"total"` // 总数量
}

// ConnectionInfo 网络连接信息
// 包含单个网络连接的详细信息
type ConnectionInfo struct {
	Protocol   string `json:"protocol"`   // 协议类型: tcp / udp
	LocalAddr  string `json:"local_addr"` // 本地地址
	LocalPort  int    `json:"local_port"` // 本地端口
	RemoteAddr string `json:"remote_addr"` // 远程地址
	RemotePort int    `json:"remote_port"` // 远程端口
	State      string `json:"state"`      // 连接状态: LISTEN, ESTABLISHED, TIME_WAIT 等
	PID        int32  `json:"pid"`        // 进程ID
	Process    string `json:"process"`    // 进程名称
}

// PortInfo 端口信息
// 包含单个端口的占用情况
type PortInfo struct {
	Protocol  string `json:"protocol"`  // 协议类型: tcp / udp
	Port      int    `json:"port"`      // 端口号 (1-65535)
	LocalAddr string `json:"local_addr"` // 本地绑定地址
	State     string `json:"state"`     // 状态: LISTEN, ESTABLISHED 等
	PID       int32  `json:"pid"`       // 占用进程ID
	Process   string `json:"process"`   // 占用进程名称
}

// InterfaceInfo 网络接口信息
// 包含单个网络接口的详细信息
type InterfaceInfo struct {
	Name     string   `json:"name"`     // 接口名称，如 "eth0", "en0", "wlan0"
	Addrs    []string `json:"addrs"`    // IP地址列表
	Flags    string   `json:"flags"`    // 接口标志，如 "up,broadcast,running"
	MTU      int      `json:"mtu"`      // MTU值
	Hardware string   `json:"hardware"` // MAC地址
}

// NetworkBandwidthInfo 网络带宽信息
// 包含实时网络传输速率和累计统计
type NetworkBandwidthInfo struct {
	InterfaceName string  `json:"interface_name"` // 接口名称
	BytesSent     uint64  `json:"bytes_sent"`     // 累计发送字节数
	BytesRecv     uint64  `json:"bytes_recv"`     // 累计接收字节数
	PacketsSent   uint64  `json:"packets_sent"`   // 累计发送数据包数
	PacketsRecv   uint64  `json:"packets_recv"`   // 累计接收数据包数
	SendRate      float64 `json:"send_rate"`      // 发送速率 (字节/秒)
	RecvRate      float64 `json:"recv_rate"`      // 接收速率 (字节/秒)
	TotalRate     float64 `json:"total_rate"`     // 总速率 (字节/秒)
	UsagePercent  float64 `json:"usage_percent"`  // 带宽使用率 (%)，基于100Mbps估算
}

// NetworkBandwidthListResponse 网络带宽列表响应
type NetworkBandwidthListResponse struct {
	List  []NetworkBandwidthInfo `json:"list"`  // 带宽信息列表
	Total int                    `json:"total"` // 总数量
}

// NetworkProcessInfo 网络占用进程信息
// 包含进程的网络连接统计
type NetworkProcessInfo struct {
	PID          int32   `json:"pid"`          // 进程ID
	Name         string  `json:"name"`         // 进程名称
	LocalPort    int     `json:"local_port"`   // 本地端口
	RemotePort   int     `json:"remote_port"`  // 远程端口
	Protocol     string  `json:"protocol"`     // 协议类型
	State        string  `json:"state"`        // 连接状态
	Connections  int     `json:"connections"`  // 连接数
	UsagePercent float64 `json:"usage_percent"` // 网络占用百分比
}

// NetworkProcessListResponse 网络进程列表响应
type NetworkProcessListResponse struct {
	List  []NetworkProcessInfo `json:"list"`  // 进程列表
	Total int                   `json:"total"` // 总数量
}

// PortListResponse 端口列表响应
type PortListResponse struct {
	List  []PortInfo `json:"list"`  // 端口列表
	Total int        `json:"total"` // 总数量
}

// GPUInfo GPU信息
// 包含单个GPU的详细信息，支持NVIDIA和AMD
type GPUInfo struct {
	Index         int     `json:"index"`          // GPU索引，从0开始
	Vendor        string  `json:"vendor"`         // 厂商: NVIDIA / AMD
	Model         string  `json:"model"`          // 型号，如 "GeForce RTX 3080", "Radeon RX 6800"
	MemoryTotal   uint64  `json:"memory_total"`   // 显存总量 (MB)
	MemoryUsed    uint64  `json:"memory_used"`    // 显存已使用 (MB)
	MemoryFree    uint64  `json:"memory_free"`    // 显存空闲 (MB)
	UsagePercent  float64 `json:"usage_percent"` // GPU使用率 (%)
	MemoryPercent float64 `json:"memory_percent"` // 显存使用率 (%)
	Temperature   float64 `json:"temperature"`    // 温度 (°C)
}

// GPUListResponse GPU列表响应
type GPUListResponse struct {
	List  []GPUInfo `json:"list"`  // GPU列表
	Total int       `json:"total"` // 总数量
}

// ProcessInfo 进程信息
// 包含单个进程的详细信息
type ProcessInfo struct {
	PID         int32   `json:"pid"`         // 进程ID
	Name        string  `json:"name"`        // 进程名称
	CmdLine     string  `json:"cmd_line"`    // 完整命令行参数
	CPU         float64 `json:"cpu"`         // CPU使用率 (%)
	Memory      float32 `json:"memory"`      // 内存使用率 (%)
	MemoryMB    float32 `json:"memory_mb"`   // 内存使用量 (MB)
	Status      string  `json:"status"`      // 进程状态
	PPID        int32   `json:"ppid"`        // 父进程ID
	NumThreads  int32   `json:"num_threads"` // 线程数
	User        string  `json:"user"`        // 运行用户
	StartTime   string  `json:"start_time"`  // 启动时间，格式: "2006-01-02 15:04:05"
	CreateTime  int64   `json:"create_time"` // 创建时间戳 (毫秒，用于按时间排序)
}

// ProcessListResponse 进程列表响应
type ProcessListResponse struct {
	List  []ProcessInfo `json:"list"`  // 进程列表
	Total int           `json:"total"` // 总数量
}

// SystemInfo 系统信息
// 包含操作系统的基本信息
type SystemInfo struct {
	Hostname        string `json:"hostname"`         // 主机名
	OS              string `json:"os"`              // 操作系统类型: darwin / linux / windows
	Platform        string `json:"platform"`          // 平台: darwin / ubuntu / centos / windows
	PlatformVersion string `json:"platform_version"` // 平台版本
	KernelVersion   string `json:"kernel_version"`   // 内核版本
	Architecture    string `json:"architecture"`      // 架构: amd64 / arm64 等
	CPUCount        int    `json:"cpu_count"`         // CPU核心数
	GoVersion       string `json:"go_version"`        // Go版本
}

// UptimeInfo 运行时间信息
// 包含系统启动和运行时间信息
type UptimeInfo struct {
	Uptime    uint64 `json:"uptime"`     // 系统运行时间 (秒)
	BootTime  uint64 `json:"boot_time"`  // 启动时间戳
	UptimeStr string `json:"uptime_str"` // 格式化的运行时间字符串，如 "2天 3小时 15分钟"
}

// CommonResponse 通用响应
// 用于操作类型接口的响应
type CommonResponse struct {
	Success bool   `json:"success"`         // 是否成功
	Message string `json:"message"`         // 消息
	Data    any    `json:"data,omitempty"` // 附加数据(可选)
}
