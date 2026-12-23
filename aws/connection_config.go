package aws

import (
	"fmt"
	"slices"
	"strings"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type awsConfig struct {
	Regions               []string `hcl:"regions,optional"`
	DefaultRegion         *string  `hcl:"default_region"`
	Profile               *string  `hcl:"profile"`
	AccessKey             *string  `hcl:"access_key"`
	SecretKey             *string  `hcl:"secret_key"`
	SessionToken          *string  `hcl:"session_token"`
	MaxErrorRetryAttempts *int     `hcl:"max_error_retry_attempts"`
	MinErrorRetryDelay    *int     `hcl:"min_error_retry_delay"`
	IgnoreErrorMessages   []string `hcl:"ignore_error_messages,optional"`
	IgnoreErrorCodes      []string `hcl:"ignore_error_codes,optional"`
	EndpointUrl           *string  `hcl:"endpoint_url"`
	S3ForcePathStyle      *bool    `hcl:"s3_force_path_style"`
}

func ConfigInstance() interface{} {
	return &awsConfig{}
}

// GetConfig :: retrieve and cast connection config from query data
func GetConfig(connection *plugin.Connection) awsConfig {
	if connection == nil {
		return awsConfig{}
	}
	raw := connection.GetConfig()
	if raw == nil {
		return awsConfig{}
	}
	config, _ := raw.(awsConfig)

	if config.Regions != nil {
		if len(config.Regions) == 0 {
			// Setting "regions = []" in the connection config is not valid
			errorMessage := fmt.Sprintf("connection %s has invalid value for \"regions\", it must contain at least 1 region.", connection.Name)
			panic(errorMessage)
		}

		// Build a new slice. The connection config is shared by concurrent
		// hydrate calls, so writing to config.Regions in place is a data race.
		regions := make([]string, len(config.Regions))
		for i, r := range config.Regions {
			regions[i] = NormalizeRegion(r)
		}
		if !slices.ContainsFunc(regions, func(r string) bool { return !strings.HasPrefix(r, "!") }) {
			// Only exclusions would match no region, so every query would return no rows
			panic(fmt.Sprintf("connection %s has invalid value for \"regions\", it must contain at least 1 region that is not excluded with \"!\".", connection.Name))
		}
		config.Regions = regions
	}

	return config
}

func NormalizeRegion(region string) string {
	// ensure regions are lower case, to work consistently in matching
	// and comparisons
	return strings.ToLower(region)
}
