package aws

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestKmsKeySpecForPostQuantumKeys(t *testing.T) {
	cases := map[string]struct {
		response string
		want     map[string]string
	}{
		"ML-DSA signing key": {
			response: `{"KeyMetadata": {
				"KeyId": "11111111-2222-3333-4444-555555555555",
				"KeySpec": "ML_DSA_65",
				"KeyUsage": "SIGN_VERIFY",
				"SigningAlgorithms": ["ML_DSA_SHAKE_256"]
			}}`,
			want: map[string]string{
				"key_spec":           `"ML_DSA_65"`,
				"signing_algorithms": `["ML_DSA_SHAKE_256"]`,
			},
		},
		"ML-KEM key": {
			response: `{"KeyMetadata": {
				"KeyId": "11111111-2222-3333-4444-555555555556",
				"KeySpec": "ML_KEM_768",
				"KeyUsage": "ENCAPSULATE_DECAPSULATE",
				"EncapsulationAlgorithms": ["ML_KEM"]
			}}`,
			want: map[string]string{
				"key_spec":                 `"ML_KEM_768"`,
				"encapsulation_algorithms": `["ML_KEM"]`,
			},
		},
	}

	table := tableAwsKmsKey(t.Context())
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Amz-Target") != "TrentService.DescribeKey" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/x-amz-json-1.1")
				_, _ = io.WriteString(w, tc.response)
			}))
			defer server.Close()

			client := kms.New(kms.Options{
				Region:       "us-east-1",
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
				HTTPClient:   server.Client(),
			})
			output, err := client.DescribeKey(t.Context(), &kms.DescribeKeyInput{KeyId: aws.String("example")})
			if err != nil {
				t.Fatal(err)
			}

			for column, want := range tc.want {
				index := slices.IndexFunc(table.Columns, func(c *plugin.Column) bool { return c.Name == column })
				if index == -1 {
					t.Fatalf("kms key table has no %s column", column)
				}
				value, err := table.Columns[index].Transform.Execute(t.Context(), &transform.TransformData{HydrateItem: output, ColumnName: column})
				if err != nil {
					t.Fatal(err)
				}
				got, _ := json.Marshal(value)
				if string(got) != want {
					t.Errorf("%s = %s, want %s", column, got, want)
				}
			}
		})
	}
}
