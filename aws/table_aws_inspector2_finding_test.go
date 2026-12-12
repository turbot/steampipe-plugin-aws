package aws

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/inspector2"
	"github.com/aws/aws-sdk-go-v2/service/inspector2/types"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func TestInspector2FindingResourcesPreserveECRUsageTimestamps(t *testing.T) {
	const response = `{
		"findings": [{
			"resources": [
				{
					"type": "AWS_ECR_CONTAINER_IMAGE",
					"details": {"awsEcrContainerImage": {
						"imageHash": "sha256:example-in-use",
						"registry": "123456789012",
						"repositoryName": "example",
						"pushedAt": 1700000000,
						"lastInUseAt": 1700000123
					}}
				},
				{
					"type": "AWS_ECR_CONTAINER_IMAGE",
					"details": {"awsEcrContainerImage": {
						"imageHash": "sha256:example-usage-unknown",
						"registry": "123456789012",
						"repositoryName": "example",
						"pushedAt": 1700000000
					}}
				}
			]
		}]
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/findings/list" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	defer server.Close()

	client := inspector2.New(inspector2.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
	})
	paginator := inspector2.NewListFindingsPaginator(client, &inspector2.ListFindingsInput{})
	page, err := paginator.NextPage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(page.Findings))
	}

	table := tableAwsInspector2Finding(t.Context())
	index := slices.IndexFunc(table.Columns, func(column *plugin.Column) bool {
		return column.Name == "resources"
	})
	if index == -1 {
		t.Fatal("findings table has no resources column")
	}
	value, err := table.Columns[index].ToColumnValue(page.Findings[0].Resources)
	if err != nil {
		t.Fatal(err)
	}
	var resources []struct {
		Details struct {
			AwsEcrContainerImage struct {
				PushedAt    string
				LastInUseAt json.RawMessage
			}
		}
	}
	if err := json.Unmarshal(value.GetJsonValue(), &resources); err != nil {
		t.Fatal(err)
	}
	wantLastInUse := []string{`"2023-11-14T22:15:23Z"`, "null"}
	if len(resources) != len(wantLastInUse) {
		t.Fatalf("got %d resources, want %d", len(resources), len(wantLastInUse))
	}
	const wantPushedAt = "2023-11-14T22:13:20Z"
	for i, resource := range resources {
		image := resource.Details.AwsEcrContainerImage
		if image.PushedAt != wantPushedAt {
			t.Errorf("resource %d PushedAt = %q, want %q", i, image.PushedAt, wantPushedAt)
		}
		if string(image.LastInUseAt) != wantLastInUse[i] {
			t.Errorf("resource %d LastInUseAt = %q, want %q", i, image.LastInUseAt, wantLastInUse[i])
		}
	}
}

func TestResourceTagMapFilters(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		want    [][2]string
		wantErr bool
	}{
		{"single tag", `[{"key": "Name", "value": "Dev"}]`, [][2]string{{"Name", "Dev"}}, false},
		{"multiple tags", `[{"key": "Name", "value": "Dev"}, {"key": "Team", "value": "Ops"}]`, [][2]string{{"Name", "Dev"}, {"Team", "Ops"}}, false},
		{"missing value", `[{"key": "Name"}, {"key": "Team", "value": "Ops"}]`, nil, true},
		{"missing key", `[{"value": "Dev"}]`, nil, true},
		{"invalid JSON", `not json`, nil, true},
		{"object instead of array", `{"key": "Name", "value": "Dev"}`, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resourceTagMapFilters(tt.val)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resourceTagMapFilters(%q) error = %v, wantErr %v", tt.val, err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("resourceTagMapFilters(%q) returned %d filters, want %d", tt.val, len(got), len(tt.want))
			}
			for i, f := range got {
				if f.Comparison != types.MapComparisonEquals {
					t.Errorf("filter %d: comparison %q, want %q", i, f.Comparison, types.MapComparisonEquals)
				}
				if aws.ToString(f.Key) != tt.want[i][0] || aws.ToString(f.Value) != tt.want[i][1] {
					t.Errorf("filter %d: got %s=%s, want %s=%s", i, aws.ToString(f.Key), aws.ToString(f.Value), tt.want[i][0], tt.want[i][1])
				}
			}
		})
	}
}
