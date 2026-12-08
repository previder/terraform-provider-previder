# A highly available cluster that follows Kubernetes updates automatically and
# scales its worker nodes between 3 and 6.
resource "previder_virtual_network" "k8s" {
  name = "k8s"
  type = "VLAN"
}

resource "previder_kubernetes_cluster" "production" {
  name    = "production"
  cni     = "cilium"
  network = previder_virtual_network.k8s.id
  vips    = ["10.10.0.5"]

  # Extra SANs for the API server certificate.
  endpoints = ["k8s.example.com"]

  auto_update        = true
  auto_scale_enabled = true
  minimal_nodes      = 3
  maximal_nodes      = 6

  high_available_control_plane = true
  control_plane_cpu_cores      = 2
  control_plane_memory_gb      = 4
  control_plane_storage_gb     = 25

  node_cpu_cores  = 4
  node_memory_gb  = 16
  node_storage_gb = 50

  # Spread the nodes over the available locations.
  compute_cluster = "express"
}

output "kubeconfig" {
  value     = previder_kubernetes_cluster.production.kubeconfig
  sensitive = true
}
