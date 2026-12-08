# A complete small environment: a LAN network, a firewall that routes it to the
# internet and forwards HTTPS to a web server on the LAN.
resource "previder_virtual_network" "lan" {
  name = "office-lan"
  type = "VLAN"
}

resource "previder_virtual_firewall" "edge" {
  name        = "edge-fw"
  type        = "previder"
  network     = previder_virtual_network.lan.id
  lan_address = "10.20.0.1/24"

  dhcp_enabled      = true
  dhcp_range_start  = "10.20.0.100"
  dhcp_range_end    = "10.20.0.199"
  local_domain_name = "office.local"

  dns_enabled = true
  nameservers = ["80.65.96.50", "62.165.127.222"]

  icmp_wan_enabled = false
  icmp_lan_enabled = true

  nat_rules = {
    "HTTPS to web01" = {
      port            = 443
      protocol        = "TCP"
      active          = true
      nat_destination = "10.20.0.10"
      nat_port        = 443
    }
    "SSH from office only" = {
      port            = 2222
      protocol        = "TCP"
      active          = true
      nat_destination = "10.20.0.10"
      nat_port        = 22
      source          = "203.0.113.0/24"
    }
  }
}

output "firewall_wan_address" {
  value = previder_virtual_firewall.edge.wan_address
}
