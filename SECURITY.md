# Security policy

## Before running a check

- Test only an application you own or have explicit permission to inspect and control. Agree on the executable, allowed actions, and capture scope first. Permission to test a window does not grant permission to record the desktop or publish results.
- Use a trusted build, synthetic data, and a disposable test profile. Launching an executable runs its code with your permissions. A UI action can change saved state even if the check later fails.
- Keep test and debug interfaces private. Do not expose them to the network or enable them in production builds. Stop the test instance when you finish.

## Handling evidence

Treat screenshots, UI text, logs, and reports as sensitive. A framework image can contain private application data even when the window is obscured. A separate system capture may reveal other content depending on its scope.

Use a fresh, access-restricted directory outside your checkout and synced folders. Review images **and** text for credentials, account details, local paths, and unrelated content before sharing. Share only a sanitized copy with explicit approval. If a credential leaks, revoke or rotate it; removing an attachment alone is not enough.

## Reporting a vulnerability

Do not post exploit details, credentials, or raw captures in a public issue or pull request. If **Report a vulnerability** is available on the repository's [Security tab](https://github.com/zxbdzh/mygo-window-qa/security), use it. Otherwise, open a public issue asking only for a private contact channel. Wait for that channel before sending details.

Privately include the affected version or commit, Windows version and architecture, impact, and minimal steps using synthetic data. Describe what you expected and what happened. No real user data is needed.
