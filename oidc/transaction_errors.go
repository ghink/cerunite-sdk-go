package oidc

import (
	"context"
	"errors"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// transactionStoreFailure 保留已知的凭证状态结果，并对存储失败进行分类
func transactionStoreFailure(err error, operation string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sdkerrors.ErrInvalidCallback) || errors.Is(err, sdkerrors.ErrDuplicateLoginState) ||
		errors.Is(err, sdkerrors.ErrTooManyPendingLogins) {
		return sdkerrors.WithContext(err, operation)
	}
	return sdkerrors.ErrTransactionStoreUnavailable.WithContext(operation).WithCause(err)
}

// putTransaction 存储私有凭证并记录存储失败的原因
func (c *Client) putTransaction(ctx context.Context, key string, tx Transaction, operation string) error {
	return transactionStoreFailure(c.store.Put(ctx, key, tx), operation)
}

// consumeTransaction 消耗私有凭证并区分缺失与存储不可用
func (c *Client) consumeTransaction(ctx context.Context, key, operation string) (Transaction, error) {
	tx, err := c.store.Consume(ctx, key)
	if err != nil {
		return Transaction{}, transactionStoreFailure(err, operation)
	}
	return tx, nil
}
