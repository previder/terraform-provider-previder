# A single control plane cluster with a fixed Kubernetes version.
resource "previder_kubernetes_cluster" "testcluster" {
  name                         = "Tofu"
  cni                          = "cilium"
  network                      = "LocalNetIpBlock"
  vips                         = ["10.5.0.3"]
  version                      = "1.30.0"
  auto_update                  = false
  minimal_nodes                = 1
  control_plane_cpu_cores      = 2
  control_plane_memory_gb      = 2
  control_plane_storage_gb     = 25
  node_cpu_cores               = 4
  node_memory_gb               = 8
  node_storage_gb              = 30
  compute_cluster              = "express"
  high_available_control_plane = false
}
