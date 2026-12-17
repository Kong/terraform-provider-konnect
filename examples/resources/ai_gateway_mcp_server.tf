resource "konnect_ai_gateway" "my_aigateway" {
  display_name = "My AI Gateway"
  name         = "my-ai-gateway"
  # Load balancing across targets needs runtime 2.4 or later.
  min_runtime_version = "2.4"
}

resource "konnect_ai_gateway_mcp_server" "my_aigatewaymcpserver" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  upstream_server = {
    name         = "flights-mcp"
    display_name = "Flights MCP Server"
    enabled      = true
    config = {
      url = "https://mcp.internal.example.com"
      route = {
        paths = ["/flights-mcp"]
      }
      tools_cache_ttl_seconds = 10
    }
    tools = [
      {
        description = "Search for available flights",
        name        = "search-flights",
      }
    ]
  }
}

# Load balance the upstream MCP server across several targets.
# Set exactly one of url or targets.
resource "konnect_ai_gateway_mcp_server" "my_aigatewaymcpserver_balanced" {
  gateway_id = konnect_ai_gateway.my_aigateway.id
  upstream_server = {
    name         = "flights-mcp-balanced"
    display_name = "Flights MCP Server (balanced)"
    enabled      = true
    config = {
      protocol = "https"
      path     = "/mcp"
      targets = [
        {
          address = "mcp-a.internal.example.com:443"
        },
        {
          address = "mcp-b.internal.example.com:443"
        },
      ]
      balancer = {
        algorithm = "least-connections"
      }
      route = {
        paths = ["/flights-mcp-balanced"]
      }
      tools_cache_ttl_seconds = 10
    }
    tools = [
      {
        description = "Search for available flights",
        name        = "search-flights",
      }
    ]
  }
}
