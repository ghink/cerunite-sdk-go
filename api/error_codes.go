// Code generated from the API contract. DO NOT EDIT.

// 以下错误码对应后端公开的错误

package api

// ErrorCode 标识后端公开的一种错误
type ErrorCode string

// ErrorCodeDetail 记录公开错误的类别和 HTTP 状态码
type ErrorCodeDetail struct {
	// Kind 表示与传输协议无关的错误类别
	Kind string
	// Status 表示该错误对应的 HTTP 状态码
	Status int
}

const (
	// CodeAccessForbidden 标识 access_forbidden 错误
	CodeAccessForbidden ErrorCode = "access_forbidden"
	// CodeAccountAlreadyExists 标识 account_already_exists 错误
	CodeAccountAlreadyExists ErrorCode = "account_already_exists"
	// CodeAccountAudienceRequired 标识 account_audience_required 错误
	CodeAccountAudienceRequired ErrorCode = "account_audience_required"
	// CodeAccountAuthenticationRequired 标识 account_authentication_required 错误
	CodeAccountAuthenticationRequired ErrorCode = "account_authentication_required"
	// CodeAccountDeletionConfirmation 标识 account_deletion_confirmation 错误
	CodeAccountDeletionConfirmation ErrorCode = "account_deletion_confirmation"
	// CodeAccountIdentifierTaken 标识 account_identifier_taken 错误
	CodeAccountIdentifierTaken ErrorCode = "account_identifier_taken"
	// CodeAccountSecuritySetupRequired 标识 account_security_setup_required 错误
	CodeAccountSecuritySetupRequired ErrorCode = "account_security_setup_required"
	// CodeAccountSessionExpired 标识 account_session_expired 错误
	CodeAccountSessionExpired ErrorCode = "account_session_expired"
	// CodeAdministratorAccessRequired 标识 administrator_access_required 错误
	CodeAdministratorAccessRequired ErrorCode = "administrator_access_required"
	// CodeAdministratorAccountDisabled 标识 administrator_account_disabled 错误
	CodeAdministratorAccountDisabled ErrorCode = "administrator_account_disabled"
	// CodeAdministratorAuthenticationRequired 标识 administrator_authentication_required 错误
	CodeAdministratorAuthenticationRequired ErrorCode = "administrator_authentication_required"
	// CodeAdministratorCreationRejected 标识 administrator_creation_rejected 错误
	CodeAdministratorCreationRejected ErrorCode = "administrator_creation_rejected"
	// CodeAdministratorEmailRequired 标识 administrator_email_required 错误
	CodeAdministratorEmailRequired ErrorCode = "administrator_email_required"
	// CodeAdministratorEnrolmentRequired 标识 administrator_enrolment_required 错误
	CodeAdministratorEnrolmentRequired ErrorCode = "administrator_enrolment_required"
	// CodeAdministratorFactorRequired 标识 administrator_factor_required 错误
	CodeAdministratorFactorRequired ErrorCode = "administrator_factor_required"
	// CodeAdministratorInteractiveRequired 标识 administrator_interactive_required 错误
	CodeAdministratorInteractiveRequired ErrorCode = "administrator_interactive_required"
	// CodeAdministratorPasskeyRequired 标识 administrator_passkey_required 错误
	CodeAdministratorPasskeyRequired ErrorCode = "administrator_passkey_required"
	// CodeAdministratorPhoneRequired 标识 administrator_phone_required 错误
	CodeAdministratorPhoneRequired ErrorCode = "administrator_phone_required"
	// CodeAdministratorSelfChangeRejected 标识 administrator_self_change_rejected 错误
	CodeAdministratorSelfChangeRejected ErrorCode = "administrator_self_change_rejected"
	// CodeAdministratorSessionExpired 标识 administrator_session_expired 错误
	CodeAdministratorSessionExpired ErrorCode = "administrator_session_expired"
	// CodeAlipayKeysInvalid 标识 alipay_keys_invalid 错误
	CodeAlipayKeysInvalid ErrorCode = "alipay_keys_invalid"
	// CodeApplicationCallbackRemoved 标识 application_callback_removed 错误
	CodeApplicationCallbackRemoved ErrorCode = "application_callback_removed"
	// CodeApplicationChanged 标识 application_changed 错误
	CodeApplicationChanged ErrorCode = "application_changed"
	// CodeApplicationLoginExpired 标识 application_login_expired 错误
	CodeApplicationLoginExpired ErrorCode = "application_login_expired"
	// CodeApplicationPolicyInvalid 标识 application_policy_invalid 错误
	CodeApplicationPolicyInvalid ErrorCode = "application_policy_invalid"
	// CodeApplicationRedirectInvalid 标识 application_redirect_invalid 错误
	CodeApplicationRedirectInvalid ErrorCode = "application_redirect_invalid"
	// CodeApplicationRegistrationUnavailable 标识 application_registration_unavailable 错误
	CodeApplicationRegistrationUnavailable ErrorCode = "application_registration_unavailable"
	// CodeApplicationTypeImmutable 标识 application_type_immutable 错误
	CodeApplicationTypeImmutable ErrorCode = "application_type_immutable"
	// CodeApplicationUnavailable 标识 application_unavailable 错误
	CodeApplicationUnavailable ErrorCode = "application_unavailable"
	// CodeAssociationAccountChanged 标识 association_account_changed 错误
	CodeAssociationAccountChanged ErrorCode = "association_account_changed"
	// CodeAssociationAccountExists 标识 association_account_exists 错误
	CodeAssociationAccountExists ErrorCode = "association_account_exists"
	// CodeAuditExportLimit 标识 audit_export_limit 错误
	CodeAuditExportLimit ErrorCode = "audit_export_limit"
	// CodeAuditPersistence 标识 audit_persistence 错误
	CodeAuditPersistence ErrorCode = "audit_persistence"
	// CodeAuthenticationDenied 标识 authentication_denied 错误
	CodeAuthenticationDenied ErrorCode = "authentication_denied"
	// CodeAuthenticationLocked 标识 authentication_locked 错误
	CodeAuthenticationLocked ErrorCode = "authentication_locked"
	// CodeAuthenticationRateLimited 标识 authentication_rate_limited 错误
	CodeAuthenticationRateLimited ErrorCode = "authentication_rate_limited"
	// CodeAuthenticationRequired 标识 authentication_required 错误
	CodeAuthenticationRequired ErrorCode = "authentication_required"
	// CodeAuthenticationVerification 标识 authentication_verification 错误
	CodeAuthenticationVerification ErrorCode = "authentication_verification"
	// CodeAuthorisationAuthenticationRequired 标识 authorisation_authentication_required 错误
	CodeAuthorisationAuthenticationRequired ErrorCode = "authorisation_authentication_required"
	// CodeAuthorisationCallbackInvalid 标识 authorisation_callback_invalid 错误
	CodeAuthorisationCallbackInvalid ErrorCode = "authorisation_callback_invalid"
	// CodeAuthorisationRequestExpired 标识 authorisation_request_expired 错误
	CodeAuthorisationRequestExpired ErrorCode = "authorisation_request_expired"
	// CodeAvatarStorageChanged 标识 avatar_storage_changed 错误
	CodeAvatarStorageChanged ErrorCode = "avatar_storage_changed"
	// CodeAvatarStorageInUse 标识 avatar_storage_in_use 错误
	CodeAvatarStorageInUse ErrorCode = "avatar_storage_in_use"
	// CodeAvatarStorageTransfer 标识 avatar_storage_transfer 错误
	CodeAvatarStorageTransfer ErrorCode = "avatar_storage_transfer"
	// CodeAvatarStorageUnavailable 标识 avatar_storage_unavailable 错误
	CodeAvatarStorageUnavailable ErrorCode = "avatar_storage_unavailable"
	// CodeAvatarUploadLimit 标识 avatar_upload_limit 错误
	CodeAvatarUploadLimit ErrorCode = "avatar_upload_limit"
	// CodeAvatarUploadNotConfigured 标识 avatar_upload_not_configured 错误
	CodeAvatarUploadNotConfigured ErrorCode = "avatar_upload_not_configured"
	// CodeAvatarURLInvalid 标识 avatar_url_invalid 错误
	CodeAvatarURLInvalid ErrorCode = "avatar_url_invalid"
	// CodeBrandImageURLInvalid 标识 brand_image_url_invalid 错误
	CodeBrandImageURLInvalid ErrorCode = "brand_image_url_invalid"
	// CodeBrandTextInvalid 标识 brand_text_invalid 错误
	CodeBrandTextInvalid ErrorCode = "brand_text_invalid"
	// CodeBreachConnectorRequired 标识 breach_connector_required 错误
	CodeBreachConnectorRequired ErrorCode = "breach_connector_required"
	// CodeCacheUnavailable 标识 cache_unavailable 错误
	CodeCacheUnavailable ErrorCode = "cache_unavailable"
	// CodeCallbackOriginInvalid 标识 callback_origin_invalid 错误
	CodeCallbackOriginInvalid ErrorCode = "callback_origin_invalid"
	// CodeCallbackPortInvalid 标识 callback_port_invalid 错误
	CodeCallbackPortInvalid ErrorCode = "callback_port_invalid"
	// CodeCaptchaInvalid 标识 captcha_invalid 错误
	CodeCaptchaInvalid ErrorCode = "captcha_invalid"
	// CodeCaptchaRequired 标识 captcha_required 错误
	CodeCaptchaRequired ErrorCode = "captcha_required"
	// CodeCaptchaUnavailable 标识 captcha_unavailable 错误
	CodeCaptchaUnavailable ErrorCode = "captcha_unavailable"
	// CodeCliAdministratorUsage 标识 cli_administrator_usage 错误
	CodeCliAdministratorUsage ErrorCode = "cli_administrator_usage"
	// CodeCliUsage 标识 cli_usage 错误
	CodeCliUsage ErrorCode = "cli_usage"
	// CodeClientHeaderRequired 标识 client_header_required 错误
	CodeClientHeaderRequired ErrorCode = "client_header_required"
	// CodeClientMetadataAddress 标识 client_metadata_address 错误
	CodeClientMetadataAddress ErrorCode = "client_metadata_address"
	// CodeClientMetadataIdentity 标识 client_metadata_identity 错误
	CodeClientMetadataIdentity ErrorCode = "client_metadata_identity"
	// CodeClientMetadataInvalid 标识 client_metadata_invalid 错误
	CodeClientMetadataInvalid ErrorCode = "client_metadata_invalid"
	// CodeClientMetadataUnavailable 标识 client_metadata_unavailable 错误
	CodeClientMetadataUnavailable ErrorCode = "client_metadata_unavailable"
	// CodeConfidentialApplicationRequired 标识 confidential_application_required 错误
	CodeConfidentialApplicationRequired ErrorCode = "confidential_application_required"
	// CodeConnectorCapabilityInUse 标识 connector_capability_in_use 错误
	CodeConnectorCapabilityInUse ErrorCode = "connector_capability_in_use"
	// CodeConnectorChanged 标识 connector_changed 错误
	CodeConnectorChanged ErrorCode = "connector_changed"
	// CodeConnectorCredentialsRequired 标识 connector_credentials_required 错误
	CodeConnectorCredentialsRequired ErrorCode = "connector_credentials_required"
	// CodeConnectorCredentialsUnavailable 标识 connector_credentials_unavailable 错误
	CodeConnectorCredentialsUnavailable ErrorCode = "connector_credentials_unavailable"
	// CodeConnectorEnabled 标识 connector_enabled 错误
	CodeConnectorEnabled ErrorCode = "connector_enabled"
	// CodeConnectorInvalid 标识 connector_invalid 错误
	CodeConnectorInvalid ErrorCode = "connector_invalid"
	// CodeConnectorLimit 标识 connector_limit 错误
	CodeConnectorLimit ErrorCode = "connector_limit"
	// CodeConnectorNotConfigured 标识 connector_not_configured 错误
	CodeConnectorNotConfigured ErrorCode = "connector_not_configured"
	// CodeConnectorNotFound 标识 connector_not_found 错误
	CodeConnectorNotFound ErrorCode = "connector_not_found"
	// CodeConnectorPolicyReferenced 标识 connector_policy_referenced 错误
	CodeConnectorPolicyReferenced ErrorCode = "connector_policy_referenced"
	// CodeConnectorsUnavailable 标识 connectors_unavailable 错误
	CodeConnectorsUnavailable ErrorCode = "connectors_unavailable"
	// CodeConsentDecisionRequired 标识 consent_decision_required 错误
	CodeConsentDecisionRequired ErrorCode = "consent_decision_required"
	// CodeContactIdentifierInvalid 标识 contact_identifier_invalid 错误
	CodeContactIdentifierInvalid ErrorCode = "contact_identifier_invalid"
	// CodeContactInUse 标识 contact_in_use 错误
	CodeContactInUse ErrorCode = "contact_in_use"
	// CodeContactOwnershipRequired 标识 contact_ownership_required 错误
	CodeContactOwnershipRequired ErrorCode = "contact_ownership_required"
	// CodeContactReauthenticationRequired 标识 contact_reauthentication_required 错误
	CodeContactReauthenticationRequired ErrorCode = "contact_reauthentication_required"
	// CodeContactReauthenticationUnavailable 标识 contact_reauthentication_unavailable 错误
	CodeContactReauthenticationUnavailable ErrorCode = "contact_reauthentication_unavailable"
	// CodeContactRegistrationUnavailable 标识 contact_registration_unavailable 错误
	CodeContactRegistrationUnavailable ErrorCode = "contact_registration_unavailable"
	// CodeContactRequired 标识 contact_required 错误
	CodeContactRequired ErrorCode = "contact_required"
	// CodeCredentialNameTooLong 标识 credential_name_too_long 错误
	CodeCredentialNameTooLong ErrorCode = "credential_name_too_long"
	// CodeCSRFInvalid 标识 csrf_invalid 错误
	CodeCSRFInvalid ErrorCode = "csrf_invalid"
	// CodeCustomDataInvalid 标识 custom_data_invalid 错误
	CodeCustomDataInvalid ErrorCode = "custom_data_invalid"
	// CodeDatabaseUnavailable 标识 database_unavailable 错误
	CodeDatabaseUnavailable ErrorCode = "database_unavailable"
	// CodeDefaultMailTemplateRequired 标识 default_mail_template_required 错误
	CodeDefaultMailTemplateRequired ErrorCode = "default_mail_template_required"
	// CodeDelegatedApplicationsConnected 标识 delegated_applications_connected 错误
	CodeDelegatedApplicationsConnected ErrorCode = "delegated_applications_connected"
	// CodeDeletionApprovalConfirmation 标识 deletion_approval_confirmation 错误
	CodeDeletionApprovalConfirmation ErrorCode = "deletion_approval_confirmation"
	// CodeDeletionDecisionInvalid 标识 deletion_decision_invalid 错误
	CodeDeletionDecisionInvalid ErrorCode = "deletion_decision_invalid"
	// CodeDeletionReasonInvalid 标识 deletion_reason_invalid 错误
	CodeDeletionReasonInvalid ErrorCode = "deletion_reason_invalid"
	// CodeDeletionReasonLengthInvalid 标识 deletion_reason_length_invalid 错误
	CodeDeletionReasonLengthInvalid ErrorCode = "deletion_reason_length_invalid"
	// CodeDeletionRequestProcessed 标识 deletion_request_processed 错误
	CodeDeletionRequestProcessed ErrorCode = "deletion_request_processed"
	// CodeDeletionReviewRequired 标识 deletion_review_required 错误
	CodeDeletionReviewRequired ErrorCode = "deletion_review_required"
	// CodeDeletionStatusInvalid 标识 deletion_status_invalid 错误
	CodeDeletionStatusInvalid ErrorCode = "deletion_status_invalid"
	// CodeDeliveryQueue 标识 delivery_queue 错误
	CodeDeliveryQueue ErrorCode = "delivery_queue"
	// CodeDeliveryRetryRejected 标识 delivery_retry_rejected 错误
	CodeDeliveryRetryRejected ErrorCode = "delivery_retry_rejected"
	// CodeDeviceAuthorisationExpired 标识 device_authorisation_expired 错误
	CodeDeviceAuthorisationExpired ErrorCode = "device_authorisation_expired"
	// CodeDirectPlatformCredentialsRequired 标识 direct_platform_credentials_required 错误
	CodeDirectPlatformCredentialsRequired ErrorCode = "direct_platform_credentials_required"
	// CodeDisplayNameInvalid 标识 display_name_invalid 错误
	CodeDisplayNameInvalid ErrorCode = "display_name_invalid"
	// CodeDisplayNameTooLong 标识 display_name_too_long 错误
	CodeDisplayNameTooLong ErrorCode = "display_name_too_long"
	// CodeDynamicApplicationChanged 标识 dynamic_application_changed 错误
	CodeDynamicApplicationChanged ErrorCode = "dynamic_application_changed"
	// CodeDynamicClientConflict 标识 dynamic_client_conflict 错误
	CodeDynamicClientConflict ErrorCode = "dynamic_client_conflict"
	// CodeDynamicClientRetained 标识 dynamic_client_retained 错误
	CodeDynamicClientRetained ErrorCode = "dynamic_client_retained"
	// CodeDynamicClientUnavailable 标识 dynamic_client_unavailable 错误
	CodeDynamicClientUnavailable ErrorCode = "dynamic_client_unavailable"
	// CodeDynamicMetadataReadOnly 标识 dynamic_metadata_read_only 错误
	CodeDynamicMetadataReadOnly ErrorCode = "dynamic_metadata_read_only"
	// CodeEmailAccountExists 标识 email_account_exists 错误
	CodeEmailAccountExists ErrorCode = "email_account_exists"
	// CodeEmailDeliveryNotConfigured 标识 email_delivery_not_configured 错误
	CodeEmailDeliveryNotConfigured ErrorCode = "email_delivery_not_configured"
	// CodeEmailDomainBlocked 标识 email_domain_blocked 错误
	CodeEmailDomainBlocked ErrorCode = "email_domain_blocked"
	// CodeEmailDomainInvalid 标识 email_domain_invalid 错误
	CodeEmailDomainInvalid ErrorCode = "email_domain_invalid"
	// CodeEmailInvalid 标识 email_invalid 错误
	CodeEmailInvalid ErrorCode = "email_invalid"
	// CodeEnabledPublicApplicationRequired 标识 enabled_public_application_required 错误
	CodeEnabledPublicApplicationRequired ErrorCode = "enabled_public_application_required"
	// CodeFieldAddress 标识 field_address 错误
	CodeFieldAddress ErrorCode = "field_address"
	// CodeFieldCallbackOrigin 标识 field_callback_origin 错误
	CodeFieldCallbackOrigin ErrorCode = "field_callback_origin"
	// CodeFieldChoice 标识 field_choice 错误
	CodeFieldChoice ErrorCode = "field_choice"
	// CodeFieldCodeRequired 标识 field_code_required 错误
	CodeFieldCodeRequired ErrorCode = "field_code_required"
	// CodeFieldCollectionSize 标识 field_collection_size 错误
	CodeFieldCollectionSize ErrorCode = "field_collection_size"
	// CodeFieldDuplicate 标识 field_duplicate 错误
	CodeFieldDuplicate ErrorCode = "field_duplicate"
	// CodeFieldIncompatible 标识 field_incompatible 错误
	CodeFieldIncompatible ErrorCode = "field_incompatible"
	// CodeFieldJSON 标识 field_json 错误
	CodeFieldJSON ErrorCode = "field_json"
	// CodeFieldNotificationQuery 标识 field_notification_query 错误
	CodeFieldNotificationQuery ErrorCode = "field_notification_query"
	// CodeFieldNotificationRequired 标识 field_notification_required 错误
	CodeFieldNotificationRequired ErrorCode = "field_notification_required"
	// CodeFieldNumberRange 标识 field_number_range 错误
	CodeFieldNumberRange ErrorCode = "field_number_range"
	// CodeFieldOpenIDRequired 标识 field_open_id_required 错误
	CodeFieldOpenIDRequired ErrorCode = "field_open_id_required"
	// CodeFieldParameterName 标识 field_parameter_name 错误
	CodeFieldParameterName ErrorCode = "field_parameter_name"
	// CodeFieldParameterOrder 标识 field_parameter_order 错误
	CodeFieldParameterOrder ErrorCode = "field_parameter_order"
	// CodeFieldRequired 标识 field_required 错误
	CodeFieldRequired ErrorCode = "field_required"
	// CodeFieldSenderUnavailable 标识 field_sender_unavailable 错误
	CodeFieldSenderUnavailable ErrorCode = "field_sender_unavailable"
	// CodeFieldText 标识 field_text 错误
	CodeFieldText ErrorCode = "field_text"
	// CodeFieldTextLength 标识 field_text_length 错误
	CodeFieldTextLength ErrorCode = "field_text_length"
	// CodeFieldTranslations 标识 field_translations 错误
	CodeFieldTranslations ErrorCode = "field_translations"
	// CodeFieldType 标识 field_type 错误
	CodeFieldType ErrorCode = "field_type"
	// CodeFieldUnknown 标识 field_unknown 错误
	CodeFieldUnknown ErrorCode = "field_unknown"
	// CodeIdentitySettingsInvalid 标识 identity_settings_invalid 错误
	CodeIdentitySettingsInvalid ErrorCode = "identity_settings_invalid"
	// CodeImageContentTypeRequired 标识 image_content_type_required 错误
	CodeImageContentTypeRequired ErrorCode = "image_content_type_required"
	// CodeImageInvalid 标识 image_invalid 错误
	CodeImageInvalid ErrorCode = "image_invalid"
	// CodeImageProcessingBusy 标识 image_processing_busy 错误
	CodeImageProcessingBusy ErrorCode = "image_processing_busy"
	// CodeImpersonationClient 标识 impersonation_client 错误
	CodeImpersonationClient ErrorCode = "impersonation_client"
	// CodeInteractionAuthentication 标识 interaction_authentication 错误
	CodeInteractionAuthentication ErrorCode = "interaction_authentication"
	// CodeInteractionConsumed 标识 interaction_consumed 错误
	CodeInteractionConsumed ErrorCode = "interaction_consumed"
	// CodeInteractionIncomplete 标识 interaction_incomplete 错误
	CodeInteractionIncomplete ErrorCode = "interaction_incomplete"
	// CodeInternalError 标识 internal_error 错误
	CodeInternalError ErrorCode = "internal_error"
	// CodeInvitationEmailExists 标识 invitation_email_exists 错误
	CodeInvitationEmailExists ErrorCode = "invitation_email_exists"
	// CodeJSONContentTypeRequired 标识 json_content_type_required 错误
	CodeJSONContentTypeRequired ErrorCode = "json_content_type_required"
	// CodeLastAdministratorDeletion 标识 last_administrator_deletion 错误
	CodeLastAdministratorDeletion ErrorCode = "last_administrator_deletion"
	// CodeLastAdministratorFactor 标识 last_administrator_factor 错误
	CodeLastAdministratorFactor ErrorCode = "last_administrator_factor"
	// CodeLastAdministratorRequired 标识 last_administrator_required 错误
	CodeLastAdministratorRequired ErrorCode = "last_administrator_required"
	// CodeLegalURLInvalid 标识 legal_url_invalid 错误
	CodeLegalURLInvalid ErrorCode = "legal_url_invalid"
	// CodeLinkRequestQueue 标识 link_request_queue 错误
	CodeLinkRequestQueue ErrorCode = "link_request_queue"
	// CodeLogoutReceiptExpired 标识 logout_receipt_expired 错误
	CodeLogoutReceiptExpired ErrorCode = "logout_receipt_expired"
	// CodeLogoutURLInvalid 标识 logout_url_invalid 错误
	CodeLogoutURLInvalid ErrorCode = "logout_url_invalid"
	// CodeLogoutURLLength 标识 logout_url_length 错误
	CodeLogoutURLLength ErrorCode = "logout_url_length"
	// CodeMailTemplateInvalid 标识 mail_template_invalid 错误
	CodeMailTemplateInvalid ErrorCode = "mail_template_invalid"
	// CodeMaintenanceUnavailable 标识 maintenance_unavailable 错误
	CodeMaintenanceUnavailable ErrorCode = "maintenance_unavailable"
	// CodeManagementCredentialLimit 标识 management_credential_limit 错误
	CodeManagementCredentialLimit ErrorCode = "management_credential_limit"
	// CodeMediaTypeUnsupported 标识 media_type_unsupported 错误
	CodeMediaTypeUnsupported ErrorCode = "media_type_unsupported"
	// CodeMessageConnectorReferenced 标识 message_connector_referenced 错误
	CodeMessageConnectorReferenced ErrorCode = "message_connector_referenced"
	// CodeMessageRoutesInvalid 标识 message_routes_invalid 错误
	CodeMessageRoutesInvalid ErrorCode = "message_routes_invalid"
	// CodeNativeInteractionChanged 标识 native_interaction_changed 错误
	CodeNativeInteractionChanged ErrorCode = "native_interaction_changed"
	// CodeNativeLoginExpired 标识 native_login_expired 错误
	CodeNativeLoginExpired ErrorCode = "native_login_expired"
	// CodeNativePlatformLoginRejected 标识 native_platform_login_rejected 错误
	CodeNativePlatformLoginRejected ErrorCode = "native_platform_login_rejected"
	// CodeOauthAccessDenied 标识 oauth_access_denied 错误
	CodeOauthAccessDenied ErrorCode = "oauth_access_denied"
	// CodeOauthAuthorisationPending 标识 oauth_authorisation_pending 错误
	CodeOauthAuthorisationPending ErrorCode = "oauth_authorisation_pending"
	// CodeOauthClientRejected 标识 oauth_client_rejected 错误
	CodeOauthClientRejected ErrorCode = "oauth_client_rejected"
	// CodeOauthExpiredToken 标识 oauth_expired_token 错误
	CodeOauthExpiredToken ErrorCode = "oauth_expired_token"
	// CodeOauthInvalidClient 标识 oauth_invalid_client 错误
	CodeOauthInvalidClient ErrorCode = "oauth_invalid_client"
	// CodeOauthInvalidGrant 标识 oauth_invalid_grant 错误
	CodeOauthInvalidGrant ErrorCode = "oauth_invalid_grant"
	// CodeOauthInvalidRequest 标识 oauth_invalid_request 错误
	CodeOauthInvalidRequest ErrorCode = "oauth_invalid_request"
	// CodeOauthInvalidScope 标识 oauth_invalid_scope 错误
	CodeOauthInvalidScope ErrorCode = "oauth_invalid_scope"
	// CodeOauthMethodNotAllowed 标识 oauth_method_not_allowed 错误
	CodeOauthMethodNotAllowed ErrorCode = "oauth_method_not_allowed"
	// CodeOauthRequestURIUnsupported 标识 oauth_request_uri_unsupported 错误
	CodeOauthRequestURIUnsupported ErrorCode = "oauth_request_uri_unsupported"
	// CodeOauthServiceUnavailable 标识 oauth_service_unavailable 错误
	CodeOauthServiceUnavailable ErrorCode = "oauth_service_unavailable"
	// CodeOauthSlowDown 标识 oauth_slow_down 错误
	CodeOauthSlowDown ErrorCode = "oauth_slow_down"
	// CodeOauthTemporarilyUnavailable 标识 oauth_temporarily_unavailable 错误
	CodeOauthTemporarilyUnavailable ErrorCode = "oauth_temporarily_unavailable"
	// CodeOauthUnauthorisedClient 标识 oauth_unauthorised_client 错误
	CodeOauthUnauthorisedClient ErrorCode = "oauth_unauthorised_client"
	// CodeOauthUnsupportedGrantType 标识 oauth_unsupported_grant_type 错误
	CodeOauthUnsupportedGrantType ErrorCode = "oauth_unsupported_grant_type"
	// CodeOIDCAccessTokenInvalid 标识 oidc_access_token_invalid 错误
	CodeOIDCAccessTokenInvalid ErrorCode = "oidc_access_token_invalid"
	// CodeOIDCFamilyRevocationUnavailable 标识 oidc_family_revocation_unavailable 错误
	CodeOIDCFamilyRevocationUnavailable ErrorCode = "oidc_family_revocation_unavailable"
	// CodeOriginUntrusted 标识 origin_untrusted 错误
	CodeOriginUntrusted ErrorCode = "origin_untrusted"
	// CodeOriginalAuthenticationRequired 标识 original_authentication_required 错误
	CodeOriginalAuthenticationRequired ErrorCode = "original_authentication_required"
	// CodePasskeyCapacityReached 标识 passkey_capacity_reached 错误
	CodePasskeyCapacityReached ErrorCode = "passkey_capacity_reached"
	// CodePasskeyReauthenticationRequired 标识 passkey_reauthentication_required 错误
	CodePasskeyReauthenticationRequired ErrorCode = "passkey_reauthentication_required"
	// CodePasswordBlockedWord 标识 password_blocked_word 错误
	CodePasswordBlockedWord ErrorCode = "password_blocked_word"
	// CodePasswordBreachUnavailable 标识 password_breach_unavailable 错误
	CodePasswordBreachUnavailable ErrorCode = "password_breach_unavailable"
	// CodePasswordBreached 标识 password_breached 错误
	CodePasswordBreached ErrorCode = "password_breached"
	// CodePasswordByteLength 标识 password_byte_length 错误
	CodePasswordByteLength ErrorCode = "password_byte_length"
	// CodePasswordClasses 标识 password_classes 错误
	CodePasswordClasses ErrorCode = "password_classes"
	// CodePasswordLength 标识 password_length 错误
	CodePasswordLength ErrorCode = "password_length"
	// CodePasswordRecoveryChannelRequired 标识 password_recovery_channel_required 错误
	CodePasswordRecoveryChannelRequired ErrorCode = "password_recovery_channel_required"
	// CodePasswordRepeated 标识 password_repeated 错误
	CodePasswordRepeated ErrorCode = "password_repeated"
	// CodePasswordUnchanged 标识 password_unchanged 错误
	CodePasswordUnchanged ErrorCode = "password_unchanged"
	// CodePasswordUserInfo 标识 password_user_info 错误
	CodePasswordUserInfo ErrorCode = "password_user_info"
	// CodePersonalPasswordRecoveryRequired 标识 personal_password_recovery_required 错误
	CodePersonalPasswordRecoveryRequired ErrorCode = "personal_password_recovery_required"
	// CodePersonalTokenLimit 标识 personal_token_limit 错误
	CodePersonalTokenLimit ErrorCode = "personal_token_limit"
	// CodePhoneCountryCodeRequired 标识 phone_country_code_required 错误
	CodePhoneCountryCodeRequired ErrorCode = "phone_country_code_required"
	// CodePhoneInvalid 标识 phone_invalid 错误
	CodePhoneInvalid ErrorCode = "phone_invalid"
	// CodePlatformAppIDMismatch 标识 platform_app_id_mismatch 错误
	CodePlatformAppIDMismatch ErrorCode = "platform_app_id_mismatch"
	// CodePlatformAppIDRegistered 标识 platform_app_id_registered 错误
	CodePlatformAppIDRegistered ErrorCode = "platform_app_id_registered"
	// CodePlatformApplicationInUse 标识 platform_application_in_use 错误
	CodePlatformApplicationInUse ErrorCode = "platform_application_in_use"
	// CodePlatformApplicationUnavailable 标识 platform_application_unavailable 错误
	CodePlatformApplicationUnavailable ErrorCode = "platform_application_unavailable"
	// CodePlatformAuthorisationChanged 标识 platform_authorisation_changed 错误
	CodePlatformAuthorisationChanged ErrorCode = "platform_authorisation_changed"
	// CodePlatformAuthorisationConnected 标识 platform_authorisation_connected 错误
	CodePlatformAuthorisationConnected ErrorCode = "platform_authorisation_connected"
	// CodePlatformAuthorisationCredentialsUnavailable 标识 platform_authorisation_credentials_unavailable 错误
	CodePlatformAuthorisationCredentialsUnavailable ErrorCode = "platform_authorisation_credentials_unavailable"
	// CodePlatformAuthorisationStateChanged 标识 platform_authorisation_state_changed 错误
	CodePlatformAuthorisationStateChanged ErrorCode = "platform_authorisation_state_changed"
	// CodePlatformAuthorisationUnavailable 标识 platform_authorisation_unavailable 错误
	CodePlatformAuthorisationUnavailable ErrorCode = "platform_authorisation_unavailable"
	// CodePlatformAuthorisationUnverified 标识 platform_authorisation_unverified 错误
	CodePlatformAuthorisationUnverified ErrorCode = "platform_authorisation_unverified"
	// CodePlatformConfigurationChanged 标识 platform_configuration_changed 错误
	CodePlatformConfigurationChanged ErrorCode = "platform_configuration_changed"
	// CodePlatformConnectionInputInvalid 标识 platform_connection_input_invalid 错误
	CodePlatformConnectionInputInvalid ErrorCode = "platform_connection_input_invalid"
	// CodePlatformConnectionLimit 标识 platform_connection_limit 错误
	CodePlatformConnectionLimit ErrorCode = "platform_connection_limit"
	// CodePlatformConnectionRetained 标识 platform_connection_retained 错误
	CodePlatformConnectionRetained ErrorCode = "platform_connection_retained"
	// CodePlatformConnectionUnavailable 标识 platform_connection_unavailable 错误
	CodePlatformConnectionUnavailable ErrorCode = "platform_connection_unavailable"
	// CodePlatformCredentialsInvalid 标识 platform_credentials_invalid 错误
	CodePlatformCredentialsInvalid ErrorCode = "platform_credentials_invalid"
	// CodePlatformIdentityImmutable 标识 platform_identity_immutable 错误
	CodePlatformIdentityImmutable ErrorCode = "platform_identity_immutable"
	// CodePlatformIdentityLinked 标识 platform_identity_linked 错误
	CodePlatformIdentityLinked ErrorCode = "platform_identity_linked"
	// CodePlatformInput 标识 platform_input 错误
	CodePlatformInput ErrorCode = "platform_input"
	// CodePlatformNotConfigured 标识 platform_not_configured 错误
	CodePlatformNotConfigured ErrorCode = "platform_not_configured"
	// CodePlatformRejected 标识 platform_rejected 错误
	CodePlatformRejected ErrorCode = "platform_rejected"
	// CodePlatformSignature 标识 platform_signature 错误
	CodePlatformSignature ErrorCode = "platform_signature"
	// CodePlatformUnavailable 标识 platform_unavailable 错误
	CodePlatformUnavailable ErrorCode = "platform_unavailable"
	// CodePolicyCacheUnavailable 标识 policy_cache_unavailable 错误
	CodePolicyCacheUnavailable ErrorCode = "policy_cache_unavailable"
	// CodePolicyUnavailable 标识 policy_unavailable 错误
	CodePolicyUnavailable ErrorCode = "policy_unavailable"
	// CodeProfileAddress 标识 profile_address 错误
	CodeProfileAddress ErrorCode = "profile_address"
	// CodeProfileAddressField 标识 profile_address_field 错误
	CodeProfileAddressField ErrorCode = "profile_address_field"
	// CodeProfileBirthdate 标识 profile_birthdate 错误
	CodeProfileBirthdate ErrorCode = "profile_birthdate"
	// CodeProfileField 标识 profile_field 错误
	CodeProfileField ErrorCode = "profile_field"
	// CodeProfileLocale 标识 profile_locale 错误
	CodeProfileLocale ErrorCode = "profile_locale"
	// CodeProfileObject 标识 profile_object 错误
	CodeProfileObject ErrorCode = "profile_object"
	// CodeProfileText 标识 profile_text 错误
	CodeProfileText ErrorCode = "profile_text"
	// CodeProfileTimezone 标识 profile_timezone 错误
	CodeProfileTimezone ErrorCode = "profile_timezone"
	// CodeProfileURL 标识 profile_url 错误
	CodeProfileURL ErrorCode = "profile_url"
	// CodePublicApplicationRequired 标识 public_application_required 错误
	CodePublicApplicationRequired ErrorCode = "public_application_required"
	// CodeReauthenticationLocked 标识 reauthentication_locked 错误
	CodeReauthenticationLocked ErrorCode = "reauthentication_locked"
	// CodeRecentAuthenticationRequired 标识 recent_authentication_required 错误
	CodeRecentAuthenticationRequired ErrorCode = "recent_authentication_required"
	// CodeRecentMFARequired 标识 recent_mfa_required 错误
	CodeRecentMFARequired ErrorCode = "recent_mfa_required"
	// CodeRecordNotFound 标识 record_not_found 错误
	CodeRecordNotFound ErrorCode = "record_not_found"
	// CodeRecoveryMethodRequired 标识 recovery_method_required 错误
	CodeRecoveryMethodRequired ErrorCode = "recovery_method_required"
	// CodeRegistrationProfileInvalid 标识 registration_profile_invalid 错误
	CodeRegistrationProfileInvalid ErrorCode = "registration_profile_invalid"
	// CodeRegistrationUnavailable 标识 registration_unavailable 错误
	CodeRegistrationUnavailable ErrorCode = "registration_unavailable"
	// CodeRequestInvalid 标识 request_invalid 错误
	CodeRequestInvalid ErrorCode = "request_invalid"
	// CodeRequestRateLimited 标识 request_rate_limited 错误
	CodeRequestRateLimited ErrorCode = "request_rate_limited"
	// CodeRequestTooLarge 标识 request_too_large 错误
	CodeRequestTooLarge ErrorCode = "request_too_large"
	// CodeResourceConflict 标识 resource_conflict 错误
	CodeResourceConflict ErrorCode = "resource_conflict"
	// CodeResourceNotFound 标识 resource_not_found 错误
	CodeResourceNotFound ErrorCode = "resource_not_found"
	// CodeSearchTextTooLong 标识 search_text_too_long 错误
	CodeSearchTextTooLong ErrorCode = "search_text_too_long"
	// CodeSecondFactorLocked 标识 second_factor_locked 错误
	CodeSecondFactorLocked ErrorCode = "second_factor_locked"
	// CodeSecondFactorRequired 标识 second_factor_required 错误
	CodeSecondFactorRequired ErrorCode = "second_factor_required"
	// CodeSecurityEmailConnectorRequired 标识 security_email_connector_required 错误
	CodeSecurityEmailConnectorRequired ErrorCode = "security_email_connector_required"
	// CodeSecuritySMSConnectorRequired 标识 security_sms_connector_required 错误
	CodeSecuritySMSConnectorRequired ErrorCode = "security_sms_connector_required"
	// CodeServiceUnavailable 标识 service_unavailable 错误
	CodeServiceUnavailable ErrorCode = "service_unavailable"
	// CodeSessionUnavailable 标识 session_unavailable 错误
	CodeSessionUnavailable ErrorCode = "session_unavailable"
	// CodeSettingsChanged 标识 settings_changed 错误
	CodeSettingsChanged ErrorCode = "settings_changed"
	// CodeSigningKeyReloadFailed 标识 signing_key_reload_failed 错误
	CodeSigningKeyReloadFailed ErrorCode = "signing_key_reload_failed"
	// CodeSMSTemplateInvalid 标识 sms_template_invalid 错误
	CodeSMSTemplateInvalid ErrorCode = "sms_template_invalid"
	// CodeStorageLocationInUse 标识 storage_location_in_use 错误
	CodeStorageLocationInUse ErrorCode = "storage_location_in_use"
	// CodeTemplateVariableInvalid 标识 template_variable_invalid 错误
	CodeTemplateVariableInvalid ErrorCode = "template_variable_invalid"
	// CodeTemporaryAccessAccountDisabled 标识 temporary_access_account_disabled 错误
	CodeTemporaryAccessAccountDisabled ErrorCode = "temporary_access_account_disabled"
	// CodeTemporaryAccessDurationInvalid 标识 temporary_access_duration_invalid 错误
	CodeTemporaryAccessDurationInvalid ErrorCode = "temporary_access_duration_invalid"
	// CodeTemporaryPasswordLengthInvalid 标识 temporary_password_length_invalid 错误
	CodeTemporaryPasswordLengthInvalid ErrorCode = "temporary_password_length_invalid"
	// CodeTimestampInvalid 标识 timestamp_invalid 错误
	CodeTimestampInvalid ErrorCode = "timestamp_invalid"
	// CodeTOTPAlreadyEnabled 标识 totp_already_enabled 错误
	CodeTOTPAlreadyEnabled ErrorCode = "totp_already_enabled"
	// CodeTOTPCodeInvalid 标识 totp_code_invalid 错误
	CodeTOTPCodeInvalid ErrorCode = "totp_code_invalid"
	// CodeTOTPEnrolmentExpired 标识 totp_enrolment_expired 错误
	CodeTOTPEnrolmentExpired ErrorCode = "totp_enrolment_expired"
	// CodeTOTPNotEnabled 标识 totp_not_enabled 错误
	CodeTOTPNotEnabled ErrorCode = "totp_not_enabled"
	// CodeUIDInvalid 标识 uid_invalid 错误
	CodeUIDInvalid ErrorCode = "uid_invalid"
	// CodeUserDeletionConfirmation 标识 user_deletion_confirmation 错误
	CodeUserDeletionConfirmation ErrorCode = "user_deletion_confirmation"
	// CodeUserFilterInvalid 标识 user_filter_invalid 错误
	CodeUserFilterInvalid ErrorCode = "user_filter_invalid"
	// CodeUserNotFound 标识 user_not_found 错误
	CodeUserNotFound ErrorCode = "user_not_found"
	// CodeUserProfileChanged 标识 user_profile_changed 错误
	CodeUserProfileChanged ErrorCode = "user_profile_changed"
	// CodeUsernameAuthenticationRequired 标识 username_authentication_required 错误
	CodeUsernameAuthenticationRequired ErrorCode = "username_authentication_required"
	// CodeUsernameInvalid 标识 username_invalid 错误
	CodeUsernameInvalid ErrorCode = "username_invalid"
	// CodeUsernameTaken 标识 username_taken 错误
	CodeUsernameTaken ErrorCode = "username_taken"
	// CodeVerificationDeliveryLimited 标识 verification_delivery_limited 错误
	CodeVerificationDeliveryLimited ErrorCode = "verification_delivery_limited"
	// CodeVerificationDeliveryUnavailable 标识 verification_delivery_unavailable 错误
	CodeVerificationDeliveryUnavailable ErrorCode = "verification_delivery_unavailable"
	// CodeVerificationExpired 标识 verification_expired 错误
	CodeVerificationExpired ErrorCode = "verification_expired"
	// CodeVerificationPurposeInvalid 标识 verification_purpose_invalid 错误
	CodeVerificationPurposeInvalid ErrorCode = "verification_purpose_invalid"
	// CodeVerifiedAccountDisabled 标识 verified_account_disabled 错误
	CodeVerifiedAccountDisabled ErrorCode = "verified_account_disabled"
	// CodeVerifiedAccountMissing 标识 verified_account_missing 错误
	CodeVerifiedAccountMissing ErrorCode = "verified_account_missing"
	// CodeVerifiedEmailAccountRequired 标识 verified_email_account_required 错误
	CodeVerifiedEmailAccountRequired ErrorCode = "verified_email_account_required"
	// CodeWeChatCredentialsInvalid 标识 we_chat_credentials_invalid 错误
	CodeWeChatCredentialsInvalid ErrorCode = "we_chat_credentials_invalid"
	// CodeWebhookEventUnsupported 标识 webhook_event_unsupported 错误
	CodeWebhookEventUnsupported ErrorCode = "webhook_event_unsupported"
	// CodeWebhookNotEnabled 标识 webhook_not_enabled 错误
	CodeWebhookNotEnabled ErrorCode = "webhook_not_enabled"
)

