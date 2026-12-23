package aws

import (
	"slices"
	"testing"
)

func TestAwsLastResortRegionFromRegionWildcard(t *testing.T) {
	testCases := []struct {
		name           string
		regionWildcard string
		expected       string
	}{
		// Commercial regions resolve to us-east-1
		{"commercial us", "us-west-2", "us-east-1"},
		{"commercial us wildcard", "us-*", "us-east-1"},
		{"commercial eu", "eu-west-1", "us-east-1"},
		{"commercial ap", "ap-southeast-6", "us-east-1"},
		{"commercial af", "af-south-1", "us-east-1"},
		{"commercial ca", "ca-central-1", "us-east-1"},
		{"commercial me", "me-central-1", "us-east-1"},
		{"commercial sa", "sa-east-1", "us-east-1"},
		// Israel (Tel Aviv) and Mexico (Central) — added to the commercial prefix list
		{"commercial il", "il-central-1", "us-east-1"},
		{"commercial il wildcard", "il-*", "us-east-1"},
		{"commercial mx", "mx-central-1", "us-east-1"},
		{"commercial mx wildcard", "mx-*", "us-east-1"},
		// Obscure partitions take precedence over commercial prefixes
		{"gov", "us-gov-west-1", "us-gov-west-1"},
		{"gov wildcard", "us-gov-*", "us-gov-west-1"},
		{"china", "cn-north-1", "cn-northwest-1"},
		{"china wildcard", "cn-*", "cn-northwest-1"},
		{"isob", "us-isob-east-1", "us-isob-east-1"},
		{"iso", "us-iso-east-1", "us-iso-east-1"},
		// An excluded region says nothing about the partition
		{"excluded", "!cn-north-1", ""},
		// Unknown partition resolves to empty string
		{"unknown", "crap", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := awsLastResortRegionFromRegionWildcard(tc.regionWildcard)
			if got != tc.expected {
				t.Errorf("awsLastResortRegionFromRegionWildcard(%q) = %q, want %q", tc.regionWildcard, got, tc.expected)
			}
		})
	}
}

func TestFilterRegionsByPatterns(t *testing.T) {
	validRegions := []string{"us-east-1", "us-west-2", "eu-west-1", "me-south-1", "me-central-1"}

	testCases := []struct {
		name     string
		patterns []string
		expected []string
	}{
		{"all", []string{"*"}, validRegions},
		{"overlapping patterns", []string{"us-*", "us-east-1"}, []string{"us-east-1", "us-west-2"}},
		{"region that is not enabled", []string{"us-east-1", "ap-south-1"}, []string{"us-east-1"}},
		{"exclude a region", []string{"*", "!me-south-1"}, []string{"us-east-1", "us-west-2", "eu-west-1", "me-central-1"}},
		{"exclude with a wildcard", []string{"*", "!me-*"}, []string{"us-east-1", "us-west-2", "eu-west-1"}},
		{"exclusion listed first", []string{"!us-west-2", "us-*"}, []string{"us-east-1"}},
		{"exclusion wins over an exact region", []string{"us-east-1", "us-west-2", "!us-west-2"}, []string{"us-east-1"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := filterRegionsByPatterns(tc.patterns, validRegions)
			if !slices.Equal(got, tc.expected) {
				t.Errorf("filterRegionsByPatterns(%v) = %v, want %v", tc.patterns, got, tc.expected)
			}
		})
	}
}
