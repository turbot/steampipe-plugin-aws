package aws

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestAPIGatewayDomainNameEndpointAccessModeAndSecurityPolicy(t *testing.T) {
	const response = `{
		"item": [{
			"domainName": "api.example.com",
			"securityPolicy": "SecurityPolicy_TLS13_1_2_PQ_2025_09",
			"endpointAccessMode": "STRICT",
			"endpointConfiguration": {"types": ["REGIONAL"]}
		}]
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/domainnames" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	defer server.Close()

	client := apigateway.New(apigateway.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
	})
	output, err := client.GetDomainNames(t.Context(), &apigateway.GetDomainNamesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Items) != 1 {
		t.Fatalf("got %d domain names, want 1", len(output.Items))
	}

	table := tableAwsAPIGatewayDomainName(t.Context())
	for column, want := range map[string]string{
		"endpoint_access_mode": "STRICT",
		"security_policy":      "SecurityPolicy_TLS13_1_2_PQ_2025_09",
	} {
		index := slices.IndexFunc(table.Columns, func(c *plugin.Column) bool { return c.Name == column })
		if index == -1 {
			t.Fatalf("domain name table has no %s column", column)
		}
		transforms := table.Columns[index].Transform
		if transforms == nil {
			transforms = transform.FromCamel()
		}
		value, err := transforms.Execute(t.Context(), &transform.TransformData{HydrateItem: output.Items[0], ColumnName: column})
		if err != nil {
			t.Fatal(err)
		}
		if got := apiGatewayDomainNameTestString(value); got != want {
			t.Errorf("%s = %q, want %q", column, got, want)
		}
	}
}

func apiGatewayDomainNameTestString(value any) string {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	return fmt.Sprint(v.Interface())
}