// errorCodeDetails 列出每个公开错误的类别和 HTTP 状态码
var errorCodeDetails = map[ErrorCode]ErrorCodeDetail{
	CodeAccessForbidden:                             {Kind: "forbidden", Status: 403},
	CodeAccountAlreadyExists:                        {Kind: "conflict", Status: 409},
	CodeAccountAudienceRequired:                     {Kind: "forbidden", Status: 403},
	CodeAccountAuthenticationRequired:               {Kind: "unauthenticated", Status: 401},
	CodeAccountDeletionConfirmation:                 {Kind: "invalid", Status: 400},
	CodeAccountIdentifierTaken:                      {Kind: "conflict", Status: 409},
	CodeAccountSecuritySetupRequired:                {Kind: "forbidden", Status: 403},
	CodeAccountSessionExpired:                       {Kind: "unauthenticated", Status: 401},
	CodeAdministratorAccessRequired:                 {Kind: "forbidden", Status: 403},
	CodeAdministratorAccountDisabled:                {Kind: "conflict", Status: 409},
	CodeAdministratorAuthenticationRequired:         {Kind: "forbidden", Status: 403},
	CodeAdministratorCreationRejected:               {Kind: "invalid", Status: 400},
	CodeAdministratorEmailRequired:                  {Kind: "conflict", Status: 409},
	CodeAdministratorEnrolmentRequired:              {Kind: "conflict", Status: 409},
	CodeAdministratorFactorRequired:                 {Kind: "forbidden", Status: 403},
	CodeAdministratorInteractiveRequired:            {Kind: "forbidden", Status: 403},
	CodeAdministratorPasskeyRequired:                {Kind: "conflict", Status: 409},
	CodeAdministratorPhoneRequired:                  {Kind: "conflict", Status: 409},
	CodeAdministratorSelfChangeRejected:             {Kind: "conflict", Status: 409},
	CodeAdministratorSessionExpired:                 {Kind: "unauthenticated", Status: 401},
	CodeAlipayKeysInvalid:                           {Kind: "invalid", Status: 400},
	CodeApplicationCallbackRemoved:                  {Kind: "invalid", Status: 400},
	CodeApplicationChanged:                          {Kind: "conflict", Status: 409},
	CodeApplicationLoginExpired:                     {Kind: "invalid", Status: 400},
	CodeApplicationPolicyInvalid:                    {Kind: "invalid", Status: 400},
	CodeApplicationRedirectInvalid:                  {Kind: "invalid", Status: 400},
	CodeApplicationRegistrationUnavailable:          {Kind: "forbidden", Status: 403},
	CodeApplicationTypeImmutable:                    {Kind: "invalid", Status: 400},
	CodeApplicationUnavailable:                      {Kind: "invalid", Status: 400},
	CodeAssociationAccountChanged:                   {Kind: "conflict", Status: 409},
	CodeAssociationAccountExists:                    {Kind: "conflict", Status: 409},
	CodeAuditExportLimit:                            {Kind: "invalid", Status: 400},
	CodeAuditPersistence:                            {Kind: "unavailable", Status: 503},
	CodeAuthenticationDenied:                        {Kind: "unauthenticated", Status: 401},
	CodeAuthenticationLocked:                        {Kind: "rate_limited", Status: 429},
	CodeAuthenticationRateLimited:                   {Kind: "rate_limited", Status: 429},
	CodeAuthenticationRequired:                      {Kind: "unauthenticated", Status: 401},
	CodeAuthenticationVerification:                  {Kind: "invalid", Status: 400},
	CodeAuthorisationAuthenticationRequired:         {Kind: "invalid", Status: 400},
	CodeAuthorisationCallbackInvalid:                {Kind: "invalid", Status: 400},
	CodeAuthorisationRequestExpired:                 {Kind: "invalid", Status: 400},
	CodeAvatarStorageChanged:                        {Kind: "conflict", Status: 409},
	CodeAvatarStorageInUse:                          {Kind: "conflict", Status: 409},
	CodeAvatarStorageTransfer:                       {Kind: "upstream", Status: 502},
	CodeAvatarStorageUnavailable:                    {Kind: "unavailable", Status: 503},
	CodeAvatarUploadLimit:                           {Kind: "rate_limited", Status: 429},
	CodeAvatarUploadNotConfigured:                   {Kind: "conflict", Status: 409},
	CodeAvatarURLInvalid:                            {Kind: "invalid", Status: 400},
	CodeBrandImageURLInvalid:                        {Kind: "invalid", Status: 400},
	CodeBrandTextInvalid:                            {Kind: "invalid", Status: 400},
	CodeBreachConnectorRequired:                     {Kind: "conflict", Status: 409},
	CodeCacheUnavailable:                            {Kind: "unavailable", Status: 503},
	CodeCallbackOriginInvalid:                       {Kind: "invalid", Status: 400},
	CodeCallbackPortInvalid:                         {Kind: "invalid", Status: 400},
	CodeCaptchaInvalid:                              {Kind: "invalid", Status: 400},
	CodeCaptchaRequired:                             {Kind: "invalid", Status: 400},
	CodeCaptchaUnavailable:                          {Kind: "unavailable", Status: 503},
	CodeCliAdministratorUsage:                       {Kind: "invalid", Status: 400},
	CodeCliUsage:                                    {Kind: "invalid", Status: 400},
	CodeClientHeaderRequired:                        {Kind: "forbidden", Status: 403},
	CodeClientMetadataAddress:                       {Kind: "invalid", Status: 400},
	CodeClientMetadataIdentity:                      {Kind: "invalid", Status: 400},
	CodeClientMetadataInvalid:                       {Kind: "invalid", Status: 400},
	CodeClientMetadataUnavailable:                   {Kind: "unavailable", Status: 503},
	CodeConfidentialApplicationRequired:             {Kind: "invalid", Status: 400},
	CodeConnectorCapabilityInUse:                    {Kind: "conflict", Status: 409},
	CodeConnectorChanged:                            {Kind: "conflict", Status: 409},
	CodeConnectorCredentialsRequired:                {Kind: "invalid", Status: 400},
	CodeConnectorCredentialsUnavailable:             {Kind: "unavailable", Status: 503},
	CodeConnectorEnabled:                            {Kind: "conflict", Status: 409},
	CodeConnectorInvalid:                            {Kind: "invalid", Status: 400},
	CodeConnectorLimit:                              {Kind: "conflict", Status: 409},
	CodeConnectorNotConfigured:                      {Kind: "conflict", Status: 409},
	CodeConnectorNotFound:                           {Kind: "not_found", Status: 404},
	CodeConnectorPolicyReferenced:                   {Kind: "conflict", Status: 409},
	CodeConnectorsUnavailable:                       {Kind: "unavailable", Status: 503},
	CodeConsentDecisionRequired:                     {Kind: "invalid", Status: 400},
	CodeContactIdentifierInvalid:                    {Kind: "invalid", Status: 400},
	CodeContactInUse:                                {Kind: "conflict", Status: 409},
	CodeContactOwnershipRequired:                    {Kind: "invalid", Status: 400},
	CodeContactReauthenticationRequired:             {Kind: "forbidden", Status: 403},
	CodeContactReauthenticationUnavailable:          {Kind: "invalid", Status: 400},
	CodeContactRegistrationUnavailable:              {Kind: "forbidden", Status: 403},
	CodeContactRequired:                             {Kind: "invalid", Status: 400},
	CodeCredentialNameTooLong:                       {Kind: "invalid", Status: 400},
	CodeCSRFInvalid:                                 {Kind: "forbidden", Status: 403},
	CodeCustomDataInvalid:                           {Kind: "invalid", Status: 400},
	CodeDatabaseUnavailable:                         {Kind: "unavailable", Status: 503},
	CodeDefaultMailTemplateRequired:                 {Kind: "invalid", Status: 400},
	CodeDelegatedApplicationsConnected:              {Kind: "conflict", Status: 409},
	CodeDeletionApprovalConfirmation:                {Kind: "invalid", Status: 400},
	CodeDeletionDecisionInvalid:                     {Kind: "invalid", Status: 400},
	CodeDeletionReasonInvalid:                       {Kind: "invalid", Status: 400},
	CodeDeletionReasonLengthInvalid:                 {Kind: "invalid", Status: 400},
	CodeDeletionRequestProcessed:                    {Kind: "conflict", Status: 409},
	CodeDeletionReviewRequired:                      {Kind: "conflict", Status: 409},
	CodeDeletionStatusInvalid:                       {Kind: "invalid", Status: 400},
	CodeDeliveryQueue:                               {Kind: "unavailable", Status: 503},
	CodeDeliveryRetryRejected:                       {Kind: "conflict", Status: 409},
	CodeDeviceAuthorisationExpired:                  {Kind: "invalid", Status: 400},
	CodeDirectPlatformCredentialsRequired:           {Kind: "conflict", Status: 409},
	CodeDisplayNameInvalid:                          {Kind: "invalid", Status: 400},
	CodeDisplayNameTooLong:                          {Kind: "invalid", Status: 400},
	CodeDynamicApplicationChanged:                   {Kind: "conflict", Status: 409},
	CodeDynamicClientConflict:                       {Kind: "conflict", Status: 409},
	CodeDynamicClientRetained:                       {Kind: "conflict", Status: 409},
	CodeDynamicClientUnavailable:                    {Kind: "invalid", Status: 400},
	CodeDynamicMetadataReadOnly:                     {Kind: "invalid", Status: 400},
	CodeEmailAccountExists:                          {Kind: "conflict", Status: 409},
	CodeEmailDeliveryNotConfigured:                  {Kind: "conflict", Status: 409},
	CodeEmailDomainBlocked:                          {Kind: "invalid", Status: 400},
	CodeEmailDomainInvalid:                          {Kind: "invalid", Status: 400},
	CodeEmailInvalid:                                {Kind: "invalid", Status: 400},
	CodeEnabledPublicApplicationRequired:            {Kind: "invalid", Status: 400},
	CodeFieldAddress:                                {Kind: "invalid", Status: 400},
	CodeFieldCallbackOrigin:                         {Kind: "invalid", Status: 400},
	CodeFieldChoice:                                 {Kind: "invalid", Status: 400},
	CodeFieldCodeRequired:                           {Kind: "invalid", Status: 400},
	CodeFieldCollectionSize:                         {Kind: "invalid", Status: 400},
	CodeFieldDuplicate:                              {Kind: "invalid", Status: 400},
	CodeFieldIncompatible:                           {Kind: "invalid", Status: 400},
	CodeFieldJSON:                                   {Kind: "invalid", Status: 400},
	CodeFieldNotificationQuery:                      {Kind: "invalid", Status: 400},
	CodeFieldNotificationRequired:                   {Kind: "invalid", Status: 400},
	CodeFieldNumberRange:                            {Kind: "invalid", Status: 400},
	CodeFieldOpenIDRequired:                         {Kind: "invalid", Status: 400},
	CodeFieldParameterName:                          {Kind: "invalid", Status: 400},
	CodeFieldParameterOrder:                         {Kind: "invalid", Status: 400},
	CodeFieldRequired:                               {Kind: "invalid", Status: 400},
	CodeFieldSenderUnavailable:                      {Kind: "invalid", Status: 400},
	CodeFieldText:                                   {Kind: "invalid", Status: 400},
	CodeFieldTextLength:                             {Kind: "invalid", Status: 400},
	CodeFieldTranslations:                           {Kind: "invalid", Status: 400},
	CodeFieldType:                                   {Kind: "invalid", Status: 400},
	CodeFieldUnknown:                                {Kind: "invalid", Status: 400},
	CodeIdentitySettingsInvalid:                     {Kind: "invalid", Status: 400},
	CodeImageContentTypeRequired:                    {Kind: "unsupported_media", Status: 415},
	CodeImageInvalid:                                {Kind: "invalid", Status: 400},
	CodeImageProcessingBusy:                         {Kind: "rate_limited", Status: 429},
	CodeImpersonationClient:                         {Kind: "unauthenticated", Status: 401},
	CodeInteractionAuthentication:                   {Kind: "invalid", Status: 400},
	CodeInteractionConsumed:                         {Kind: "invalid", Status: 400},
	CodeInteractionIncomplete:                       {Kind: "invalid", Status: 400},
	CodeInternalError:                               {Kind: "internal", Status: 500},
	CodeInvitationEmailExists:                       {Kind: "conflict", Status: 409},
	CodeJSONContentTypeRequired:                     {Kind: "unsupported_media", Status: 415},
	CodeLastAdministratorDeletion:                   {Kind: "conflict", Status: 409},
	CodeLastAdministratorFactor:                     {Kind: "conflict", Status: 409},
	CodeLastAdministratorRequired:                   {Kind: "conflict", Status: 409},
	CodeLegalURLInvalid:                             {Kind: "invalid", Status: 400},
	CodeLinkRequestQueue:                            {Kind: "unavailable", Status: 503},
	CodeLogoutReceiptExpired:                        {Kind: "invalid", Status: 400},
	CodeLogoutURLInvalid:                            {Kind: "invalid", Status: 400},
	CodeLogoutURLLength:                             {Kind: "invalid", Status: 400},
	CodeMailTemplateInvalid:                         {Kind: "invalid", Status: 400},
	CodeMaintenanceUnavailable:                      {Kind: "unavailable", Status: 503},
	CodeManagementCredentialLimit:                   {Kind: "conflict", Status: 409},
	CodeMediaTypeUnsupported:                        {Kind: "unsupported_media", Status: 415},
	CodeMessageConnectorReferenced:                  {Kind: "conflict", Status: 409},
	CodeMessageRoutesInvalid:                        {Kind: "invalid", Status: 400},
	CodeNativeInteractionChanged:                    {Kind: "conflict", Status: 409},
	CodeNativeLoginExpired:                          {Kind: "invalid", Status: 400},
	CodeNativePlatformLoginRejected:                 {Kind: "invalid", Status: 400},
	CodeOauthAccessDenied:                           {Kind: "invalid", Status: 400},
	CodeOauthAuthorisationPending:                   {Kind: "invalid", Status: 400},
	CodeOauthClientRejected:                         {Kind: "invalid", Status: 400},
	CodeOauthExpiredToken:                           {Kind: "invalid", Status: 400},
	CodeOauthInvalidClient:                          {Kind: "unauthenticated", Status: 401},
	CodeOauthInvalidGrant:                           {Kind: "invalid", Status: 400},
	CodeOauthInvalidRequest:                         {Kind: "invalid", Status: 400},
	CodeOauthInvalidScope:                           {Kind: "invalid", Status: 400},
	CodeOauthMethodNotAllowed:                       {Kind: "method_not_allowed", Status: 405},
	CodeOauthRequestURIUnsupported:                  {Kind: "invalid", Status: 400},
	CodeOauthServiceUnavailable:                     {Kind: "unavailable", Status: 503},
	CodeOauthSlowDown:                               {Kind: "invalid", Status: 400},
	CodeOauthTemporarilyUnavailable:                 {Kind: "rate_limited", Status: 429},
	CodeOauthUnauthorisedClient:                     {Kind: "invalid", Status: 400},
	CodeOauthUnsupportedGrantType:                   {Kind: "invalid", Status: 400},
	CodeOIDCAccessTokenInvalid:                      {Kind: "unauthenticated", Status: 401},
	CodeOIDCFamilyRevocationUnavailable:             {Kind: "unavailable", Status: 503},
	CodeOriginUntrusted:                             {Kind: "forbidden", Status: 403},
	CodeOriginalAuthenticationRequired:              {Kind: "forbidden", Status: 403},
	CodePasskeyCapacityReached:                      {Kind: "conflict", Status: 409},
	CodePasskeyReauthenticationRequired:             {Kind: "forbidden", Status: 403},
	CodePasswordBlockedWord:                         {Kind: "invalid", Status: 400},
	CodePasswordBreachUnavailable:                   {Kind: "unavailable", Status: 503},
	CodePasswordBreached:                            {Kind: "invalid", Status: 400},
	CodePasswordByteLength:                          {Kind: "invalid", Status: 400},
	CodePasswordClasses:                             {Kind: "invalid", Status: 400},
	CodePasswordLength:                              {Kind: "invalid", Status: 400},
	CodePasswordRecoveryChannelRequired:             {Kind: "conflict", Status: 409},
	CodePasswordRepeated:                            {Kind: "invalid", Status: 400},
	CodePasswordUnchanged:                           {Kind: "invalid", Status: 400},
	CodePasswordUserInfo:                            {Kind: "invalid", Status: 400},
	CodePersonalPasswordRecoveryRequired:            {Kind: "conflict", Status: 409},
	CodePersonalTokenLimit:                          {Kind: "conflict", Status: 409},
	CodePhoneCountryCodeRequired:                    {Kind: "invalid", Status: 400},
	CodePhoneInvalid:                                {Kind: "invalid", Status: 400},
	CodePlatformAppIDMismatch:                       {Kind: "conflict", Status: 409},
	CodePlatformAppIDRegistered:                     {Kind: "conflict", Status: 409},
	CodePlatformApplicationInUse:                    {Kind: "conflict", Status: 409},
	CodePlatformApplicationUnavailable:              {Kind: "conflict", Status: 409},
	CodePlatformAuthorisationChanged:                {Kind: "conflict", Status: 409},
	CodePlatformAuthorisationConnected:              {Kind: "conflict", Status: 409},
	CodePlatformAuthorisationCredentialsUnavailable: {Kind: "conflict", Status: 409},
	CodePlatformAuthorisationStateChanged:           {Kind: "conflict", Status: 409},
	CodePlatformAuthorisationUnavailable:            {Kind: "unavailable", Status: 503},
	CodePlatformAuthorisationUnverified:             {Kind: "conflict", Status: 409},
	CodePlatformConfigurationChanged:                {Kind: "conflict", Status: 409},
	CodePlatformConnectionInputInvalid:              {Kind: "invalid", Status: 400},
	CodePlatformConnectionLimit:                     {Kind: "conflict", Status: 409},
	CodePlatformConnectionRetained:                  {Kind: "conflict", Status: 409},
	CodePlatformConnectionUnavailable:               {Kind: "conflict", Status: 409},
	CodePlatformCredentialsInvalid:                  {Kind: "invalid", Status: 400},
	CodePlatformIdentityImmutable:                   {Kind: "invalid", Status: 400},
	CodePlatformIdentityLinked:                      {Kind: "conflict", Status: 409},
	CodePlatformInput:                               {Kind: "invalid", Status: 400},
	CodePlatformNotConfigured:                       {Kind: "conflict", Status: 409},
	CodePlatformRejected:                            {Kind: "invalid", Status: 400},
	CodePlatformSignature:                           {Kind: "invalid", Status: 400},
	CodePlatformUnavailable:                         {Kind: "unavailable", Status: 503},
	CodePolicyCacheUnavailable:                      {Kind: "unavailable", Status: 503},
	CodePolicyUnavailable:                           {Kind: "unavailable", Status: 503},
	CodeProfileAddress:                              {Kind: "invalid", Status: 400},
	CodeProfileAddressField:                         {Kind: "invalid", Status: 400},
	CodeProfileBirthdate:                            {Kind: "invalid", Status: 400},
	CodeProfileField:                                {Kind: "invalid", Status: 400},
	CodeProfileLocale:                               {Kind: "invalid", Status: 400},
	CodeProfileObject:                               {Kind: "invalid", Status: 400},
	CodeProfileText:                                 {Kind: "invalid", Status: 400},
	CodeProfileTimezone:                             {Kind: "invalid", Status: 400},
	CodeProfileURL:                                  {Kind: "invalid", Status: 400},
	CodePublicApplicationRequired:                   {Kind: "invalid", Status: 400},
	CodeReauthenticationLocked:                      {Kind: "rate_limited", Status: 429},
	CodeRecentAuthenticationRequired:                {Kind: "forbidden", Status: 403},
	CodeRecentMFARequired:                           {Kind: "forbidden", Status: 403},
	CodeRecordNotFound:                              {Kind: "not_found", Status: 404},
	CodeRecoveryMethodRequired:                      {Kind: "conflict", Status: 409},
	CodeRegistrationProfileInvalid:                  {Kind: "invalid", Status: 400},
	CodeRegistrationUnavailable:                     {Kind: "forbidden", Status: 403},
	CodeRequestInvalid:                              {Kind: "invalid", Status: 400},
	CodeRequestRateLimited:                          {Kind: "rate_limited", Status: 429},
	CodeRequestTooLarge:                             {Kind: "too_large", Status: 413},
	CodeResourceConflict:                            {Kind: "conflict", Status: 409},
	CodeResourceNotFound:                            {Kind: "not_found", Status: 404},
	CodeSearchTextTooLong:                           {Kind: "invalid", Status: 400},
	CodeSecondFactorLocked:                          {Kind: "rate_limited", Status: 429},
	CodeSecondFactorRequired:                        {Kind: "forbidden", Status: 403},
	CodeSecurityEmailConnectorRequired:              {Kind: "conflict", Status: 409},
	CodeSecuritySMSConnectorRequired:                {Kind: "conflict", Status: 409},
	CodeServiceUnavailable:                          {Kind: "unavailable", Status: 503},
	CodeSessionUnavailable:                          {Kind: "unavailable", Status: 503},
	CodeSettingsChanged:                             {Kind: "conflict", Status: 409},
	CodeSigningKeyReloadFailed:                      {Kind: "conflict", Status: 409},
	CodeSMSTemplateInvalid:                          {Kind: "invalid", Status: 400},
	CodeStorageLocationInUse:                        {Kind: "conflict", Status: 409},
	CodeTemplateVariableInvalid:                     {Kind: "invalid", Status: 400},
	CodeTemporaryAccessAccountDisabled:              {Kind: "conflict", Status: 409},
	CodeTemporaryAccessDurationInvalid:              {Kind: "invalid", Status: 400},
	CodeTemporaryPasswordLengthInvalid:              {Kind: "invalid", Status: 400},
	CodeTimestampInvalid:                            {Kind: "invalid", Status: 400},
	CodeTOTPAlreadyEnabled:                          {Kind: "conflict", Status: 409},
	CodeTOTPCodeInvalid:                             {Kind: "invalid", Status: 400},
	CodeTOTPEnrolmentExpired:                        {Kind: "invalid", Status: 400},
	CodeTOTPNotEnabled:                              {Kind: "conflict", Status: 409},
	CodeUIDInvalid:                                  {Kind: "invalid", Status: 400},
	CodeUserDeletionConfirmation:                    {Kind: "invalid", Status: 400},
	CodeUserFilterInvalid:                           {Kind: "invalid", Status: 400},
	CodeUserNotFound:                                {Kind: "not_found", Status: 404},
	CodeUserProfileChanged:                          {Kind: "conflict", Status: 409},
	CodeUsernameAuthenticationRequired:              {Kind: "forbidden", Status: 403},
	CodeUsernameInvalid:                             {Kind: "invalid", Status: 400},
	CodeUsernameTaken:                               {Kind: "conflict", Status: 409},
	CodeVerificationDeliveryLimited:                 {Kind: "rate_limited", Status: 429},
	CodeVerificationDeliveryUnavailable:             {Kind: "unavailable", Status: 503},
	CodeVerificationExpired:                         {Kind: "invalid", Status: 400},
	CodeVerificationPurposeInvalid:                  {Kind: "invalid", Status: 400},
	CodeVerifiedAccountDisabled:                     {Kind: "forbidden", Status: 403},
	CodeVerifiedAccountMissing:                      {Kind: "not_found", Status: 404},
	CodeVerifiedEmailAccountRequired:                {Kind: "conflict", Status: 409},
	CodeWeChatCredentialsInvalid:                    {Kind: "invalid", Status: 400},
	CodeWebhookEventUnsupported:                     {Kind: "invalid", Status: 400},
	CodeWebhookNotEnabled:                           {Kind: "conflict", Status: 409},
}
