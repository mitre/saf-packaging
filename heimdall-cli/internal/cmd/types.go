package cmd

// Paths — match the RPM layout.
const (
	EnvFile     = "/etc/heimdall-server/backend.env"
	ServiceName = "heimdall-server"
	AppDir      = "/usr/share/heimdall-server"
	DataDir     = "/var/lib/heimdall-server"
	LibExecDir  = "/usr/libexec/heimdall-server"
	CertDir     = "/etc/pki/heimdall-server"
)

// SecretsSet lists env keys whose values must be masked in output.
var SecretsSet = map[string]bool{
	"DATABASE_PASSWORD":   true,
	"JWT_SECRET":          true,
	"API_KEY_SECRET":      true,
	"OKTA_CLIENTSECRET":   true,
	"GITHUB_CLIENTSECRET": true,
	"GITLAB_SECRET":       true,
	"GOOGLE_CLIENTSECRET": true,
	"OIDC_CLIENT_SECRET":  true,
	"LDAP_PASSWORD":       true,
}

// PasswordRules holds password complexity settings.
type PasswordRules struct {
	MinLength      int
	RequireClasses int
	MaxConsecutive int
}

// DefaultPasswordRules returns the defaults matching upstream libs/password-complexity.
func DefaultPasswordRules() PasswordRules {
	return PasswordRules{
		MinLength:      15,
		RequireClasses: 4,
		MaxConsecutive: 4,
	}
}
