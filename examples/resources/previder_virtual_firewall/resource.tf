# A firewall with DHCP, DNS and two port forwards.
resource "previder_virtual_firewall" "fw01" {
  name                  = "FW Tofu"
  type                  = "previder"
  network               = "<network id>"
  group                 = "<group id, empty or not defined>"
  lan_address           = "192.168.1.1/24"
  dhcp_enabled          = true
  dhcp_range_start      = "192.168.1.10"
  dhcp_range_end        = "192.168.1.100"
  dns_enabled           = true
  nameservers           = ["80.65.96.50", "62.165.127.222"]
  termination_protected = false
  icmp_wan_enabled      = true
  icmp_lan_enabled      = true
  nat_rules = {
    "Web 443 to webserver 8080" = {
      port            = 443
      protocol        = "TCP"
      active          = true
      nat_destination = "192.168.1.200"
      nat_port        = 8080
    },
    "6443 to kubernetes from office" = {
      port            = 6443
      protocol        = "TCP"
      active          = true
      nat_destination = "192.168.1.250"
      nat_port        = 6443
      source          = "1.2.3.4/24"
    }
  }
}
