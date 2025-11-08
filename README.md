# Cloudflare DNS Manager

A simple CLI tool to manage Cloudflare DNS records.

## Installation

### Build

```bash
make build
```

Or manually:

```bash
go build -o bin/cf-dns
```

### Install to PATH

```bash
make install
```

Or manually:

```bash
cp bin/cf-dns /usr/local/bin/
```

## Setup

Set your Cloudflare API token as an environment variable:

```bash
export CLOUDFLARE_API_TOKEN=your_api_token_here
```

Get your API token from the [Cloudflare Dashboard](https://dash.cloudflare.com/profile/api-tokens).

### Make it Permanent

Add to your `~/.zshrc` or `~/.bashrc`:

```bash
export CLOUDFLARE_API_TOKEN=your_api_token_here
```

Then reload: `source ~/.zshrc`

## Usage

### List DNS Records

```bash
cf-dns list --zone example.com
# or use the short flag
cf-dns list -z example.com
```

### Add DNS Record

```bash
cf-dns add --zone example.com <name> <type> <content> [priority]
```

Examples:

```bash
# Add an A record
cf-dns add -z example.com subdomain.example.com A 192.168.1.1

# Add a CNAME record
cf-dns add -z example.com www CNAME example.com

# Add a TXT record
cf-dns add -z example.com example.com TXT "v=spf1 include:_spf.example.com ~all"

# Add an AAAA record (IPv6)
cf-dns add -z example.com ipv6.example.com AAAA 2001:0db8:85a3::8a2e:370:7334

# Add an MX record with priority
cf-dns add -z example.com example.com MX mail.example.com 10
```

### Delete DNS Record

```bash
cf-dns delete --zone example.com <record_id>
```

Example:

```bash
cf-dns delete -z example.com abc123def456
```

**Tip:** Get the record ID by running `cf-dns list -z <zone>` first.

### Help

```bash
cf-dns --help
cf-dns list --help
cf-dns add --help
cf-dns delete --help
```

## Common Record Types

- **A** - IPv4 address
- **AAAA** - IPv6 address
- **CNAME** - Canonical name (alias)
- **MX** - Mail exchange
- **TXT** - Text record
- **NS** - Nameserver

## License

MIT
