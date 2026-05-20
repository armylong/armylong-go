package cmd

import (
	"context"
	"fmt"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestCoding700UploadTaskDataHandler(t *testing.T) {
	cliCtx := &cli.Context{
		Context: context.Background(),
	}
	Coding700UploadTaskDataHandler(cliCtx)
}

func TestGetRepoRecord(t *testing.T) {
	cliCtx := &cli.Context{
		Context: context.Background(),
	}
	ret, err := Coding700GetRepoRecord(cliCtx.Context, `https://github.com/armylong/20260516-01`)
	fmt.Println(ret, err)
}

func TestGetPromptRecord(t *testing.T) {
	cliCtx := &cli.Context{
		Context: context.Background(),
	}
	ret, err := Coding700GetPromptRecord(cliCtx.Context, `recvjQynRX9hqm`, 2)
	fmt.Println(ret, err)
}

func TestGetRolloutRecord(t *testing.T) {
	cliCtx := &cli.Context{
		Context: context.Background(),
	}
	ret, err := Coding700GetRolloutRecord(cliCtx.Context, `recvjSJmvzjwn1`, 1)
	fmt.Println(ret, err)
}

func TestFormatJsonFile(t *testing.T) {
	cliCtx := &cli.Context{
		Context: context.Background(),
	}
	ret, err := Coding700FormatJsonFile(cliCtx.Context, `/Users/zhangzelong/works/coding700/05191`)
	fmt.Println(ret, err)
}
