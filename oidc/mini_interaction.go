package oidc

import (
	"context"
	"slices"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// MiniInteractionInput 提供本地联系验证或确认步骤
type MiniInteractionInput struct {
	// Action 选择明确的关联操作
	Action string `json:"action"`
	// Identifier 提供待验证的联系信息
	Identifier string `json:"identifier,omitempty"`
	// ChallengeID 标识联系人或多因素认证质询
	ChallengeID string `json:"challenge_id,omitempty"`
	// Code 提供一次性验证凭证
	Code string `json:"code,omitempty"`
	// ConfirmationToken 绑定显式关联选项
	ConfirmationToken string `json:"confirmation_token,omitempty"`
}

// MiniInteractionBranding 描述应用的展示和策略链接
type MiniInteractionBranding struct {
	// DisplayName 包含显示给用户的默认名称
	DisplayName string `json:"display_name,omitempty"`
	// DisplayNameI18n 将语言标签映射到翻译后的品牌名称
	DisplayNameI18n map[string]string `json:"display_name_i18n,omitempty"`
	// LogoURL 定位应用标志
	LogoURL string `json:"logo_url,omitempty"`
	// DarkLogoURL 定位深色背景下的徽标变体
	DarkLogoURL string `json:"dark_logo_url,omitempty"`
	// TermsURL 定位服务条款
	TermsURL string `json:"terms_url,omitempty"`
	// PrivacyURL 定位隐私政策
	PrivacyURL string `json:"privacy_url,omitempty"`
}

// MiniInteraction 包含已验证的本地关联步骤和确认元数据
type MiniInteraction struct {
	// Status 报告本地关联准备情况
	Status string `json:"status"`
	// Step 选择下一个所需的互动
	Step string `json:"step,omitempty"`
	// Identifier 标识已验证或请求的联系人
	Identifier string `json:"identifier,omitempty"`
	// ChallengeID 标识待处理的验证质询
	ChallengeID string `json:"challenge_id,omitempty"`
	// ConfirmationToken 绑定显式关联选项
	ConfirmationToken string `json:"confirmation_token,omitempty"`
	// Platform 标识平台身份提供方
	Platform string `json:"platform,omitempty"`
	// Scopes 列出请求的身份权限
	Scopes []string `json:"scopes,omitempty"`
	// Client 包含请求的应用元数据
	Client struct {
		// ID 标识请求的应用程序
		ID string `json:"client_id"`
		// Name 包含默认应用名称
		Name string `json:"name"`
		// NameI18n 包含翻译后的应用名称
		NameI18n map[string]string `json:"name_i18n"`
		// Branding 在提供时包含应用的界面和策略链接
		Branding *MiniInteractionBranding `json:"branding,omitempty"`
	} `json:"client"`
	// Account 包含用于关联的选定账号
	Account *struct {
		// UID 标识选定的账号
		UID string `json:"uid"`
		// DisplayName 包含所选账号显示名称
		DisplayName string `json:"display_name"`
	} `json:"account,omitempty"`
}

// validateMiniInteractionInput 检查请求步骤对应的字段组合
func validateMiniInteractionInput(input MiniInteractionInput) error {
	var matches bool

	// 每种交互动作只接受对应的身份、验证码或二次验证字段
	switch input.Action {
	case "inspect", "restart":
		matches = input.Identifier == "" && input.ChallengeID == "" && input.Code == "" && input.ConfirmationToken == ""
	case "send_code":
		matches = input.Identifier != "" && input.ChallengeID == "" && input.Code == "" && input.ConfirmationToken == ""
	case "verify_code":
		matches = input.Identifier == "" && miniToken(input.ChallengeID) && len(input.Code) == 6 && input.ConfirmationToken == ""
	case "verify_mfa":
		matches = input.Identifier == "" && input.ChallengeID == "" && input.Code != "" && input.ConfirmationToken == ""
	case "confirm_link", "confirm_create":
		matches = input.Identifier == "" && input.ChallengeID == "" && input.Code == "" && miniToken(input.ConfirmationToken)
	default:
		return sdkerrors.ErrInvalidMiniInteractionInput.WithContext("mini_interaction.action")
	}
	if !matches || len(input.Identifier) > 254 || len(input.Code) > 32 {
		return sdkerrors.ErrInvalidMiniInteractionInput.WithContext("mini_interaction.input")
	}
	return nil
}

// Interaction 验证联系方式凭证，并处理用户明确选择的账号关联操作
// 与轮询、取消及其向签发方发起的请求串行执行
func (f *MiniLogin) Interaction(ctx context.Context, input MiniInteractionInput) (*MiniInteraction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.valid() {
		f.forget()
		return nil, sdkerrors.ErrInvalidMiniLogin.WithContext("mini_interaction.state")
	}

	if err := validateMiniInteractionInput(input); err != nil {
		return nil, err
	}

	body := struct {
		miniProof
		MiniInteractionInput
	}{f.proof(), input}
	var result MiniInteraction

	if err := f.client.miniRequest(ctx, "/native/v1/interaction", body, &result); err != nil {
		return nil, f.nativeFailure(err)
	}

	if result.Status == "ready" {
		f.info.Status = "ready"
		return &result, nil
	}

	// 在确认关联之前，先验证待定的选项
	if result.Status != "pending" ||
		!slices.Contains([]string{"contact_required", "code_required", "mfa_required", "confirm_link", "confirm_create"}, result.Step) ||
		len(result.Identifier) > 254 {
		return nil, sdkerrors.ErrInvalidMiniResponse.WithContext("mini_interaction.response")
	}

	if (result.Step == "confirm_link" || result.Step == "confirm_create") && (!miniToken(result.ConfirmationToken) || result.Identifier == "") {
		return nil, sdkerrors.ErrInvalidMiniResponse.WithContext("mini_interaction.response")
	}

	if result.Step == "confirm_create" && result.Account != nil {
		return nil, sdkerrors.ErrInvalidMiniResponse.WithContext("mini_interaction.response")
	}

	return &result, nil
}
