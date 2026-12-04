# Clone an existing virtual server.
resource "previder_virtual_server" "clone" {
  name            = "app01-clone"
  cpu_cores       = 2
  memory          = 4096
  compute_cluster = "express-pdc1"
  source          = "<object id of the source virtual server>"

  network_interfaces = {
    "NIC1" = {
      network = "<network object id>"
    }
  }

  disks = {
    "Disk1" = {
      size = 20480
    }
  }
}
