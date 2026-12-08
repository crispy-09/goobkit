# Security

## Reporting a problem

Please report security problems **privately**, through GitHub's private vulnerability reporting: on this repository's **Security** tab, choose **Report a vulnerability**. Don't open a public issue for them.

GoobKit is one person's hobby project. Reports are read, but there is no promised response time and no bounty.

## Scope

In scope, because the apps built on GoobKit rely on them:

- **The media source contract and `go/mediasource`**: anything that lets a program connect as, or impersonate, a source or a consumer it isn't (the same-user check, the macOS code-signature checks against the team and identifier, the runtime folder's ownership and permissions checks), or that lets a peer crash, hang or exhaust a process through the protocol (oversized or malformed messages, floods, descriptors).
- **The suite theme and `go/theme`**: reading or writing outside the theme folder, following links it shouldn't, or a theme file that crashes or hangs a reader.
- **The template**: settings written with wrong permissions, development-only switches (`goobdev`, `GOOB_CONFIG_DIR`, `SameUserOnly`) reachable in a normal build.
- **`@goobkit/ui`**: anything that turns data shown by a component into markup or script.

Out of scope: problems that need an attacker already running code as the same user with the same signature (the trust model draws its line there), problems in Wails, Svelte or other dependencies themselves (report those upstream), and apps built from the template by others.

The trust model is described in `contracts/media-source.md` ("Trust") and `go/mediasource/README.md`. Note that on macOS the signature checks only mean something for builds signed with a certificate: a developer team's, or one certificate of the user's own for every Goob app (then only code signed with that certificate's private key is admitted, and that key is only as safe as the keychain it is in); ad hoc builds trust nobody by design.
