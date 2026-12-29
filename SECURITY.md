# Security Policy

## Sensitive information

This is a public repository. Never commit or publish:

- Passwords, database credentials, API keys, access tokens, private keys, or signing material.
- Real `.env` files or production/staging configuration values.
- PINs, PIN hashes, authentication secrets, session material, or personal data.
- Private local specifications or notes that are not explicitly approved for publication.

Use local ignored environment files. If a safe configuration template is required, use placeholder values only (for example, `.env.example`). Treat a secret committed by mistake as compromised: revoke or rotate it immediately; deleting the file or rewriting Git history does not make the credential safe again.

## Reporting a vulnerability

Please do not disclose exploitable vulnerabilities, credentials, or personal data in public issues or pull requests.

Report security concerns privately through GitHub's **Report a vulnerability** option in the repository's Security tab (private vulnerability reporting), if available. Include the affected component, impact, reproduction details, and any suggested mitigation. If private reporting is unavailable, contact the repository owner privately through a trusted channel and avoid posting exploit details publicly.

We will acknowledge reports as soon as reasonably possible and coordinate remediation before public disclosure.
