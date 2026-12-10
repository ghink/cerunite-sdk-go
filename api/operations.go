// Code generated from the API contract. DO NOT EDIT.

// 以下操作与 TypeScript SDK 注册的 API 操作保持一致

package api

// Operation 标识已注册的 JSON API 操作
type Operation string

// Payload 表示操作传递请求正文或结果的方式
type Payload string

const (
	// PayloadNone 表示操作没有请求正文
	PayloadNone Payload = "none"
	// PayloadJSON 表示 JSON 请求正文或按统一格式封装的 JSON 结果
	PayloadJSON Payload = "json"
	// PayloadBinary 表示直接上传或下载二进制数据
	PayloadBinary Payload = "binary"
)

// Definition 定义操作的 HTTP 方法、路径模板和载荷类型
type Definition struct {
	// Method 指定注册的 HTTP 请求方法
	Method string
	// Path 保存注册的参数化路径模板
	Path string
	// Request 指定请求正文的传递方式
	Request Payload
	// Response 指定响应结果的传递方式
	Response Payload
}

// OpGetPublicConfig 标识 getPublicConfig 操作
const OpGetPublicConfig Operation = "getPublicConfig"

// OpGetAuthSession 标识 getAuthSession 操作
const OpGetAuthSession Operation = "getAuthSession"

// OpPostDeviceClaim 标识 postDeviceClaim 操作
const OpPostDeviceClaim Operation = "postDeviceClaim"

// OpGetDeviceInteractionByID 标识 getDeviceInteractionById 操作
const OpGetDeviceInteractionByID Operation = "getDeviceInteractionById"

// OpPostDeviceInteractionByID 标识 postDeviceInteractionById 操作
const OpPostDeviceInteractionByID Operation = "postDeviceInteractionById"

// OpPostAuthCode 标识 postAuthCode 操作
const OpPostAuthCode Operation = "postAuthCode"

// OpPostAuthRegister 标识 postAuthRegister 操作
const OpPostAuthRegister Operation = "postAuthRegister"

// OpPostAuthLogin 标识 postAuthLogin 操作
const OpPostAuthLogin Operation = "postAuthLogin"

// OpPostAuthLink 标识 postAuthLink 操作
const OpPostAuthLink Operation = "postAuthLink"

// OpPostAuthLinkInspect 标识 postAuthLinkInspect 操作
const OpPostAuthLinkInspect Operation = "postAuthLinkInspect"

// OpPostAuthLinkComplete 标识 postAuthLinkComplete 操作
const OpPostAuthLinkComplete Operation = "postAuthLinkComplete"

// OpPostAuthPasswordComplete 标识 postAuthPasswordComplete 操作
const OpPostAuthPasswordComplete Operation = "postAuthPasswordComplete"

// OpPostAuthCodeLogin 标识 postAuthCodeLogin 操作
const OpPostAuthCodeLogin Operation = "postAuthCodeLogin"

// OpPostAuthMFA 标识 postAuthMfa 操作
const OpPostAuthMFA Operation = "postAuthMfa"

// OpPostAuthReset 标识 postAuthReset 操作
const OpPostAuthReset Operation = "postAuthReset"

// OpPostAuthPasskeyBegin 标识 postAuthPasskeyBegin 操作
const OpPostAuthPasskeyBegin Operation = "postAuthPasskeyBegin"

// OpPostAuthPasskeyFinish 标识 postAuthPasskeyFinish 操作
const OpPostAuthPasskeyFinish Operation = "postAuthPasskeyFinish"

// OpPostAuthLogout 标识 postAuthLogout 操作
const OpPostAuthLogout Operation = "postAuthLogout"

// OpPostAuthReauth 标识 postAuthReauth 操作
const OpPostAuthReauth Operation = "postAuthReauth"

// OpPostAuthReauthCode 标识 postAuthReauthCode 操作
const OpPostAuthReauthCode Operation = "postAuthReauthCode"

// OpGetAccountPersonalTokens 标识 getAccountPersonalTokens 操作
const OpGetAccountPersonalTokens Operation = "getAccountPersonalTokens"

// OpPostAccountPersonalTokens 标识 postAccountPersonalTokens 操作
const OpPostAccountPersonalTokens Operation = "postAccountPersonalTokens"

// OpPostAccountPersonalTokensByIDRotate 标识 postAccountPersonalTokensByIdRotate 操作
const OpPostAccountPersonalTokensByIDRotate Operation = "postAccountPersonalTokensByIdRotate"

// OpDeleteAccountPersonalTokensByID 标识 deleteAccountPersonalTokensById 操作
const OpDeleteAccountPersonalTokensByID Operation = "deleteAccountPersonalTokensById"

// OpPatchAccountProfile 标识 patchAccountProfile 操作
const OpPatchAccountProfile Operation = "patchAccountProfile"

