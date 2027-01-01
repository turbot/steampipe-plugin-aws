package aws

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iot"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func TestIoTDomainConfigurationTLSSecurityPolicy(t *testing.T) {
	const response = `{
		"domainConfigurationName": "example",
		"domainConfigurationArn": "arn:aws:iot:us-east-1:123456789012:domainconfiguration/example/abcde",
		"domainName": "iot.example.com",
		"domainType": "CUSTOMER_MANAGED",
		"serviceType": "DATA",
		"domainConfigurationStatus": "ENABLED",
		"applicationProtocol": "SECURE_MQTT",
		"authenticationType": "AWS_X509",
		"tlsConfig": {"securityPolicy": "IoTSecurityPolicy_TLS13_1_3_2022_10"},
		"serverCertificates": [{
			"serverCertificateArn": "arn:aws:acm:us-east-1:123456789012:certificate/example",
			"serverCertificateStatus": "VALID"
		}]
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/domainConfigurations/example" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	defer server.Close()

	client := iot.New(iot.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
	})
	output, err := client.DescribeDomainConfiguration(t.Context(), &iot.DescribeDomainConfigurationInput{
		DomainConfigurationName: aws.String("example"),
	})
	if err != nil {
		t.Fatal(err)
	}

	table := tableAwsIoTDomainConfiguration(t.Context())
	for column, want := range map[string]string{
		"domain_configuration_name": `"example"`,
		"arn":                       `"arn:aws:iot:us-east-1:123456789012:domainconfiguration/example/abcde"`,
		"domain_type":               `"CUSTOMER_MANAGED"`,
		"service_type":              `"DATA"`,
		"application_protocol":      `"SECURE_MQTT"`,
		"authentication_type":       `"AWS_X509"`,
		"tls_security_policy":       `"IoTSecurityPolicy_TLS13_1_3_2022_10"`,
		"tls_config":                `{"SecurityPolicy":"IoTSecurityPolicy_TLS13_1_3_2022_10"}`,
	} {
		index := slices.IndexFunc(table.Columns, func(c *plugin.Column) bool { return c.Name == column })
		if index == -1 {
			t.Fatalf("domain configuration table has no %s column", column)
		}
		transforms := table.Columns[index].Transform
		if transforms == nil {
			transforms = transform.FromCamel()
		}
		value, err := transforms.Execute(t.Context(), &transform.TransformData{HydrateItem: output, ColumnName: column})
		if err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s = %s, want %s", column, got, want)
		}
	}
}
