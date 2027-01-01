package aws

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	"github.com/aws/aws-sdk-go-v2/service/acm/types"
)

func TestAcmCertificateListKeyTypesCoversEverySDKKeyAlgorithm(t *testing.T) {
	got := acmCertificateListKeyTypes("")
	for _, want := range types.KeyAlgorithm("").Values() {
		if !slices.Contains(got, want) {
			t.Errorf("list filter is missing key algorithm %s", want)
		}
	}
	// The seven types the list call used to hard-code must still be listed.
	for _, want := range []types.KeyAlgorithm{
		types.KeyAlgorithmRsa1024,
		types.KeyAlgorithmRsa2048,
		types.KeyAlgorithmRsa3072,
		types.KeyAlgorithmRsa4096,
		types.KeyAlgorithmEcPrime256v1,
		types.KeyAlgorithmEcSecp384r1,
		types.KeyAlgorithmEcSecp521r1,
	} {
		if !slices.Contains(got, want) {
			t.Errorf("list filter is missing key algorithm %s", want)
		}
	}

	if got := acmCertificateListKeyTypes("RSA_2048"); !slices.Equal(got, []types.KeyAlgorithm{types.KeyAlgorithmRsa2048}) {
		t.Errorf("key_algorithm qual RSA_2048 gave filter %v", got)
	}
}

func TestAcmCertificateListRequestSendsEveryKeyType(t *testing.T) {
	var sent struct {
		Includes struct {
			KeyTypes []string `json:"keyTypes"`
		} `json:"Includes"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Amz-Target") != "CertificateManager.ListCertificates" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &sent); err != nil {
			t.Errorf("request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		_, _ = io.WriteString(w, `{"CertificateSummaryList": []}`)
	}))
	defer server.Close()

	client := acm.New(acm.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
	})
	_, err := client.ListCertificates(t.Context(), &acm.ListCertificatesInput{
		Includes: &types.Filters{KeyTypes: acmCertificateListKeyTypes("")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(sent.Includes.KeyTypes) != len(types.KeyAlgorithm("").Values()) {
		t.Errorf("request sent %d key types %v, want %d", len(sent.Includes.KeyTypes), sent.Includes.KeyTypes, len(types.KeyAlgorithm("").Values()))
	}
}
