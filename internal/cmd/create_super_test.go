package cmd

import (
	"flag"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestCreateSuper(t *testing.T) {
	app := &cli.App{}
	flagSet := flag.NewFlagSet("test", flag.ContinueOnError)
	flagSet.Parse([]string{"13263371860", "zzl@123"})
	ctx := cli.NewContext(app, flagSet, nil)

	err := CreateSuperHandler(ctx)
	if err != nil {
		t.Errorf("创建超管失败: %v", err)
	}
}
