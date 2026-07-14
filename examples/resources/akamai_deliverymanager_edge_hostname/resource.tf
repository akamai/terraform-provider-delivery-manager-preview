resource "akamai_deliverymanager_edge_hostname" "example" {
  edge_hostname = "www.example.com.edgesuite.net"
  product_id    = "Fresca"
  group_id      = "12345"
  contract_id   = "1-ABCDEF"
}
