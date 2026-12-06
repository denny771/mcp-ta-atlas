# Security policy

## What counts

- A secret (token, key, password) committed to this repository or its history.
- A script in this repository that does something unsafe (for example runs downloaded code without
  saying so, or writes outside its folder).
- Once a server exists: any vulnerability in it.

## How to report

Use GitHub's **private vulnerability reporting** (Security tab > Report a vulnerability) once the
maintainer has enabled it. Do not open a public issue with the details. If it is not available, open
a public issue that says only "security contact needed" and no details; the maintainer will reply
with a private route.

If you find a **leaked secret**, report it privately and assume the secret is compromised: the owner
must revoke it. Removing it from the repository is not enough.

## What you can expect

This is a volunteer project. There is no guaranteed response time. The maintainer will acknowledge
reports as soon as they can. Fixes are published as normal pull requests after the issue is resolved.

## Supported versions

Only the latest state of `main`.
