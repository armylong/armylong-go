package work

import (
	"context"
	"fmt"
	"testing"
)

var ctx = context.Background()

func TestDownloadWorks(t *testing.T) {
	WorkHome := `/root/works/doubao_testing`
	DownloadWorkBusiness = &downloadWorkBusiness{
		WorkHome: WorkHome,
	}
	err := DownloadWorkBusiness.DownloadWorks(context.Background())
	fmt.Println(err)
}
