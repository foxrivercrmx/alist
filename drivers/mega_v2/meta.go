package mega_v2

import (
	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/op"
)

type Addition struct {
	// Authentication credentials
	Email    string `json:"email" required:"true" help:"MEGA account email"`
	Password string `json:"password" required:"true" help:"MEGA account password"`

	// Optional 2FA
	TwoFACode   string `json:"two_fa_code" required:"false" help:"2FA 6-digit code, filling in the 2FA code alone will not support reloading driver"`
	TwoFASecret string `json:"two_fa_secret" required:"false" help:"2FA secret (base32)"`

	// Optional root folder (empty = root cloud drive)
	RootFolderID string `json:"root_folder_id" required:"false" help:"MEGA node hash for root folder (leave empty for Cloud Drive root)"`

	// Control Plane configuration
	RouterURL string `json:"router_url" required:"true" help:"Base URL of Smart Router / Egress Node (e.g., https://router.example.com)"`

	// Security settings
	HMACSecret string `json:"hmac_secret" required:"true" help:"Shared secret for HMAC-SHA256 signature (must match Smart Router config)"`
	TokenTTL   int    `json:"token_ttl" type:"number" default:"3600" help:"Signed URL validity duration in seconds"`

	// Provider tag for multi-instance routing
	ProviderTag string `json:"provider_tag" default:"mega" help:"Provider identifier for Smart Router routing"`
}

var config = driver.Config{
	Name:      "MegaV2",
	LocalSort: true,
	OnlyLocal: false,
	OnlyProxy: false,
	// NoCache: false is default - allows HTTP 302 redirect or Down proxy URL
}

func init() {
	op.RegisterDriver(func() driver.Driver {
		return &MegaV2{}
	})
}
