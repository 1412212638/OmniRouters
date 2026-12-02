import type { User } from '@/features/users/types'

// ============================================================================
// API Payloads
// ============================================================================

export interface LoginPayload {
  username: string
  password: string
  turnstile?: string
}

export interface TwoFAPayload {
  code: string
}

export interface RegisterPayload {
  username: string
  password: string
  email?: string
  verification_code?: string
  aff_code?: string
  turnstile?: string
}

export interface PasswordResetPayload {
  email: string
  turnstile?: string
}

export interface EmailVerificationPayload {
  email: string
  turnstile?: string
}

export interface BindEmailPayload {
  email: string
  code: string
}

// ============================================================================
// API Responses
// ============================================================================

export interface LoginResponse {
  success: boolean
  message: string
  data?: {
    require_2fa?: boolean
    id?: number
    access_token?: string
    token_type?: string
    access_expires_at?: number
    user?: User
  }
}

export interface Login2FAResponse {
  success: boolean
  message: string
  data?: ({ user: User } | (User & { user?: undefined })) & {
    access_token?: string
    token_type?: string
    access_expires_at?: number
  }
}

export interface ApiResponse {
  success: boolean
  message: string
  data?: unknown
}

// ============================================================================
// System Status
// ============================================================================

export interface SystemStatus {
  success?: boolean
  message?: string
  data?: {
    version?: string
    system_name?: string
    logo?: string
    github_oauth?: boolean
    github_client_id?: string
    discord_oauth?: boolean
    discord_client_id?: string
    oidc_enabled?: boolean
    oidc_authorization_endpoint?: string
    oidc_client_id?: string
    oidc_display_name?: string
    linuxdo_oauth?: boolean
    linuxdo_client_id?: string
    telegram_oauth?: boolean
    passkey_login?: boolean
    two_fa_enrollment_enabled?: boolean
    wechat_login?: boolean
    wechat_qrcode?: string
    wechat_qr_code?: string
    wechat_qrcode_image_url?: string
    wechat_qr_code_image_url?: string
    wechat_account_qrcode_image_url?: string
    WeChatAccountQRCodeImageURL?: string
    wechat_official_login?: boolean
    wechat_official_name?: string
    wechat_official_qrcode?: string
    turnstile_check?: boolean
    turnstile_site_key?: string
    email_verification?: boolean
    self_use_mode_enabled?: boolean
    organization_enabled?: boolean
    account_invoicing_enabled?: boolean
    account_invoicing_admin_enabled?: boolean
    display_in_currency?: boolean
    display_token_stat_enabled?: boolean
    quota_per_unit?: number
    quota_display_type?: string
    usd_exchange_rate?: number
    custom_currency_symbol?: string
    custom_currency_exchange_rate?: number
    demo_site_enabled?: boolean
    user_agreement_enabled?: boolean
    privacy_policy_enabled?: boolean
    oauth_register_enabled?: boolean
    register_enabled?: boolean
    password_login_enabled?: boolean
    sms_auth_enabled?: boolean
    password_register_enabled?: boolean
    model_square_theme?: string
    model_square_carousel?: ModelSquareCarouselItem[]
    model_square_show_usage_metrics?: boolean
    custom_oauth_providers?: CustomOAuthProviderInfo[]
    public_billing?: PublicBillingInfo
    [key: string]: unknown
  }
  // Allow direct access to common properties
  version?: string
  system_name?: string
  logo?: string
  github_oauth?: boolean
  github_client_id?: string
  discord_oauth?: boolean
  discord_client_id?: string
  oidc_enabled?: boolean
  oidc_authorization_endpoint?: string
  oidc_client_id?: string
  oidc_display_name?: string
  linuxdo_oauth?: boolean
  linuxdo_client_id?: string
  telegram_oauth?: boolean
  passkey_login?: boolean
  two_fa_enrollment_enabled?: boolean
  wechat_login?: boolean
  wechat_qrcode?: string
  wechat_qr_code?: string
  wechat_qrcode_image_url?: string
  wechat_qr_code_image_url?: string
  wechat_account_qrcode_image_url?: string
  WeChatAccountQRCodeImageURL?: string
  wechat_official_login?: boolean
  wechat_official_name?: string
  wechat_official_qrcode?: string
  turnstile_check?: boolean
  turnstile_site_key?: string
  email_verification?: boolean
  self_use_mode_enabled?: boolean
  organization_enabled?: boolean
  account_invoicing_enabled?: boolean
  account_invoicing_admin_enabled?: boolean
  display_in_currency?: boolean
  display_token_stat_enabled?: boolean
  quota_per_unit?: number
  quota_display_type?: string
  usd_exchange_rate?: number
  custom_currency_symbol?: string
  custom_currency_exchange_rate?: number
  demo_site_enabled?: boolean
  user_agreement_enabled?: boolean
  privacy_policy_enabled?: boolean
  oauth_register_enabled?: boolean
  register_enabled?: boolean
  password_login_enabled?: boolean
  sms_auth_enabled?: boolean
  password_register_enabled?: boolean
  model_square_theme?: string
  model_square_carousel?: ModelSquareCarouselItem[]
  model_square_show_usage_metrics?: boolean
  custom_oauth_providers?: CustomOAuthProviderInfo[]
  public_billing?: PublicBillingInfo
  [key: string]: unknown
}

export interface PublicBillingInfo {
  currency_display_type?: string
  currency_symbol?: string
  minimum_topup?: number
  minimum_topup_enabled?: boolean
  registration_credit_enabled?: boolean
}

export interface ModelSquareCarouselItem {
  id?: number
  title: string
  description: string
  image: string
  enabled?: boolean
  sort?: number
}

// ============================================================================
// OAuth
// ============================================================================

export interface OAuthProvider {
  name: string
  type: 'github' | 'discord' | 'oidc' | 'linuxdo' | 'telegram' | 'wechat'
  enabled: boolean
  clientId?: string
  authEndpoint?: string
}

export interface CustomOAuthProviderInfo {
  id: number
  name: string
  slug: string
  icon: string
  client_id: string
  authorization_endpoint: string
  scopes: string
}

// ============================================================================
// Form Props
// ============================================================================

export type LoginMode = 'options' | 'email' | 'wechat' | 'phone'

export interface AuthFormProps extends React.HTMLAttributes<HTMLFormElement> {
  redirectTo?: string
  loginMode?: LoginMode
  onLoginModeChange?: (mode: LoginMode) => void
}
