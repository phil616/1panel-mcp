# Security Policy

## Supported Versions

This project is currently pre-1.0. Please use the latest commit on the default branch for security fixes.

## Reporting a Vulnerability

Please do not open a public issue with live 1Panel hosts, API keys, DNS provider credentials, certificates, or private keys.

Report vulnerabilities privately through GitHub Security Advisories if enabled for the repository. If advisories are not enabled yet, contact the maintainer privately before publishing details.

## Secret Handling

This project reads credentials from environment variables or command-line flags:

- `ONEPANEL_HOST`
- `ONEPANEL_API_KEY`

Never commit real `.env` files, `test_instance_data`, TLS private keys, DNS provider authorization payloads, or copied API responses that contain credentials.
