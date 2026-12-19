resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "TF Test AIGW - mcp lb"
  name         = "tf-test-aigw-mcp-lb"
  # balancer, targets, protocol and path need runtime 2.4
  min_runtime_version  = "2.4"
  runtime_auto_upgrade = false
}

resource "konnect_ai_gateway_mcp_server" "my_aigatewaymcpserver_lb" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  upstream_server = {
    name         = "tf-test-mcp-lb"
    display_name = "TF Test MCP Load Balancing"
    enabled      = true
    config = {
      tools_cache_ttl_seconds = 10
      protocol                = "https"
      path                    = "/mcp"
      targets = [
        {
          address = "mcp-a.internal.kongair.com:443"
          weight  = 100
        },
        {
          address = "mcp-b.internal.kongair.com:443"
          weight  = 100
        },
      ]
      balancer = {
        algorithm      = "consistent-hashing"
        hash_on_header = "X-Session-ID"
      }
      route = {
        paths = ["/lb-mcp"]
      }
    }
    tools = [
      {
        description = "Search for available flights",
        name        = "search-flights",
      }
    ]
  }
}
