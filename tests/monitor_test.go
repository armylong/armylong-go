package tests

import (
	"testing"

	monitorBiz "github.com/armylong/armylong-go/internal/business/monitor"
	"github.com/stretchr/testify/assert"
)

func TestCpuBusiness_GetCPUInfo(t *testing.T) {
	info, err := monitorBiz.CPUBusiness.GetCPUInfo()
	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.Greater(t, info.LogicalCores, 0)
}

func TestMemoryBusiness_GetMemoryUsage(t *testing.T) {
	info, err := monitorBiz.MemoryBusiness.GetMemoryUsage()
	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.Greater(t, info.Total, uint64(0))
}

func TestDiskBusiness_GetDiskUsage(t *testing.T) {
	usage, err := monitorBiz.DiskBusiness.GetDiskUsage()
	assert.NoError(t, err)
	assert.NotNil(t, usage)
	assert.Greater(t, len(usage), 0)
}

func TestProcessBusiness_GetTopProcesses(t *testing.T) {
	processes, err := monitorBiz.ProcessBusiness.GetTopProcesses("cpu", 5)
	assert.NoError(t, err)
	assert.NotNil(t, processes)
	assert.LessOrEqual(t, len(processes), 5)
}

func TestNetworkBusiness_GetInterfaces(t *testing.T) {
	interfaces, err := monitorBiz.NetworkBusiness.GetInterfaces()
	assert.NoError(t, err)
	assert.NotNil(t, interfaces)
	assert.Greater(t, len(interfaces), 0)
}

func TestSystemBusiness_GetSystemInfo(t *testing.T) {
	info, err := monitorBiz.SystemBusiness.GetSystemInfo()
	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.NotEmpty(t, info.Hostname)
	assert.NotEmpty(t, info.OS)
}

func TestProcessBusiness_FormatProcessOutput(t *testing.T) {
	output := monitorBiz.ProcessBusiness.FormatProcessOutput(nil)
	assert.NotEmpty(t, output)
}

func TestSystemBusiness_FormatSystemInfoOutput(t *testing.T) {
	info, _ := monitorBiz.SystemBusiness.GetSystemInfo()
	output := monitorBiz.SystemBusiness.FormatSystemInfoOutput(info)
	assert.NotEmpty(t, output)
	assert.Contains(t, output, info.Hostname)
}
