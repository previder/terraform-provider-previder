# A plain VLAN without address pools.
resource "previder_virtual_network" "backend" {
  name = "backend"
  type = "VLAN"
}
