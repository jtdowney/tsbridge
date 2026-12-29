# Configuration Reference

Complete reference for all tsbridge configuration options.

## Configuration Structure

```toml
[tailscale]
# Tailscale authentication and settings

[global]
# Default settings for all services

[[services]]
# Service definitions (multiple allowed)
```

## [tailscale] Section

### Authentication

Provide either OAuth credentials or an auth key.

> tsbridge resolves each secret in this order:
>
> 1. Direct value
> 2. File named by the `_file` setting
> 3. Environment variable named by the `_env` setting
> 4. Default environment variable, such as `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_CLIENT_SECRET`, or `TS_AUTHKEY`
>
> A direct value wins even when `_file` or `_env` is also set. If a configured file or environment variable fails, tsbridge uses the default environment variable when it is set; otherwise, validation fails.

#### OAuth Credentials

```toml
# Client ID - choose one method:
oauth_client_id = "k12...89"                      # Direct value (highest priority)
oauth_client_id_file = "/etc/tsbridge/oauth-id"   # From file (second priority)
oauth_client_id_env = "TS_OAUTH_CLIENT_ID"        # From environment variable (third priority)
# Will fallback to TS_OAUTH_CLIENT_ID env var if none of the above are specified

# Client Secret - choose one method:
oauth_client_secret = "tskey-client-..."                   # Direct value (highest priority)
oauth_client_secret_file = "/etc/tsbridge/oauth-secret"    # From file (second priority)
oauth_client_secret_env = "TS_OAUTH_CLIENT_SECRET"         # From environment variable (third priority)
# Will fallback to TS_OAUTH_CLIENT_SECRET env var if none of the above are specified
```

#### Auth Key (Alternative)

```toml
# Auth key - choose one method:
auth_key = "tskey-auth-..."              # Direct value (highest priority)
auth_key_file = "/etc/tsbridge/authkey"  # From file (second priority)
auth_key_env = "TS_AUTHKEY"              # From environment variable (third priority)
# Will fallback to TS_AUTHKEY env var if none of the above are specified
```

### Other Tailscale Options

```toml
# State directory for tsnet data
state_dir = "/var/lib/tsbridge"          # Direct path
state_dir_env = "CUSTOM_STATE_DIR"       # From environment variable

# Default tags for all services (required when using OAuth)
default_tags = ["tag:server", "tag:proxy"]

# Control server URL (for Headscale or custom servers)
control_url = "https://headscale.example.com"

# Preauthorize OAuth-generated auth keys (optional - defaults to true)
# Set to false to require manual approval of devices in the admin console
# Can be overridden per-service: set [[services]].oauth_preauthorized = false
# Breaking change: Default is now true; set to false if you require manual approval.
oauth_preauthorized = false
```

### Tailscale Services