// OpPostAccountAvatar 标识 postAccountAvatar 操作
const OpPostAccountAvatar Operation = "postAccountAvatar"

// OpDeleteAccountAvatar 标识 deleteAccountAvatar 操作
const OpDeleteAccountAvatar Operation = "deleteAccountAvatar"

// OpPostAccountPassword 标识 postAccountPassword 操作
const OpPostAccountPassword Operation = "postAccountPassword"

// OpPostAccountRecoveryCodes 标识 postAccountRecoveryCodes 操作
const OpPostAccountRecoveryCodes Operation = "postAccountRecoveryCodes"

// OpGetAccountDeletionRequest 标识 getAccountDeletionRequest 操作
const OpGetAccountDeletionRequest Operation = "getAccountDeletionRequest"

// OpPostAccountDeletionRequest 标识 postAccountDeletionRequest 操作
const OpPostAccountDeletionRequest Operation = "postAccountDeletionRequest"

// OpPostAccountDeletionRequestByIDWithdraw 标识 postAccountDeletionRequestByIdWithdraw 操作
const OpPostAccountDeletionRequestByIDWithdraw Operation = "postAccountDeletionRequestByIdWithdraw"

// OpGetAccountSessions 标识 getAccountSessions 操作
const OpGetAccountSessions Operation = "getAccountSessions"

// OpDeleteAccountSessionsByID 标识 deleteAccountSessionsById 操作
const OpDeleteAccountSessionsByID Operation = "deleteAccountSessionsById"

// OpPostAccountLogoutAll 标识 postAccountLogoutAll 操作
const OpPostAccountLogoutAll Operation = "postAccountLogoutAll"

// OpPostAccountContactCode 标识 postAccountContactCode 操作
const OpPostAccountContactCode Operation = "postAccountContactCode"

// OpPostAccountContact 标识 postAccountContact 操作
const OpPostAccountContact Operation = "postAccountContact"

// OpPostAccountTOTPBegin 标识 postAccountTotpBegin 操作
const OpPostAccountTOTPBegin Operation = "postAccountTotpBegin"

// OpPostAccountTOTPConfirm 标识 postAccountTotpConfirm 操作
const OpPostAccountTOTPConfirm Operation = "postAccountTotpConfirm"

// OpPostAccountTOTPDisable 标识 postAccountTotpDisable 操作
const OpPostAccountTOTPDisable Operation = "postAccountTotpDisable"

// OpGetAccountPasskeys 标识 getAccountPasskeys 操作
const OpGetAccountPasskeys Operation = "getAccountPasskeys"

// OpPostAccountPasskeysBegin 标识 postAccountPasskeysBegin 操作
const OpPostAccountPasskeysBegin Operation = "postAccountPasskeysBegin"

// OpPostAccountPasskeysFinish 标识 postAccountPasskeysFinish 操作
const OpPostAccountPasskeysFinish Operation = "postAccountPasskeysFinish"

// OpDeleteAccountPasskeysByID 标识 deleteAccountPasskeysById 操作
const OpDeleteAccountPasskeysByID Operation = "deleteAccountPasskeysById"

// OpGetAccountIdentities 标识 getAccountIdentities 操作
const OpGetAccountIdentities Operation = "getAccountIdentities"

// OpDeleteAccountIdentitiesByID 标识 deleteAccountIdentitiesById 操作
const OpDeleteAccountIdentitiesByID Operation = "deleteAccountIdentitiesById"

// OpGetAccountApps 标识 getAccountApps 操作
const OpGetAccountApps Operation = "getAccountApps"

// OpDeleteAccountAppsByID 标识 deleteAccountAppsById 操作
const OpDeleteAccountAppsByID Operation = "deleteAccountAppsById"

// OpGetOIDCInteractionByID 标识 getOidcInteractionById 操作
const OpGetOIDCInteractionByID Operation = "getOidcInteractionById"

// OpPostOIDCInteractionByID 标识 postOidcInteractionById 操作
const OpPostOIDCInteractionByID Operation = "postOidcInteractionById"

// OpGetAdminAuthSession 标识 getAdminAuthSession 操作
const OpGetAdminAuthSession Operation = "getAdminAuthSession"

// OpPostAdminAuthElevate 标识 postAdminAuthElevate 操作
const OpPostAdminAuthElevate Operation = "postAdminAuthElevate"

// OpPostAdminAuthTOTP 标识 postAdminAuthTotp 操作
const OpPostAdminAuthTOTP Operation = "postAdminAuthTotp"

// OpPostAdminAuthPasskeyBegin 标识 postAdminAuthPasskeyBegin 操作
const OpPostAdminAuthPasskeyBegin Operation = "postAdminAuthPasskeyBegin"

// OpPostAdminAuthPasskeyFinish 标识 postAdminAuthPasskeyFinish 操作
const OpPostAdminAuthPasskeyFinish Operation = "postAdminAuthPasskeyFinish"

