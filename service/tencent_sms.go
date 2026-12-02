package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	tc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

func SendTencentSMS(ctx context.Context, s common.SMSSettings, p model.PhoneProof) error {
	creds := tc.NewTokenCredential(os.Getenv("TENCENTCLOUD_SECRET_ID"), os.Getenv("TENCENTCLOUD_SECRET_KEY"), os.Getenv("TENCENTCLOUD_SESSION_TOKEN"))
	client, err := sms.NewClient(creds, s.Region, profile.NewClientProfile())
	if err != nil {
		return err
	}
	req := sms.NewSendSmsRequest()
	req.SmsSdkAppId = &s.AppID
	req.SignName = &s.Sign
	req.TemplateId = tc.StringPtr(s.Templates[p.Purpose])
	req.PhoneNumberSet = tc.StringPtrs([]string{p.Phone})
	req.TemplateParamSet = tc.StringPtrs([]string{p.Code})
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	resp, err := client.SendSmsWithContext(ctx, req)
	if err != nil || resp == nil || resp.Response == nil {
		return errors.New("腾讯云短信请求失败")
	}
	r := resp.Response
	if len(r.SendStatusSet) != 1 || r.SendStatusSet[0] == nil || r.SendStatusSet[0].Code == nil || *r.SendStatusSet[0].Code != "Ok" {
		id := ""
		if r.RequestId != nil {
			id = *r.RequestId
		}
		return fmt.Errorf("腾讯云短信未受理 RequestId=%s", id)
	}
	return nil
}
