# Deploy a virtual server from a template, connect it to a network managed in
# the same configuration and configure it on first boot with cloud-init.
resource "previder_virtual_network" "web" {
  name = "web"
  type = "VLAN"
}

resource "previder_virtual_server" "web01" {
  name            = "web01"
  cpu_cores       = 2
  memory          = 4096
  compute_cluster = "express"
  template        = "<template name or object id>"

  network_interfaces = {
    "NIC1" = {
      network = previder_virtual_network.web.id
    }
  }

  disks = {
    "Disk1" = {
      size = 20480
    }
  }

  user_data = <<-EOT
    #cloud-config
    package_update: true
    packages:
      - nginx
  EOT

  termination_protection = true
  tags                   = ["web", "production"]
}

output "web01_ipv4_address" {
  value = previder_virtual_server.web01.network_interfaces["NIC1"].ipv4_address
}
