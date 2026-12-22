package kubernetes_cluster

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/previder/previder-go-sdk/client"
)

const (
	testClusterId = "000000000000000000000001"
	testNetworkId = "000000000000000000000002"
	testFetched   = "fetched"
)

func testKubeConfig(t *testing.T, validFor time.Duration) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-365 * 24 * time.Hour),
		NotAfter:     time.Now().Add(validFor),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return fmt.Sprintf("apiVersion: v1\nkind: Config\nusers:\n- name: admin\n  user:\n    client-certificate-data: %s\n",
		base64.StdEncoding.EncodeToString(cert))
}

// testResource returns a resource backed by a fake API and a counter of the
// kubeconfig requests that API received.
func testResource(t *testing.T, failConfig bool) (*resourceImpl, *int) {
	t.Helper()
	fetches := 0
	clusterPath := "/kubernetes/cluster/" + testClusterId
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var result any = map[string]string{}
		switch {
		case strings.HasSuffix(r.URL.Path, clusterPath+"/config"):
			fetches++
			if failConfig {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			result = client.KubernetesClusterKubeConfigResponse{Config: testFetched}
		case strings.HasSuffix(r.URL.Path, clusterPath) && r.Method == http.MethodGet:
			result = client.KubernetesClusterExt{
				KubernetesCluster: client.KubernetesCluster{Id: testClusterId, Name: "test", State: "READY"},
				Vips:              []string{"192.0.2.10"},
				Network:           testNetworkId,
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	}))
	t.Cleanup(server.Close)
	c, err := client.New(&client.ClientOptions{Token: "test", BaseUrl: server.URL + "/api/"})
	if err != nil {
		t.Fatal(err)
	}
	return &resourceImpl{client: c}, &fetches
}

func testState(t *testing.T, r *resourceImpl, kubeConfig types.String) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	state := tfsdk.State{Schema: schemaResp.Schema}
	diags := state.Set(ctx, &resourceData{
		Id:         types.StringValue(testClusterId),
		Name:       types.StringValue("test"),
		Network:    types.StringValue(testNetworkId),
		CNI:        types.StringValue(""),
		Vips:       []types.String{types.StringValue("192.0.2.10")},
		KubeConfig: kubeConfig,
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return state
}

func TestReadKubeConfig(t *testing.T) {
	const day = 24 * time.Hour
	valid := testKubeConfig(t, 300*day)
	expiring := testKubeConfig(t, 29*day)
	expired := testKubeConfig(t, -day)

	for name, tc := range map[string]struct {
		current types.String
		fail    bool
		want    types.String
		fetches int
	}{
		"valid is reused":                   {types.StringValue(valid), false, types.StringValue(valid), 0},
		"missing is fetched":                {types.StringNull(), false, types.StringValue(testFetched), 1},
		"empty is fetched":                  {types.StringValue(""), false, types.StringValue(testFetched), 1},
		"unreadable is fetched":             {types.StringValue("{not yaml"), false, types.StringValue(testFetched), 1},
		"without certificate is fetched":    {types.StringValue("users: []"), false, types.StringValue(testFetched), 1},
		"expiring is renewed":               {types.StringValue(expiring), false, types.StringValue(testFetched), 1},
		"expired is renewed":                {types.StringValue(expired), false, types.StringValue(testFetched), 1},
		"failed renewal keeps current":      {types.StringValue(expiring), true, types.StringValue(expiring), 1},
		"failed first fetch leaves it null": {types.StringNull(), true, types.StringNull(), 1},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			r, fetches := testResource(t, tc.fail)
			state := testState(t, r, tc.current)
			resp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var got resourceData
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			if !got.KubeConfig.Equal(tc.want) {
				t.Error("unexpected kubeconfig in state")
			}
			if *fetches != tc.fetches {
				t.Errorf("got %d kubeconfig requests, want %d", *fetches, tc.fetches)
			}
		})
	}
}

// Terraform rejects an apply that changes a value the plan already knew, so an
// update must not renew the kubeconfig, even when it is about to expire.
func TestUpdateKeepsPlannedKubeConfig(t *testing.T) {
	ctx := context.Background()
	current := types.StringValue(testKubeConfig(t, 24*time.Hour))
	r, fetches := testResource(t, false)
	state := testState(t, r, current)
	resp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{State: state, Plan: tfsdk.Plan{Schema: state.Schema, Raw: state.Raw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got resourceData
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if !got.KubeConfig.Equal(current) || *fetches != 0 {
		t.Errorf("planned kubeconfig was not kept, %d requests", *fetches)
	}
}

func TestUpdateFetchesUnknownKubeConfig(t *testing.T) {
	ctx := context.Background()
	r, fetches := testResource(t, false)
	state := testState(t, r, types.StringNull())
	planned := testState(t, r, types.StringUnknown())
	resp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{State: state, Plan: tfsdk.Plan{Schema: planned.Schema, Raw: planned.Raw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got resourceData
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.KubeConfig.ValueString() != testFetched || *fetches != 1 {
		t.Errorf("unknown kubeconfig was not fetched once, %d requests", *fetches)
	}
}
