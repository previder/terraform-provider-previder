package kubernetes_cluster

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/previder/previder-go-sdk/client"
	"gopkg.in/yaml.v3"
)

// kubeConfigRenewBefore is how long before its client certificate expires a
// kubeconfig is requested again.
const kubeConfigRenewBefore = 30 * 24 * time.Hour

// fetchKubeConfig requests the kubeconfig, which starts a task in the Previder
// Portal. It returns current when the request fails.
func fetchKubeConfig(c *client.PreviderClient, cluster *client.KubernetesClusterExt, current types.String) types.String {
	address := cluster.Vips[0]
	if len(cluster.Endpoints) > 0 {
		address = cluster.Endpoints[0]
	}
	response, err := c.KubernetesCluster.GetKubeConfig(cluster.Id, address)
	if err != nil {
		log.Printf("[WARN] Could not fetch the kubeconfig of Kubernetes Cluster %s: %v", cluster.Id, err)
		return current
	}
	return types.StringValue(response.Config)
}

// needsKubeConfig reports whether the kubeconfig is missing, has no readable
// client certificate, or has one that expires within kubeConfigRenewBefore.
func needsKubeConfig(current types.String, now time.Time) bool {
	var config struct {
		Users []struct {
			User struct {
				ClientCertificateData string `yaml:"client-certificate-data"`
			} `yaml:"user"`
		} `yaml:"users"`
	}
	if err := yaml.Unmarshal([]byte(current.ValueString()), &config); err != nil || len(config.Users) == 0 {
		return true
	}
	for _, user := range config.Users {
		data, err := base64.StdEncoding.DecodeString(user.User.ClientCertificateData)
		if err != nil {
			return true
		}
		block, _ := pem.Decode(data)
		if block == nil {
			return true
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil || now.Add(kubeConfigRenewBefore).After(certificate.NotAfter) {
			return true
		}
	}
	return false
}
