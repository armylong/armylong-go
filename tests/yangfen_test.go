package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	yangfenBiz "github.com/armylong/armylong-go/internal/business/yangfen"
	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
	"github.com/stretchr/testify/assert"
)

func TestYangfenRechargeInvalidAmount(t *testing.T) {
	uid := fmt.Sprintf("test_invalid_%d", time.Now().UnixNano())
	err := yangfenBiz.YangfenBusiness.Recharge(context.Background(), uid, -10, 86400)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "大于0")
}

func TestYangfenConsumeInvalidAmount(t *testing.T) {
	err := yangfenBiz.YangfenBusiness.Consume(context.Background(), "any_uid", -5)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "大于0")
}

func TestYangfenTransferInvalidAmount(t *testing.T) {
	err := yangfenBiz.YangfenBusiness.Transfer(context.Background(), "a", "b", -1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "大于0")
}

func TestYangfenTransferToSelf(t *testing.T) {
	uid := fmt.Sprintf("test_self_%d", time.Now().UnixNano())
	err := yangfenBiz.YangfenBusiness.Transfer(context.Background(), uid, uid, 50)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "不能转给自己")
}

func TestYangfenGetBalanceNonExist(t *testing.T) {
	balance, err := yangfenBiz.YangfenBusiness.GetBalance(context.Background(), "non_exist_uid_xyz")
	assert.NoError(t, err)
	assert.Equal(t, 0, balance)
}

func TestYangfenRefundNonExistTx(t *testing.T) {
	err := yangfenBiz.YangfenBusiness.Refund(context.Background(), "any_uid", "non_exist_tx_id")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "交易记录不存在")
}

func TestYangfenBizTxTypeConstants(t *testing.T) {
	assert.Equal(t, "recharge", yangfenModel.TxTypeRecharge)
	assert.Equal(t, "consume", yangfenModel.TxTypeConsume)
	assert.Equal(t, "transfer_out", yangfenModel.TxTypeTransferOut)
	assert.Equal(t, "transfer_in", yangfenModel.TxTypeTransferIn)
	assert.Equal(t, "refund", yangfenModel.TxTypeRefund)
}
