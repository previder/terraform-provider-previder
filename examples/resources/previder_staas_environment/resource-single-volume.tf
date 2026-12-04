# An NFS environment with one volume, shared read-write with a single subnet.
# Network keys must be the network object ID, so pass it in as a variable.
variable "storage_network_id" {
  type        = string
  description = "Object ID of the virtual network to connect the environment to"
}

resource "previder_staas_environment" "nfs" {
  name    = "app-nfs"
  type    = "NFS"
  cluster = "<STaaS cluster object id>"
  windows = false

  volumes = {
    "data" = {
      name           = "data"
      size_mb        = 51200
      type           = "express"
      allowed_ips_rw = ["10.30.0.0/24"]
    }
  }

  networks = {
    (var.storage_network_id) = {
      network_id = var.storage_network_id
      cidr       = "10.30.0.250/24"
    }
  }
}