// OpPostAdminAuthLogout 标识 postAdminAuthLogout 操作
const OpPostAdminAuthLogout Operation = "postAdminAuthLogout"

// OpPostAdminAuthReauth 标识 postAdminAuthReauth 操作
const OpPostAdminAuthReauth Operation = "postAdminAuthReauth"

// OpPostAdminAuthReauthCode 标识 postAdminAuthReauthCode 操作
const OpPostAdminAuthReauthCode Operation = "postAdminAuthReauthCode"

// OpGetAdminManagementCredentials 标识 getAdminManagementCredentials 操作
const OpGetAdminManagementCredentials Operation = "getAdminManagementCredentials"

// OpPostAdminManagementCredentials 标识 postAdminManagementCredentials 操作
const OpPostAdminManagementCredentials Operation = "postAdminManagementCredentials"

// OpPostAdminManagementCredentialsByIDRotate 标识 postAdminManagementCredentialsByIdRotate 操作
const OpPostAdminManagementCredentialsByIDRotate Operation = "postAdminManagementCredentialsByIdRotate"

// OpDeleteAdminManagementCredentialsByID 标识 deleteAdminManagementCredentialsById 操作
const OpDeleteAdminManagementCredentialsByID Operation = "deleteAdminManagementCredentialsById"

// OpGetAdminStats 标识 getAdminStats 操作
const OpGetAdminStats Operation = "getAdminStats"

// OpGetAdminMiniPrograms 标识 getAdminMiniPrograms 操作
const OpGetAdminMiniPrograms Operation = "getAdminMiniPrograms"

// OpPostAdminMiniPrograms 标识 postAdminMiniPrograms 操作
const OpPostAdminMiniPrograms Operation = "postAdminMiniPrograms"

// OpPostAdminMiniProgramsByIDAuthorize 标识 postAdminMiniProgramsByIdAuthorize 操作
const OpPostAdminMiniProgramsByIDAuthorize Operation = "postAdminMiniProgramsByIdAuthorize"

// OpPostAdminMiniProgramsByIDActivate 标识 postAdminMiniProgramsByIdActivate 操作
const OpPostAdminMiniProgramsByIDActivate Operation = "postAdminMiniProgramsByIdActivate"

// OpPostAdminMiniProgramsByIDDisconnect 标识 postAdminMiniProgramsByIdDisconnect 操作
const OpPostAdminMiniProgramsByIDDisconnect Operation = "postAdminMiniProgramsByIdDisconnect"

// OpDeleteAdminMiniProgramsByID 标识 deleteAdminMiniProgramsById 操作
const OpDeleteAdminMiniProgramsByID Operation = "deleteAdminMiniProgramsById"

// OpGetAdminSigningKeys 标识 getAdminSigningKeys 操作
const OpGetAdminSigningKeys Operation = "getAdminSigningKeys"

// OpPostAdminSigningKeysReload 标识 postAdminSigningKeysReload 操作
const OpPostAdminSigningKeysReload Operation = "postAdminSigningKeysReload"

// OpGetAdminInvitations 标识 getAdminInvitations 操作
const OpGetAdminInvitations Operation = "getAdminInvitations"

// OpPostAdminInvitations 标识 postAdminInvitations 操作
const OpPostAdminInvitations Operation = "postAdminInvitations"

// OpDeleteAdminInvitationsByID 标识 deleteAdminInvitationsById 操作
const OpDeleteAdminInvitationsByID Operation = "deleteAdminInvitationsById"

// OpPostAdminUsersByUIDPasswordLink 标识 postAdminUsersByUidPasswordLink 操作
const OpPostAdminUsersByUIDPasswordLink Operation = "postAdminUsersByUidPasswordLink"

// OpGetAdminPlatforms 标识 getAdminPlatforms 操作
const OpGetAdminPlatforms Operation = "getAdminPlatforms"

// OpPostAdminPlatforms 标识 postAdminPlatforms 操作
const OpPostAdminPlatforms Operation = "postAdminPlatforms"

// OpPatchAdminPlatformsByID 标识 patchAdminPlatformsById 操作
const OpPatchAdminPlatformsByID Operation = "patchAdminPlatformsById"

// OpDeleteAdminPlatformsByID 标识 deleteAdminPlatformsById 操作
const OpDeleteAdminPlatformsByID Operation = "deleteAdminPlatformsById"

// OpGetAdminConnectors 标识 getAdminConnectors 操作
const OpGetAdminConnectors Operation = "getAdminConnectors"

// OpPostAdminConnectors 标识 postAdminConnectors 操作
const OpPostAdminConnectors Operation = "postAdminConnectors"

// OpPatchAdminConnectorsByID 标识 patchAdminConnectorsById 操作
const OpPatchAdminConnectorsByID Operation = "patchAdminConnectorsById"

