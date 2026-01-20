package config

// AuthConfig contains configuration for authentication and session management
type AuthConfig struct {
	// Session durations
	AccessTokenDuration  int `json:"access_token_duration_minutes" mapstructure:"access_token_duration_minutes"`
	RefreshTokenDuration int `json:"refresh_token_duration_days" mapstructure:"refresh_token_duration_days"`
	MaxRefreshDuration   int `json:"max_refresh_duration_days" mapstructure:"max_refresh_duration_days"`

	// Password requirements
	MinPasswordLength int  `json:"min_password_length" mapstructure:"min_password_length"`
	MaxPasswordLength int  `json:"max_password_length" mapstructure:"max_password_length"`
	RequireUppercase  bool `json:"require_uppercase" mapstructure:"require_uppercase"`
	RequireLowercase  bool `json:"require_lowercase" mapstructure:"require_lowercase"`
	RequireNumbers    bool `json:"require_numbers" mapstructure:"require_numbers"`
	RequireSpecial    bool `json:"require_special" mapstructure:"require_special"`

	// Rate limiting
	MaxLoginAttempts     int `json:"max_login_attempts" mapstructure:"max_login_attempts"`
	LoginAttemptWindow   int `json:"login_attempt_window_minutes" mapstructure:"login_attempt_window_minutes"`
	LockoutDuration      int `json:"lockout_duration_minutes" mapstructure:"lockout_duration_minutes"`

	// MFA
	MFARequired           bool   `json:"mfa_required" mapstructure:"mfa_required"`
	SMSCodeExpiryMinutes  int    `json:"sms_code_expiry_minutes" mapstructure:"sms_code_expiry_minutes"`
	TOTPCodeLength        int    `json:"totp_code_length" mapstructure:"totp_code_length"`

	// Session security
	SessionCookieSecure   bool   `json:"session_cookie_secure" mapstructure:"session_cookie_secure"`
	SessionCookieHTTPOnly bool   `json:"session_cookie_httponly" mapstructure:"session_cookie_httponly"`
	SessionCookieSameSite string `json:"session_cookie_samesite" mapstructure:"session_cookie_samesite"`

	// Token security
	TokenSigningAlgorithm string `json:"token_signing_algorithm" mapstructure:"token_signing_algorithm"`
	TokenIssuer          string `json:"token_issuer" mapstructure:"token_issuer"`
	TokenAudience        string `json:"token_audience" mapstructure:"token_audience"`
}

// DefaultAuthConfig returns default authentication configuration
func DefaultAuthConfig() *AuthConfig {
	return &AuthConfig{
		// Session durations
		AccessTokenDuration:  15,  // 15 minutes
		RefreshTokenDuration: 30,  // 30 days
		MaxRefreshDuration:   90,  // 90 days

		// Password requirements
		MinPasswordLength: 12,
		MaxPasswordLength: 128,
		RequireUppercase:  true,
		RequireLowercase:  true,
		RequireNumbers:    true,
		RequireSpecial:    true,

		// Rate limiting
		MaxLoginAttempts:   5,
		LoginAttemptWindow: 15, // 15 minutes
		LockoutDuration:    30, // 30 minutes

		// MFA
		MFARequired:          false, // Optional per user
		SMSCodeExpiryMinutes: 5,
		TOTPCodeLength:       6,

		// Session security
		SessionCookieSecure:   true,
		SessionCookieHTTPOnly: true,
		SessionCookieSameSite: "strict",

		// Token security
		TokenSigningAlgorithm: "RS256",
		TokenIssuer:          "fisky",
		TokenAudience:        "fisky-api",
	}
}

// DemoAuthConfig returns relaxed configuration for demo environments
func DemoAuthConfig() *AuthConfig {
	cfg := DefaultAuthConfig()
	// Relax some security for demo
	cfg.MaxLoginAttempts = 10
	cfg.LoginAttemptWindow = 30
	cfg.LockoutDuration = 5
	cfg.MFARequired = false
	return cfg
}
