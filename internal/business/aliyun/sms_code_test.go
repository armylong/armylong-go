package aliyun

import (
	"context"
	"os"
	"testing"
)

var ctx = context.Background()

func skipIfNoCredential(t *testing.T) {
	if os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_ID") == "" || os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET") == "" {
		t.Skip("跳过：未设置阿里云凭证环境变量")
	}
}

func TestSendSmsVerifyCode(t *testing.T) {
	skipIfNoCredential(t)

	req := &SendSmsVerifyCodeRequest{
		PhoneNumber: "13263371860",
		ClientIP:    "127.0.0.322",
	}
	resp, err := SmsCodeBusiness.SendSmsVerifyCode(ctx, req)
	if err != nil {
		t.Fatalf("SendSmsVerifyCode failed: %v", err)
	}
	if resp == nil || resp.BizId == "" {
		t.Fatalf("SendSmsVerifyCode failed: bizId is empty")
	}
	t.Logf("SendSmsVerifyCode success: bizId=%s, code=%s", resp.BizId, resp.VerifyCode)
}

func TestCheckSmsVerifyCode(t *testing.T) {
	skipIfNoCredential(t)

	req := &CheckSmsVerifyCodeRequest{
		PhoneNumber: "13263371860",
		VerifyCode:  "499115",
	}
	isSuccess, err := SmsCodeBusiness.CheckSmsVerifyCode(ctx, req)
	if err != nil {
		t.Fatalf("CheckSmsVerifyCode failed: %v", err)
	}
	if !isSuccess {
		t.Fatalf("CheckSmsVerifyCode failed: verifyCode is not success")
	}
	t.Logf("CheckSmsVerifyCode success: verifyCode=%s", req.VerifyCode)
}
