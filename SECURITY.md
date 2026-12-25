# Security Policy

## Supported Versions

Only the latest release and the `main` branch receive security updates.

| Version | Supported |
| ------- | --------- |
| `main` / latest release | :white_check_mark: |
| Older releases | :x: |

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues.

Instead, report them privately using GitHub Security Advisories:
https://github.com/KAnggara75/conflect/security/advisories/new

When reporting, please include:
- A clear description of the vulnerability and its potential impact.
- Steps to reproduce or a minimal proof of concept.
- The affected version, commit SHA, or Docker image tag.
- Any suggested remediation, if known.

## Response Timeline

- **Initial acknowledgment**: within 3 business days.
- **Status update / triage**: within 7 business days.
- **Fix & disclosure**: coordinated privately once a patch is verified and released.

## Security Considerations for Operators

- Keep `conflect` up to date with the latest container image (`kanggara75/conflect`).
- Pass Git credentials and webhook secrets via environment variables or secret managers — never commit them to configuration repositories.
- Validate webhook signatures before exposing webhook endpoints to untrusted networks.
- Run the container with the default non-root user (`65532:65532` in the distroless image).
