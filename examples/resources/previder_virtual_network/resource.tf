# A virtual network with an IPv4 and an IPv6 address pool.
# The keys of address_pools are Terraform-only identifiers and are not sent to the API.
resource "previder_virtual_network" "testlab-net" {
  name  = "testlab-net"
  type  = "VLAN"
  group = "dev-team"

  address_pools = {
    "ipv4" = {
      start       = "192.168.10.10"
      end         = "192.168.10.200"
      mask        = "255.255.255.0"
      gateway     = "192.168.10.1"
      type        = "IPV4"
      nameservers = ["80.65.96.50", "62.165.127.222"]
    }
    "ipv6" = {
      start = "2001:db8:128::10"
      end   = "2001:db8:128::ffff"
      mask  = "ffff:ffff:ffff:ffff::"
      type  = "IPV6"
    }
  }
}

output "virtual_network_id" {
  value = previder_virtual_network.testlab-net.id
}

output "address_pool_id" {
  value = previder_virtual_network.testlab-net.address_pools.ipv4.id
}
