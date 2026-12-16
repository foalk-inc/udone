# Security policy

## Reporting a vulnerability

Report it privately, through GitHub:
[open a security advisory](https://github.com/udone-dev/udone/security/advisories/new).
Please do not open a public issue or pull request for it.

Say what is affected, how to reproduce it, and which version of udone you ran
(`udone version`).

## Supported versions

udone is 0.x. Only the latest release gets security fixes; a fix comes in a new
release, not as a patch to an older one. Update with `udone upgrade`.

## Scope

In scope is what udone promises to keep safe:

- The hash checks on the way from npm to the page, and the rule that only
  `tidy` chooses versions: what the docs list on
  [Supply chain](https://docs.udone.dev/supply-chain). A package file that
  reaches the page without the check that page names is a vulnerability.
- Package code running on your machine. udone runs no install scripts and no
  other code of a package there: package code runs only in the browser, as
  part of your app ([What udone does](https://docs.udone.dev/scope)).
- `udone dev` serving a file it should not, such as `.env`, `.git` or a file
  outside the app.
- The installers and `udone upgrade` installing a binary that does not match
  the release's `SHA256SUMS`, and udone doing the same for `udonels`.

Out of scope:

- Vulnerabilities in npm packages themselves. Report them to the package.
- Denial of service against `udone dev` listening on `127.0.0.1`, its default.

## What to expect

We acknowledge the report, work out a fix with you in the advisory, and ship it
in a release. The advisory is published with the release and credits you, if
you want.