// OpDeleteAdminConnectorsByID 标识 deleteAdminConnectorsById 操作
const OpDeleteAdminConnectorsByID Operation = "deleteAdminConnectorsById"

// OpPostAdminConnectorsByIDTest 标识 postAdminConnectorsByIdTest 操作
const OpPostAdminConnectorsByIDTest Operation = "postAdminConnectorsByIdTest"

// OpGetAdminDeliveries 标识 getAdminDeliveries 操作
const OpGetAdminDeliveries Operation = "getAdminDeliveries"

// OpPostAdminDeliveriesByIDRetry 标识 postAdminDeliveriesByIdRetry 操作
const OpPostAdminDeliveriesByIDRetry Operation = "postAdminDeliveriesByIdRetry"

// OpPostAdminNotificationsTest 标识 postAdminNotificationsTest 操作
const OpPostAdminNotificationsTest Operation = "postAdminNotificationsTest"

// OpPostAdminNotificationsSMSTest 标识 postAdminNotificationsSmsTest 操作
const OpPostAdminNotificationsSMSTest Operation = "postAdminNotificationsSmsTest"

// OpGetAdminSettings 标识 getAdminSettings 操作
const OpGetAdminSettings Operation = "getAdminSettings"

// OpGetAdminDynamicClients 标识 getAdminDynamicClients 操作
const OpGetAdminDynamicClients Operation = "getAdminDynamicClients"

// OpPatchAdminDynamicClientsByID 标识 patchAdminDynamicClientsById 操作
const OpPatchAdminDynamicClientsByID Operation = "patchAdminDynamicClientsById"

// OpDeleteAdminDynamicClientsByID 标识 deleteAdminDynamicClientsById 操作
const OpDeleteAdminDynamicClientsByID Operation = "deleteAdminDynamicClientsById"

// OpPatchAdminSettings 标识 patchAdminSettings 操作
const OpPatchAdminSettings Operation = "patchAdminSettings"

// OpPostAdminSecurityUnlock 标识 postAdminSecurityUnlock 操作
const OpPostAdminSecurityUnlock Operation = "postAdminSecurityUnlock"

// OpGetAdminUsersByUIDLockout 标识 getAdminUsersByUidLockout 操作
const OpGetAdminUsersByUIDLockout Operation = "getAdminUsersByUidLockout"

// OpGetAdminUsers 标识 getAdminUsers 操作
const OpGetAdminUsers Operation = "getAdminUsers"

// OpGetAdminDeletionRequests 标识 getAdminDeletionRequests 操作
const OpGetAdminDeletionRequests Operation = "getAdminDeletionRequests"

// OpPostAdminUsersByUIDDeletionRequestsByIDReview 标识 postAdminUsersByUidDeletionRequestsByIdReview 操作
const OpPostAdminUsersByUIDDeletionRequestsByIDReview Operation = "postAdminUsersByUidDeletionRequestsByIdReview"

// OpPostAdminUsers 标识 postAdminUsers 操作
const OpPostAdminUsers Operation = "postAdminUsers"

// OpGetAdminUsersByUID 标识 getAdminUsersByUid 操作
const OpGetAdminUsersByUID Operation = "getAdminUsersByUid"

// OpGetAdminUsersByUIDSessions 标识 getAdminUsersByUidSessions 操作
const OpGetAdminUsersByUIDSessions Operation = "getAdminUsersByUidSessions"

// OpGetAdminUsersByUIDApps 标识 getAdminUsersByUidApps 操作
const OpGetAdminUsersByUIDApps Operation = "getAdminUsersByUidApps"

// OpGetAdminUsersByUIDIdentities 标识 getAdminUsersByUidIdentities 操作
const OpGetAdminUsersByUIDIdentities Operation = "getAdminUsersByUidIdentities"

// OpPostAdminUsersByUIDAvatar 标识 postAdminUsersByUidAvatar 操作
const OpPostAdminUsersByUIDAvatar Operation = "postAdminUsersByUidAvatar"

// OpDeleteAdminUsersByUIDAvatar 标识 deleteAdminUsersByUidAvatar 操作
const OpDeleteAdminUsersByUIDAvatar Operation = "deleteAdminUsersByUidAvatar"

// OpGetAdminUsersByUIDAudit 标识 getAdminUsersByUidAudit 操作
const OpGetAdminUsersByUIDAudit Operation = "getAdminUsersByUidAudit"

// OpGetAdminUsersByUIDImpersonations 标识 getAdminUsersByUidImpersonations 操作
const OpGetAdminUsersByUIDImpersonations Operation = "getAdminUsersByUidImpersonations"

// OpPostAdminUsersByUIDImpersonations 标识 postAdminUsersByUidImpersonations 操作
const OpPostAdminUsersByUIDImpersonations Operation = "postAdminUsersByUidImpersonations"

