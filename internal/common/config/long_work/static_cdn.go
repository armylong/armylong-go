package longwork

import (
	"fmt"

	"github.com/armylong/armylong-go/internal/common/config"
)

// LongWorkCDNBaseURL Agent工作CDN基础路径
var LongWorkCDNBaseURL = fmt.Sprintf("http://%s/static/long-work/_index/assets/works", config.CdnHost)
