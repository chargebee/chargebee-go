package chargebee

import (
	"fmt"
	"net/http"
	"time"

	"github.com/chargebee/chargebee-go/v4/telemetry"
)

type ClientConfig struct {
	ApiKey           string
	SiteName         string
	ChargebeeDomain  string
	Protocol         string
	RetryConfig      *RetryConfig
	EnableDebugLogs  bool
	HTTPClient       *http.Client
	RequestHeaders   *http.Header
	TelemetryAdapter telemetry.TelemetryAdapter
	// UserAgentSuffix is appended to the User-Agent header of every request,
	// after "; ". Libraries built on the SDK use it to identify themselves,
	// such as "Cashier-Go v0.1.0".
	UserAgentSuffix string
}

type RetryConfig struct {
	Enabled    bool
	MaxRetries int
	DelayMs    int
	RetryOn    []int
}

var (
	ConfigHTTPTimeout           = 80 * time.Second
	ConfigExportWaitInSecs      = 3 * time.Second
	ConfigTimeMachineWaitInSecs = 3 * time.Second
)

var defaultHTTPClient = &http.Client{Timeout: ConfigHTTPTimeout}

const (
	APIVersion = "v2"
	Charset    = "UTF-8"
)

type ctxKey string

const configCtxKey ctxKey = "config"

// NewClientConfig creates a new ClientConfig with the default HTTP client
// and retry config.
func NewClientConfig(siteName string, apiKey string) *ClientConfig {
	if siteName == "" || apiKey == "" {
		panic("Chargebee siteName and apiKey cannot be empty")
	}
	return &ClientConfig{
		SiteName:   siteName,
		ApiKey:     apiKey,
		HTTPClient: defaultHTTPClient,
		RetryConfig: &RetryConfig{
			Enabled:    true,
			MaxRetries: 3,
			DelayMs:    500,
			RetryOn:    []int{500, 502, 503, 504},
		},
		RequestHeaders: &http.Header{},
	}
}

func (config *ClientConfig) apiBaseUrl(subDomain string) string {
	if config.Protocol == "" {
		config.Protocol = "https"
	}
	if config.ChargebeeDomain != "" {
		if subDomain != "" {
			return fmt.Sprintf("%v://%v.%v.%v/api/%v", config.Protocol, config.SiteName, subDomain, config.ChargebeeDomain, APIVersion)
		}
		return fmt.Sprintf("%v://%v.%v/api/%v", config.Protocol, config.SiteName, config.ChargebeeDomain, APIVersion)
	}
	if subDomain != "" {
		return fmt.Sprintf("https://%v.%v.chargebee.com/api/%v", config.SiteName, subDomain, APIVersion)
	}
	return fmt.Sprintf("https://%v.chargebee.com/api/%v", config.SiteName, APIVersion)
}