// OpDeleteAdminUsersByUIDImpersonationsByID 标识 deleteAdminUsersByUidImpersonationsById 操作
const OpDeleteAdminUsersByUIDImpersonationsByID Operation = "deleteAdminUsersByUidImpersonationsById"

// OpDeleteAdminUsersByUID 标识 deleteAdminUsersByUid 操作
const OpDeleteAdminUsersByUID Operation = "deleteAdminUsersByUid"

// OpPostAdminUsersByUIDTemporaryPassword 标识 postAdminUsersByUidTemporaryPassword 操作
const OpPostAdminUsersByUIDTemporaryPassword Operation = "postAdminUsersByUidTemporaryPassword"

// OpDeleteAdminUsersByUIDTemporaryPassword 标识 deleteAdminUsersByUidTemporaryPassword 操作
const OpDeleteAdminUsersByUIDTemporaryPassword Operation = "deleteAdminUsersByUidTemporaryPassword"

// OpPostAdminUsersByUIDTOTPPause 标识 postAdminUsersByUidTotpPause 操作
const OpPostAdminUsersByUIDTOTPPause Operation = "postAdminUsersByUidTotpPause"

// OpDeleteAdminUsersByUIDTOTPPause 标识 deleteAdminUsersByUidTotpPause 操作
const OpDeleteAdminUsersByUIDTOTPPause Operation = "deleteAdminUsersByUidTotpPause"

// OpPostAdminUsersByUIDPassword 标识 postAdminUsersByUidPassword 操作
const OpPostAdminUsersByUIDPassword Operation = "postAdminUsersByUidPassword"

// OpPostAdminUsersByUIDLogoutAll 标识 postAdminUsersByUidLogoutAll 操作
const OpPostAdminUsersByUIDLogoutAll Operation = "postAdminUsersByUidLogoutAll"

// OpDeleteAdminUsersByUIDIdentitiesByID 标识 deleteAdminUsersByUidIdentitiesById 操作
const OpDeleteAdminUsersByUIDIdentitiesByID Operation = "deleteAdminUsersByUidIdentitiesById"

// OpDeleteAdminUsersByUIDSessionsByID 标识 deleteAdminUsersByUidSessionsById 操作
const OpDeleteAdminUsersByUIDSessionsByID Operation = "deleteAdminUsersByUidSessionsById"

// OpDeleteAdminUsersByUIDAppsByID 标识 deleteAdminUsersByUidAppsById 操作
const OpDeleteAdminUsersByUIDAppsByID Operation = "deleteAdminUsersByUidAppsById"

// OpDeleteAdminUsersByUIDFactorsByKind 标识 deleteAdminUsersByUidFactorsByKind 操作
const OpDeleteAdminUsersByUIDFactorsByKind Operation = "deleteAdminUsersByUidFactorsByKind"

// OpDeleteAdminUsersByUIDFactorsByKindByID 标识 deleteAdminUsersByUidFactorsByKindById 操作
const OpDeleteAdminUsersByUIDFactorsByKindByID Operation = "deleteAdminUsersByUidFactorsByKindById"

// OpPatchAdminUsersByUID 标识 patchAdminUsersByUid 操作
const OpPatchAdminUsersByUID Operation = "patchAdminUsersByUid"

// OpGetAdminClients 标识 getAdminClients 操作
const OpGetAdminClients Operation = "getAdminClients"

// OpGetAdminClientsByIDMiniPrograms 标识 getAdminClientsByIdMiniPrograms 操作
const OpGetAdminClientsByIDMiniPrograms Operation = "getAdminClientsByIdMiniPrograms"

// OpPostAdminClientsByIDMiniProgramsDirect 标识 postAdminClientsByIdMiniProgramsDirect 操作
const OpPostAdminClientsByIDMiniProgramsDirect Operation = "postAdminClientsByIdMiniProgramsDirect"

// OpGetAdminClientsByID 标识 getAdminClientsById 操作
const OpGetAdminClientsByID Operation = "getAdminClientsById"

// OpGetAdminClientsByIDLogoutDeliveries 标识 getAdminClientsByIdLogoutDeliveries 操作
const OpGetAdminClientsByIDLogoutDeliveries Operation = "getAdminClientsByIdLogoutDeliveries"

// OpPostAdminClients 标识 postAdminClients 操作
const OpPostAdminClients Operation = "postAdminClients"

// OpPatchAdminClientsByID 标识 patchAdminClientsById 操作
const OpPatchAdminClientsByID Operation = "patchAdminClientsById"

// OpPostAdminClientsByIDRotateSecret 标识 postAdminClientsByIdRotateSecret 操作
const OpPostAdminClientsByIDRotateSecret Operation = "postAdminClientsByIdRotateSecret"

