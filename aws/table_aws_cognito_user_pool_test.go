package aws

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestCognitoUserPoolCustomDomainSecurityPolicy(t *testing.T) {
	const response = `{
		"DomainDescription": {
			"UserPoolId": "us-east-1_example",
			"Domain": "auth.example.com",
			"Status": "ACTIVE",
			"CustomDomainConfig": {
				"CertificateArn": "arn:aws:acm:us-east-1:123456789012:certificate/example",
				"SecurityPolicy": "TLS_V1_3_2025"
			}
		}
	}`
	var requestedDomain string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Amz-Target") != "AWSCognitoIdentityProviderService.DescribeUserPoolDomain" {
			http.NotFound(w, r)
			return
		}
		var input struct{ Domain string }
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &input)
		requestedDomain = input.Domain
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		_, _ = io.WriteString(w, response)
	}))
	defer server.Close()

	client := cognitoidentityprovider.New(cognitoidentityprovider.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
	})
	output, err := client.DescribeUserPoolDomain(t.Context(), &cognitoidentityprovider.DescribeUserPoolDomainInput{
		Domain: aws.String("auth.example.com"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if requestedDomain != "auth.example.com" {
		t.Errorf("requested domain %q, want auth.example.com", requestedDomain)
	}

	table := tableAwsCognitoUserPool(t.Context())
	column := func(name string) *plugin.Column {
		index := slices.IndexFunc(table.Columns, func(c *plugin.Column) bool { return c.Name == name })
		if index == -1 {
			t.Fatalf("user pool table has no %s column", name)
		}
		return table.Columns[index]
	}

	item := *output.DomainDescription
	policy, err := column("custom_domain_security_policy").Transform.Execute(t.Context(), &transform.TransformData{HydrateItem: item})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(policy); string(got) != `"TLS_V1_3_2025"` {
		t.Errorf("custom_domain_security_policy = %s, want \"TLS_V1_3_2025\"", got)
	}

	config, err := column("custom_domain_config").Transform.Execute(t.Context(), &transform.TransformData{HydrateItem: item})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(config)
	var decoded map[string]string
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["SecurityPolicy"] != "TLS_V1_3_2025" || decoded["CertificateArn"] == "" {
		t.Errorf("custom_domain_config = %s", got)
	}
}