By default each service is its own node. Use `service_host` to run one shared node that advertises each service as a [Tailscale Service](https://tailscale.com/kb/1552/tailscale-services) named `svc:<name>`.

```toml
# Hostname of the shared node
service_host = "tsbridge"
default_tags = ["tag:tsbridge"]
```

- The host node is tagged with `default_tags`.
- Define each service in the admin console with its port: 443 for `tls_mode = "auto"`, 80 for `"off"`, or the port from `listen_addr`.
- Approve the host for each service, by hand or with `autoApprovers.services`.
- Backends get `Tailscale-User-Login`, `Tailscale-User-Name` and `Tailscale-User-Profile-Pic` from Tailscale.
- Add `127.0.0.1` to `trusted_proxies` to keep the client address in `X-Forwarded-For`.

### Tag Ownership and OAuth Security

tsbridge supports Tailscale's tag ownership model for enhanced security. This allows an OAuth client with a parent tag to manage multiple service tags through a permission hierarchy.

#### Setting Up Tag Ownership

Configure tag ownership in your Tailscale ACL policy:

```jsonc
{
  "tagOwners": {
    "tag:tsbridge": [], // Parent tag for OAuth client
    "tag:server": ["tag:tsbridge"],
    "tag:proxy": ["tag:tsbridge"],
    "tag:prod": ["tag:tsbridge"],
    "tag:dev": ["tag:tsbridge"]
  }
}
```

In this configuration:

- `tag:tsbridge` is the parent tag for the OAuth client
- `tag:server`, `tag:proxy`, `tag:prod`, and `tag:dev` are service tags owned by `tag:tsbridge`

#### Creating the OAuth Client

1. Open Settings, then OAuth clients, in the Tailscale admin console
2. Click Generate OAuth client...
3. Enable Read and Write under Auth Keys
4. Select `tag:tsbridge`, the parent tag, rather than a service tag
5. Save the credentials

Select only the parent tag for the OAuth client. The parent grants permission to create auth keys for every tag it owns.

#### Using Tag Hierarchies in tsbridge

```toml
[tailscale]
oauth_client_id_env = "TS_OAUTH_CLIENT_ID"
oauth_client_secret_env = "TS_OAUTH_CLIENT_SECRET"
# These tags must be owned by tag:tsbridge in your ACL
default_tags = ["tag:server", "tag:proxy"]

[[services]]
name = "api"
backend_addr = "localhost:8080"
tags = ["tag:server", "tag:prod"]  # Both owned by tag:tsbridge
```

This approach provides centralized permission management while maintaining clear security boundaries between services.

## [global] Section

These settings apply globally. Services can override only the fields listed under [Service-Specific Overrides](#service-specific-overrides).

### Timeouts

Timeouts use Go duration format (`"30s"`, `"5m"`, `"1h30m"`). Most accept `"0s"` to disable the timeout. `startup_timeout` must be greater than zero.

```toml
# Server timeouts
read_header_timeout = "30s"      # Time to read request headers (default: 30s)
write_timeout = "30s"            # Time to write response (default: 30s)
idle_timeout = "120s"            # Keep-alive timeout (default: 120s)
startup_timeout = "30s"          # Tailscale server startup timeout (default: 30s)

# Backend connection timeouts
dial_timeout = "30s"                   # Time to establish connection (default: 30s)
response_header_timeout = "0s"         # Time to wait for backend headers (default: 0s = no timeout)
keep_alive_timeout = "30s"             # Keep-alive probe interval (default: 30s)
idle_conn_timeout = "90s"              # Idle connection timeout (default: 90s)
tls_handshake_timeout = "10s"          # TLS handshake timeout (default: 10s)
expect_continue_timeout = "1s"         # 100-continue timeout (default: 1s)

# Metrics endpoint timeout
metrics_read_header_timeout = "5s"     # Header read timeout for metrics (default: 5s)
```

### Response Handling

```toml
# Flush interval for response buffering - choose one:
flush_interval = "0s"        # Default buffering (default)
# flush_interval = "-1ms"    # Immediate flushing (for streaming)
# flush_interval = "100ms"   # Flush every 100ms

# Request body size limit - choose one:
max_request_body_size = "52428800"  # In bytes (default: 50MB)
# max_request_body_size = "10MB"    # Human readable format
# max_request_body_size = "-1"      # No limit
```

### Observability

```toml
# Prometheus metrics endpoint
metrics_addr = ":9090"     # Listen address (empty to disable)

# Access logging
access_log = true          # Enable/disable (default: true)
```

### Security

```toml
# Trusted proxy IPs for X-Forwarded-For handling
# Supports both CIDR ranges and individual IPs
trusted_proxies = ["10.0.0.0/8", "172.16.0.0/12", "192.168.1.1"]
```

## [[services]] Section

Each service requires `name` and `backend_addr`. A service can override selected global defaults.

### Basic Configuration

```toml
[[services]]
name = "api"                           # Required: becomes api.<tailnet>.ts.net
backend_addr = "localhost:8080"        # Required: where to proxy to
tags = ["tag:api", "tag:prod"]         # Service tags (overrides default_tags)
```

### Backend Address Formats

```toml
# TCP addresses
backend_addr = "localhost:8080"
# backend_addr = "10.0.0.5:3000"
# backend_addr = "backend.internal:80"

# HTTPS backends
# backend_addr = "https://api.example.com:443"
# backend_addr = "https://self-signed.internal"
# insecure_skip_verify = true    # Skip TLS certificate verification (default: false)

# Unix sockets
# backend_addr = "unix:///var/run/app.sock"
```

### TLS Configuration

For HTTPS backends, you can control TLS certificate verification:

```toml
[[services]]
name = "self-signed-api"
backend_addr = "https://internal-service.lan:8443"
insecure_skip_verify = true    # Skip TLS certificate verification
```

> Security warning: Setting `insecure_skip_verify = true` disables TLS certificate validation, making connections vulnerable to man-in-the-middle attacks. Only use this for trusted internal services with self-signed certificates. A warning will be logged when this option is enabled.

### Network Options

```toml
# TLS mode
# Accepted values: "auto" (default), "off"
# - "auto": Use Tailscale HTTPS with automatic certificates
# - "off":  Serve HTTP only (transport still encrypted over WireGuard)
tls_mode = "auto"

# Listening configuration
listen_addr = "0.0.0.0:8443"  # Listen on specific address and port (default: ":443" for TLS, ":80" for non-TLS)
```

### Tailscale Features

```toml
# Whois identity headers
whois_enabled = true       # Add X-Tailscale-* identity headers (default: false)
whois_timeout = "5s"       # Whois lookup timeout (default: 5s)

# Funnel (public access)
funnel_enabled = true      # Expose to internet via Funnel (default: false)

# Ephemeral nodes
ephemeral = true           # Don't persist node state (default: false)
```

### Header Manipulation

```toml
# Add headers to requests going to backend
upstream_headers = {
  "X-Service-Name" = "tsbridge",
  "X-Request-ID" = "generated"
}

# Add headers to responses going to client
downstream_headers = {
  "Strict-Transport-Security" = "max-age=31536000",
  "X-Frame-Options" = "DENY"
}

# Remove headers from requests
# (array in TOML, comma-separated string when set via Docker labels)
remove_upstream = ["Cookie", "Authorization"]

# Remove headers from responses
# (array in TOML, comma-separated string when set via Docker labels)
remove_downstream = ["Server", "X-Powered-By"]
```

### Service-Specific Overrides

Services can override `startup_timeout`, `read_header_timeout`, `write_timeout`, `idle_timeout`, `response_header_timeout`, `flush_interval`, `access_log`, and `max_request_body_size`:

```toml
[[services]]
name = "streaming"
backend_addr = "localhost:8080"

# Override timeouts
startup_timeout = "60s"           # More time for Tailscale startup
write_timeout = "0s"              # No timeout for streaming
response_header_timeout = "30s"   # Different from global
flush_interval = "-1ms"           # Immediate flushing

# Override other settings
access_log = false                # Disable for this service
max_request_body_size = "100MB"   # Larger uploads allowed
```

## Environment Variables

Default environment variables checked if no config specified:

- `TS_OAUTH_CLIENT_ID` - OAuth client ID
- `TS_OAUTH_CLIENT_SECRET` - OAuth client secret
- `TS_AUTHKEY` - Auth key
- `STATE_DIRECTORY` - State directory (systemd)
- `TSBRIDGE_STATE_DIR` - State directory
- `DOCKER_HOST` - Docker daemon endpoint (used when `-provider docker` and no `-docker-socket` flag specified)

## Secret Resolution

For each secret, a direct value takes precedence over `_file`, which takes precedence over `_env`.

Direct value:

```toml
oauth_client_id = "k12...89"
```

Named environment variable:

```toml
oauth_client_id_env = "MY_CUSTOM_VAR"
```

Named file:

```toml
oauth_client_id_file = "/path/to/file"
```

If a configured environment variable is empty or a configured file cannot be read, tsbridge checks the corresponding default environment variable. It returns the original source error when the default variable is also empty.

Environment variables prefixed with `TSBRIDGE_` can override scalar settings in the `[tailscale]` and `[global]` sections:

- `TSBRIDGE_TAILSCALE_OAUTH_CLIENT_ID` overrides `tailscale.oauth_client_id`
- `TSBRIDGE_GLOBAL_METRICS_ADDR` overrides `global.metrics_addr`

## Configuration Validation

Run with `-validate` flag to check configuration:

```bash
tsbridge -config tsbridge.toml -validate
```

Validates:

- Required fields present
- No duplicate service names
- Valid duration formats
- Valid addresses
- File permissions for secrets
- Authentication configured
- Services have tags (when using OAuth)

## Complete Example

```toml
[tailscale]
oauth_client_id_env = "TS_OAUTH_CLIENT_ID"
oauth_client_secret_file = "/etc/tsbridge/oauth-secret"
state_dir = "/var/lib/tsbridge"
default_tags = ["tag:server", "tag:proxy"]

[global]
# Timeouts
read_header_timeout = "30s"
write_timeout = "30s"
idle_timeout = "120s"

# Backend connection
dial_timeout = "10s"
response_header_timeout = "0s"

# Observability
metrics_addr = ":9090"
access_log = true

# Security
trusted_proxies = ["10.0.0.0/8"]

# Limits
max_request_body_size = "50MB"

[[services]]
name = "api"
backend_addr = "api.internal:8080"
tags = ["tag:api", "tag:prod"]
whois_enabled = true
downstream_headers = {
  "Strict-Transport-Security" = "max-age=63072000"
}

[[services]]
name = "streaming"
backend_addr = "localhost:4000"
write_timeout = "0s"
flush_interval = "-1ms"
max_request_body_size = "-1"

[[services]]
name = "admin"
backend_addr = "unix:///var/run/admin.sock"
whois_enabled = true
funnel_enabled = false
access_log = true
```