// OpDeleteAdminClientsByID 标识 deleteAdminClientsById 操作
const OpDeleteAdminClientsByID Operation = "deleteAdminClientsById"

// OpGetAdminAudit 标识 getAdminAudit 操作
const OpGetAdminAudit Operation = "getAdminAudit"

// OpGetAdminAuditEvents 标识 getAdminAuditEvents 操作
const OpGetAdminAuditEvents Operation = "getAdminAuditEvents"

// OpGetAdminAuditExport 标识 getAdminAuditExport 操作
const OpGetAdminAuditExport Operation = "getAdminAuditExport"

// OpGetAdminAuditByID 标识 getAdminAuditById 操作
const OpGetAdminAuditByID Operation = "getAdminAuditById"

var catalogue = map[Operation]Definition{
	"getPublicConfig": {
		Method: "GET", Path: "/public/config",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAuthSession": {
		Method: "GET", Path: "/auth/session",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postDeviceClaim": {
		Method: "POST", Path: "/device/claim",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getDeviceInteractionById": {
		Method: "GET", Path: "/device/interaction/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postDeviceInteractionById": {
		Method: "POST", Path: "/device/interaction/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthCode": {
		Method: "POST", Path: "/auth/code",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthRegister": {
		Method: "POST", Path: "/auth/register",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthLogin": {
		Method: "POST", Path: "/auth/login",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthLink": {
		Method: "POST", Path: "/auth/link",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthLinkInspect": {
		Method: "POST", Path: "/auth/link/inspect",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthLinkComplete": {
		Method: "POST", Path: "/auth/link/complete",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthPasswordComplete": {
		Method: "POST", Path: "/auth/password/complete",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthCodeLogin": {
		Method: "POST", Path: "/auth/code/login",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthMfa": {
		Method: "POST", Path: "/auth/mfa",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthReset": {
		Method: "POST", Path: "/auth/reset",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthPasskeyBegin": {
		Method: "POST", Path: "/auth/passkey/begin",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAuthPasskeyFinish": {
		Method: "POST", Path: "/auth/passkey/finish",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthLogout": {
		Method: "POST", Path: "/auth/logout",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAuthReauth": {
		Method: "POST", Path: "/auth/reauth",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAuthReauthCode": {
		Method: "POST", Path: "/auth/reauth/code",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAccountPersonalTokens": {
		Method: "GET", Path: "/account/personal-tokens",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountPersonalTokens": {
		Method: "POST", Path: "/account/personal-tokens",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountPersonalTokensByIdRotate": {
		Method: "POST", Path: "/account/personal-tokens/:id/rotate",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAccountPersonalTokensById": {
		Method: "DELETE", Path: "/account/personal-tokens/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"patchAccountProfile": {
		Method: "PATCH", Path: "/account/profile",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountAvatar": {
		Method: "POST", Path: "/account/avatar",
		Request: PayloadBinary, Response: PayloadJSON,
	},
	"deleteAccountAvatar": {
		Method: "DELETE", Path: "/account/avatar",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountPassword": {
		Method: "POST", Path: "/account/password",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountRecoveryCodes": {
		Method: "POST", Path: "/account/recovery-codes",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAccountDeletionRequest": {
		Method: "GET", Path: "/account/deletion-request",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountDeletionRequest": {
		Method: "POST", Path: "/account/deletion-request",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountDeletionRequestByIdWithdraw": {
		Method: "POST", Path: "/account/deletion-request/:id/withdraw",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAccountSessions": {
		Method: "GET", Path: "/account/sessions",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAccountSessionsById": {
		Method: "DELETE", Path: "/account/sessions/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountLogoutAll": {
		Method: "POST", Path: "/account/logout-all",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountContactCode": {
		Method: "POST", Path: "/account/contact/code",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountContact": {
		Method: "POST", Path: "/account/contact",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountTotpBegin": {
		Method: "POST", Path: "/account/totp/begin",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountTotpConfirm": {
		Method: "POST", Path: "/account/totp/confirm",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAccountTotpDisable": {
		Method: "POST", Path: "/account/totp/disable",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAccountPasskeys": {
		Method: "GET", Path: "/account/passkeys",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountPasskeysBegin": {
		Method: "POST", Path: "/account/passkeys/begin",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAccountPasskeysFinish": {
		Method: "POST", Path: "/account/passkeys/finish",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAccountPasskeysById": {
		Method: "DELETE", Path: "/account/passkeys/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAccountIdentities": {
		Method: "GET", Path: "/account/identities",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAccountIdentitiesById": {
		Method: "DELETE", Path: "/account/identities/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAccountApps": {
		Method: "GET", Path: "/account/apps",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAccountAppsById": {
		Method: "DELETE", Path: "/account/apps/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getOidcInteractionById": {
		Method: "GET", Path: "/oidc/interaction/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postOidcInteractionById": {
		Method: "POST", Path: "/oidc/interaction/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminAuthSession": {
		Method: "GET", Path: "/admin-auth/session",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminAuthElevate": {
		Method: "POST", Path: "/admin-auth/elevate",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminAuthTotp": {
		Method: "POST", Path: "/admin-auth/totp",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminAuthPasskeyBegin": {
		Method: "POST", Path: "/admin-auth/passkey/begin",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminAuthPasskeyFinish": {
		Method: "POST", Path: "/admin-auth/passkey/finish",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminAuthLogout": {
		Method: "POST", Path: "/admin-auth/logout",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminAuthReauth": {
		Method: "POST", Path: "/admin-auth/reauth",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminAuthReauthCode": {
		Method: "POST", Path: "/admin-auth/reauth/code",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminManagementCredentials": {
		Method: "GET", Path: "/admin/management-credentials",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminManagementCredentials": {
		Method: "POST", Path: "/admin/management-credentials",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminManagementCredentialsByIdRotate": {
		Method: "POST", Path: "/admin/management-credentials/:id/rotate",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminManagementCredentialsById": {
		Method: "DELETE", Path: "/admin/management-credentials/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminStats": {
		Method: "GET", Path: "/admin/stats",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminMiniPrograms": {
		Method: "GET", Path: "/admin/mini-programs",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminMiniPrograms": {
		Method: "POST", Path: "/admin/mini-programs",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminMiniProgramsByIdAuthorize": {
		Method: "POST", Path: "/admin/mini-programs/:id/authorize",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminMiniProgramsByIdActivate": {
		Method: "POST", Path: "/admin/mini-programs/:id/activate",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminMiniProgramsByIdDisconnect": {
		Method: "POST", Path: "/admin/mini-programs/:id/disconnect",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminMiniProgramsById": {
		Method: "DELETE", Path: "/admin/mini-programs/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminSigningKeys": {
		Method: "GET", Path: "/admin/signing-keys",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminSigningKeysReload": {
		Method: "POST", Path: "/admin/signing-keys/reload",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminInvitations": {
		Method: "GET", Path: "/admin/invitations",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminInvitations": {
		Method: "POST", Path: "/admin/invitations",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminInvitationsById": {
		Method: "DELETE", Path: "/admin/invitations/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidPasswordLink": {
		Method: "POST", Path: "/admin/users/:uid/password-link",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminPlatforms": {
		Method: "GET", Path: "/admin/platforms",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminPlatforms": {
		Method: "POST", Path: "/admin/platforms",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"patchAdminPlatformsById": {
		Method: "PATCH", Path: "/admin/platforms/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminPlatformsById": {
		Method: "DELETE", Path: "/admin/platforms/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminConnectors": {
		Method: "GET", Path: "/admin/connectors",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminConnectors": {
		Method: "POST", Path: "/admin/connectors",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"patchAdminConnectorsById": {
		Method: "PATCH", Path: "/admin/connectors/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminConnectorsById": {
		Method: "DELETE", Path: "/admin/connectors/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminConnectorsByIdTest": {
		Method: "POST", Path: "/admin/connectors/:id/test",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminDeliveries": {
		Method: "GET", Path: "/admin/deliveries",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminDeliveriesByIdRetry": {
		Method: "POST", Path: "/admin/deliveries/:id/retry",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminNotificationsTest": {
		Method: "POST", Path: "/admin/notifications/test",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminNotificationsSmsTest": {
		Method: "POST", Path: "/admin/notifications/sms/test",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminSettings": {
		Method: "GET", Path: "/admin/settings",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminDynamicClients": {
		Method: "GET", Path: "/admin/dynamic-clients",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"patchAdminDynamicClientsById": {
		Method: "PATCH", Path: "/admin/dynamic-clients/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminDynamicClientsById": {
		Method: "DELETE", Path: "/admin/dynamic-clients/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"patchAdminSettings": {
		Method: "PATCH", Path: "/admin/settings",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminSecurityUnlock": {
		Method: "POST", Path: "/admin/security/unlock",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminUsersByUidLockout": {
		Method: "GET", Path: "/admin/users/:uid/lockout",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsers": {
		Method: "GET", Path: "/admin/users",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminDeletionRequests": {
		Method: "GET", Path: "/admin/deletion-requests",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidDeletionRequestsByIdReview": {
		Method: "POST", Path: "/admin/users/:uid/deletion-requests/:id/review",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminUsers": {
		Method: "POST", Path: "/admin/users",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminUsersByUid": {
		Method: "GET", Path: "/admin/users/:uid",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsersByUidSessions": {
		Method: "GET", Path: "/admin/users/:uid/sessions",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsersByUidApps": {
		Method: "GET", Path: "/admin/users/:uid/apps",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsersByUidIdentities": {
		Method: "GET", Path: "/admin/users/:uid/identities",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidAvatar": {
		Method: "POST", Path: "/admin/users/:uid/avatar",
		Request: PayloadBinary, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidAvatar": {
		Method: "DELETE", Path: "/admin/users/:uid/avatar",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsersByUidAudit": {
		Method: "GET", Path: "/admin/users/:uid/audit",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminUsersByUidImpersonations": {
		Method: "GET", Path: "/admin/users/:uid/impersonations",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidImpersonations": {
		Method: "POST", Path: "/admin/users/:uid/impersonations",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidImpersonationsById": {
		Method: "DELETE", Path: "/admin/users/:uid/impersonations/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUid": {
		Method: "DELETE", Path: "/admin/users/:uid",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminUsersByUidTemporaryPassword": {
		Method: "POST", Path: "/admin/users/:uid/temporary-password",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidTemporaryPassword": {
		Method: "DELETE", Path: "/admin/users/:uid/temporary-password",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidTotpPause": {
		Method: "POST", Path: "/admin/users/:uid/totp-pause",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidTotpPause": {
		Method: "DELETE", Path: "/admin/users/:uid/totp-pause",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidPassword": {
		Method: "POST", Path: "/admin/users/:uid/password",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminUsersByUidLogoutAll": {
		Method: "POST", Path: "/admin/users/:uid/logout-all",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidIdentitiesById": {
		Method: "DELETE", Path: "/admin/users/:uid/identities/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidSessionsById": {
		Method: "DELETE", Path: "/admin/users/:uid/sessions/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidAppsById": {
		Method: "DELETE", Path: "/admin/users/:uid/apps/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidFactorsByKind": {
		Method: "DELETE", Path: "/admin/users/:uid/factors/:kind",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminUsersByUidFactorsByKindById": {
		Method: "DELETE", Path: "/admin/users/:uid/factors/:kind/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"patchAdminUsersByUid": {
		Method: "PATCH", Path: "/admin/users/:uid",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminClients": {
		Method: "GET", Path: "/admin/clients",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminClientsByIdMiniPrograms": {
		Method: "GET", Path: "/admin/clients/:id/mini-programs",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminClientsByIdMiniProgramsDirect": {
		Method: "POST", Path: "/admin/clients/:id/mini-programs/direct",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"getAdminClientsById": {
		Method: "GET", Path: "/admin/clients/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminClientsByIdLogoutDeliveries": {
		Method: "GET", Path: "/admin/clients/:id/logout-deliveries",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"postAdminClients": {
		Method: "POST", Path: "/admin/clients",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"patchAdminClientsById": {
		Method: "PATCH", Path: "/admin/clients/:id",
		Request: PayloadJSON, Response: PayloadJSON,
	},
	"postAdminClientsByIdRotateSecret": {
		Method: "POST", Path: "/admin/clients/:id/rotate-secret",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"deleteAdminClientsById": {
		Method: "DELETE", Path: "/admin/clients/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminAudit": {
		Method: "GET", Path: "/admin/audit",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminAuditEvents": {
		Method: "GET", Path: "/admin/audit/events",
		Request: PayloadNone, Response: PayloadJSON,
	},
	"getAdminAuditExport": {
		Method: "GET", Path: "/admin/audit/export",
		Request: PayloadNone, Response: PayloadBinary,
	},
	"getAdminAuditById": {
		Method: "GET", Path: "/admin/audit/:id",
		Request: PayloadNone, Response: PayloadJSON,
	},
}

// issuedFields 列出每种凭据签发响应的必填字段
var issuedFields = map[Operation]map[string]string{
	"postAccountPersonalTokens":                {"token": "string", "credential": "id"},
	"postAccountPersonalTokensByIdRotate":      {"token": "string", "credential": "id"},
	"postAccountRecoveryCodes":                 {"recovery_codes": "strings"},
	"postAccountTotpBegin":                     {"secret": "string", "uri": "string"},
	"postAccountTotpConfirm":                   {"recovery_codes": "strings", "csrf_token": "string", "user": "uid"},
	"postAdminManagementCredentials":           {"credential": "client_id", "client_secret": "string"},
	"postAdminManagementCredentialsByIdRotate": {"credential": "client_id", "client_secret": "string"},
	"postAdminUsers":                           {"user": "uid", "initial_password": "string"},
	"postAdminUsersByUidImpersonations":        {"impersonation": "id", "subject_token": "string", "subject_token_type": "string", "expires_in": "number"},
	"postAdminUsersByUidPassword":              {"initial_password": "string"},
	"postAdminClients":                         {"client_id": "string", "kind": "clientKind", "client_secret": "clientSecret"},
	"postAdminClientsByIdRotateSecret":         {"client_secret": "string"},
}

// Lookup 返回已注册的操作定义
func Lookup(operation Operation) (Definition, bool) {
	definition, ok := catalogue[operation]
	return definition, ok
}
