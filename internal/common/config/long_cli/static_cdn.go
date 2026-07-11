package longcli

import (
	"fmt"

	"github.com/armylong/armylong-go/internal/common/config"
)

// LongCliCDNBaseURL Agent二进制CDN基础路径 (没有部署静态服务器的时候, localhost就相当于用当前服务器的静态文件目录)
var LongCliCDNBaseURL = fmt.Sprintf("http://%s/static/long-cli/_index/assets/shell", config.CdnHost)

func BootstrapURL() string {
	return fmt.Sprintf("%s/long-cli-bootstrap.sh", LongCliCDNBaseURL)
}

func AgentBinaryURL(osName, arch string) string {
	return fmt.Sprintf("%s/long-cli-%s-%s", LongCliCDNBaseURL, osName, arch)
}

func AgentBinaryMD5URL(osName, arch string) string {
	return fmt.Sprintf("%s.md5", AgentBinaryURL(osName, arch))
}
