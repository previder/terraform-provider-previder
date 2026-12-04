# A virtual server installed from scratch with a guest OS type, two NICs and two disks.
resource "previder_virtual_server" "test" {
  name      = "test"
  cpu_cores = 2
  memory    = 4096
  network_interfaces = {
    "NIC1" = {
      network = "56655e04e4b0069fba0c6252"
    },
    "NIC2" = {
      network = "5a17da71fcaae44a910027a9"
    }
  }
  guest_id        = "other4xLinux64Guest"
  compute_cluster = "express-pdc2"
  disks = {
    "Disk1" = {
      size = 4096
    },
    "Disk2" = {
      size = 4096
    }
  }
  tags = [
    "tag1",
    "tag2"
  ]
}
