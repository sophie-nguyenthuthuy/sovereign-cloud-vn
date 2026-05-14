// Package config loads runtime configuration for the API service.
//
// Precedence (highest first): explicit env vars, /etc/scvn/api.yaml, defaults.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPAddr     string `mapstructure:"http_addr"`
	Region       string `mapstructure:"region"`        // e.g. vn-hn-1
	DatabaseURL  string `mapstructure:"database_url"`
	JWTPublicKey string `mapstructure:"jwt_public_key"`
	OTLPEndpoint string `mapstructure:"otlp_endpoint"`

	BillingURL     string `mapstructure:"billing_url"`
	ComplianceURL  string `mapstructure:"compliance_url"`
	K8sBrokerURL   string `mapstructure:"k8s_broker_url"`
	BareMetalURL   string `mapstructure:"baremetal_url"`
	ContractsURL   string `mapstructure:"contracts_url"`

	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

var allowedRegions = map[string]struct{}{
	"vn-hn-1":  {},
	"vn-hcm-1": {},
	"vn-dn-1":  {},
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetEnvPrefix("SCVN_API")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.SetDefault("http_addr", ":8080")
	v.SetDefault("region", "vn-hn-1")
	v.SetDefault("otlp_endpoint", "")
	v.SetDefault("allowed_origins", []string{"https://portal.scvn.example"})

	v.SetConfigName("api")
	v.SetConfigType("yaml")
	v.AddConfigPath("/etc/scvn")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return errors.New("database_url is required")
	}
	if c.JWTPublicKey == "" {
		return errors.New("jwt_public_key is required")
	}
	if _, ok := allowedRegions[c.Region]; !ok {
		return fmt.Errorf("region %q not in the allowed VN region list", c.Region)
	}
	return nil
}
