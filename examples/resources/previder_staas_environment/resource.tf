# An NFS environment with two volumes connected to two networks.
# The volume and network keys must exactly match the name of the object.
resource "previder_staas_environment" "my_test_environment" {
  name    = "MyTestEnv"
  type    = "NFS"
  cluster = "5ff6d4cc02d0fc472c40bc17"
  windows = true
  volumes = {
    "TofuVol1" = {
      name           = "TofuVol1"
      size_mb        = 10240
      type           = "express"
      allowed_ips_ro = ["192.168.0.0/24"]
      allowed_ips_rw = ["192.168.1.0/24"]
    },
    "TofuVol2" = {
      name           = "TofuVol2"
      size_mb        = 10240
      type           = "express"
      allowed_ips_ro = ["192.168.2.0/24"]
      allowed_ips_rw = ["192.168.3.0/24"]
    },
  }
  networks = {
    "56655e04e4b0069fba0c6252" = {
      network_id = "56655e04e4b0069fba0c6252"
      cidr       = "192.168.1.10/24"
    },
    "5a17da71fcaae44a910027a9" = {
      network_id = "5a17da71fcaae44a910027a9"
      cidr       = "192.168.2.10/24"
    },
  }
}
