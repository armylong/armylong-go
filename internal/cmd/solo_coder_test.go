package cmd

import (
	"flag"
	"fmt"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestSoloCoderSoloCoderUploadFeishuHandler(t *testing.T) {
	flagSet := flag.NewFlagSet("test", flag.ContinueOnError)
	flagSet.String("task_id", "task_0621_212734", "任务id")
	cliCtx := cli.NewContext(nil, flagSet, nil)
	err := SoloCoderUploadTaskHandler(cliCtx)
	fmt.Println(err)
}
