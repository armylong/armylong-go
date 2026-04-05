package work

import (
	"context"
	"fmt"
	"testing"
)

var ctx = context.Background()

func TestDownloadWorks(t *testing.T) {
	WorkHome := `/root/works/doubao_testing`
	DownloadBusiness = &downloadBusiness{
		WorkHome: WorkHome,
	}
	err := DownloadBusiness.DownloadWorks(context.Background())
	fmt.Println(err)
}
