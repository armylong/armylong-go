package aliyun

import (
	"context"
	"errors"
	"fmt"
	"time"

	dypnsapi "github.com/alibabacloud-go/dypnsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
	libraryUtils "github.com/armylong/go-library/utils"

	aliyunSdk "github.com/armylong/go-library/service/aliyun"
)

// DypnsapiBusiness
type smsCodeBusiness struct{}

var SmsCodeBusiness = &smsCodeBusiness{}

// SendSmsVerifyCodeRequest 发送短信验证码-请求
type SendSmsVerifyCodeRequest struct {
	PhoneNumber string // 手机号
	ClientIP    string // 客户端IP（限频用）
}

// SendSmsVerifyCodeResponse 发送短信验证码-响应
type SendSmsVerifyCodeResponse struct {
	BizId      string // 发送回执ID
	VerifyCode string // 验证码
}

// 发送短信验证码 https://help.aliyun.com/zh/pnvs/developer-reference/api-dypnsapi-2017-05-25-sendsmsverifycode?spm=5176.11662647.console-base_help.dexternal.1e975a79q2jPsX
func (b *smsCodeBusiness) SendSmsVerifyCode(ctx context.Context, req *SendSmsVerifyCodeRequest) (*SendSmsVerifyCodeResponse, error) {
	if req.PhoneNumber == "" {
		return nil, errors.New("手机号不能为空")
	}
	// 校验手机号格式
	if !libraryUtils.IsPhoneNumberValid(req.PhoneNumber) {
		return nil, errors.New("手机号格式不正确")
	}

	// 校验客户端IP
	if req.ClientIP == "" {
		return nil, errors.New("客户端IP不能为空")
	}

	// IP 限频：同一 IP 每分钟最多 1 次
	ok, err := libraryUtils.CheckLimit("sms:rate:ip:"+req.ClientIP, 1, 1*time.Minute)
	if err != nil {
		return nil, errors.New("系统繁忙，请稍后再试")
	}
	if !ok {
		return nil, errors.New("操作太频繁，请稍后再试")
	}

	// 手机号日限：同一手机号每天最多 10 条
	ok, err = libraryUtils.CheckLimit("sms:rate:phone:"+req.PhoneNumber, 10, 24*time.Hour)
	if err != nil {
		return nil, errors.New("系统繁忙，请稍后再试")
	}
	if !ok {
		return nil, errors.New("今日发送次数已达上限")
	}

	config, err := aliyunSdk.GetConfig(aliyunSdk.EndpointDypnsapi)
	if err != nil {
		return nil, err
	}

	smsClient, err := dypnsapi.NewClient(config)
	if err != nil {
		return nil, err
	}

	// 云渚科技验证平台
	// 云渚科技验证服务
	// 速通互联验证码
	// 速通互联验证平台
	// 速通互联验证服务
	// 恒创联众
	// 恒创联众科技
	// 北京恒创联众
	// 恒锐创岳
	// 恒锐创岳科技
	// 北京恒锐创岳

	// 登录/注册模板 100001     您的验证码为${code}。尊敬的客户，以上验证码${min}分钟内有效，请注意保密，切勿告知他人。
	// 修改绑定手机号模板 100002 尊敬的客户，您正在进行修改手机号操作，您的验证码为${code}。以上验证码${min}分钟内有效，请注意保密，切勿告知他人。
	// 重置密码模板 100003      尊敬的客户，您正在进行重置密码操作，您的验证码为${code}。以上验证码${min}分钟内有效，请注意保密，切勿告知他人。
	// 绑定新手机号模板 100004   尊敬的客户，您正在进行绑定手机号操作，您的验证码为${code}。以上验证码${min}分钟内有效，请注意保密，切勿告知他人。
	// 验证绑定手机号模板 100005 尊敬的客户，您正在验证绑定手机号操作，您的验证码为${code}。以上验证码${min}分钟内有效，请注意保密，切勿告知他人。
	var validTime int64 = 180
	sendReq := &dypnsapi.SendSmsVerifyCodeRequest{
		PhoneNumber:      tea.String(req.PhoneNumber),                                             // 手机号
		CodeLength:       tea.Int64(6),                                                            // 验证码长度 默认4
		ValidTime:        tea.Int64(validTime),                                                    // 验证码有效期 单位：秒 默认300
		SignName:         tea.String("速通互联验证码"),                                                   // 签名名称
		TemplateCode:     tea.String("100001"),                                                    // 模板代码
		TemplateParam:    tea.String(fmt.Sprintf(`{"code":"##code##","min":"%d"}`, validTime/60)), // 模板参数
		DuplicatePolicy:  tea.Int64(1),                                                            // 重复发送策略：1-覆盖处理，2-同时生效 默认1
		Interval:         tea.Int64(60),                                                           // 即多久间隔可以发送一次验证码，用于频控，单位：秒 默认60
		ReturnVerifyCode: tea.Bool(true),                                                          // 是否返回验证码 默认true
		CountryCode:      tea.String("86"),
	}

	resp, err := smsClient.SendSmsVerifyCode(sendReq)
	if err != nil {
		return nil, err
	}

	if resp.Body == nil || resp.Body.Code == nil || tea.StringValue(resp.Body.Code) != "OK" {
		msg := "发送验证码失败"
		if resp.Body != nil && resp.Body.Message != nil {
			msg = tea.StringValue(resp.Body.Message)
		}
		return nil, errors.New(msg)
	}

	return &SendSmsVerifyCodeResponse{
		BizId:      tea.StringValue(resp.Body.Model.BizId),
		VerifyCode: tea.StringValue(resp.Body.Model.VerifyCode),
	}, nil
}

// CheckSmsVerifyCodeRequest 校验短信验证码-请求
type CheckSmsVerifyCodeRequest struct {
	PhoneNumber string // 手机号
	VerifyCode  string // 验证码
}

// 校验短信验证码
func (b *smsCodeBusiness) CheckSmsVerifyCode(ctx context.Context, req *CheckSmsVerifyCodeRequest) (bool, error) {
	if req.PhoneNumber == "" || req.VerifyCode == "" {
		return false, errors.New("手机号和验证码不能为空")
	}

	config, err := aliyunSdk.GetConfig(aliyunSdk.EndpointDypnsapi)
	if err != nil {
		return false, err
	}

	smsClient, err := dypnsapi.NewClient(config)
	if err != nil {
		return false, err
	}

	checkReq := &dypnsapi.CheckSmsVerifyCodeRequest{
		PhoneNumber: tea.String(req.PhoneNumber),
		VerifyCode:  tea.String(req.VerifyCode),
	}

	resp, err := smsClient.CheckSmsVerifyCode(checkReq)
	if err != nil {
		return false, err
	}

	if resp.Body == nil || resp.Body.Code == nil || tea.StringValue(resp.Body.Code) != "OK" {
		return false, nil
	}

	return tea.StringValue(resp.Body.Model.VerifyResult) == "PASS", nil
}
