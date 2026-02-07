# CI security

Measures taken for CI security and reproduciability:

- **GitHub actions are pinned by commit hash using [`pinact`][pinact] tool.**

    This prevents supply chain attack when action is compromised and its tag is moved to malicious commit, see [documentation](https://docs.github.com/en/actions/reference/security/secure-use).

- **Only official actions (`actions/*`) are allowed.**

    GitHub Actions are not isolated and have full access to build artifacts, tokens, etc. Secure use of a third-party action would require full audit of its source code, and often maintaining a fork that rebuilds committed JavaScript bundles from sources.

- **Version freeze and checksum verification of downloaded packages.**

    Rationale is the same as for pinning GitHub Actions. Currently the only package we download manually is `pixi` (see below), and it manages the rest dependencies.

- **Build environment is handled entirely by [`pixi`][pixi] package manager.**

    It provides several bonuses:

     - Build environment is fully freezed and reproducible. Versions and checksums of dependencies are added to a lock file.
     - Build environment is identical on CI runner, developer's machine, and customer's machine.
     - Multiple build environments can be defined easily (e.g. for different versions of Go and .NET).
     - Caching is trivial to implement.

[pinact]: https://github.com/suzuki-shunsuke/pinact
[pixi]: https://pixi.prefix.dev/
