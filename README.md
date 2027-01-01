<div align="center">

<!-- Logo: add docs/images/logo.png and uncomment.
<img src="docs/images/logo.png" alt="Logo" width="128">
-->

# go-test-html-report

[![CI](https://img.shields.io/github/actions/workflow/status/brpaz/go-test-html-report/ci.yml?branch=main&label=CI&logo=github&style=for-the-badge)](https://github.com/brpaz/go-test-html-report/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/brpaz/go-test-html-report?style=for-the-badge)](./LICENSE)
[![Release](https://img.shields.io/github/v/release/brpaz/go-test-html-report?style=for-the-badge)](https://github.com/brpaz/go-test-html-report/releases/latest)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/brpaz/go-test-html-report?style=for-the-badge)
[![Go Report Card](https://goreportcard.com/badge/github.com/brpaz/go-test-html-report?style=for-the-badge)](https://goreportcard.com/report/github.com/brpaz/go-test-html-report)
[![Codecov](https://img.shields.io/codecov/c/gh/brpaz/go-test-html-report?style=for-the-badge)](https://codecov.io/gh/brpaz/go-test-html-report)

</div>

> A CLI that generates HTML reports from go test results.

## 🎯 Features

- Single, self-contained HTML page that works offline, with light and dark themes.
- Failures are listed at the top, including compiler errors and package-level panics.
- Subtests nested under their parent, with filtering by name and status.
- Slowest tests, per-package duration and coverage.
- Optional Markdown summary for GitHub Actions, and a non-zero exit code on failure.

<p align="center">
  <img src="docs/assets/images/screenshot.png" alt="Screenshot" width="720">
</p>

You can find a full page screenshot of the resulting report [here](./docs/assets/images/screenshot-full.png) and a full HTML example [here](./example/test-report.html).

## 🚀 Getting started

**Binary install**

The simplest way to install this tool is by using the binary release. See [Releases](https://github.com/brpaz/go-test-html-report/releases) for details.

**Go install**

```bash
go install github.com/brpaz/go-test-html-report/cmd/go-test-html-report@latest
```

**Nix** (`x86_64-linux`, `aarch64-linux`, `aarch64-darwin`)

This project ships a flake exposing the CLI as a package (`packages.default` / `packages.go-test-html-report`).

Run it directly:

```bash
nix run github:brpaz/go-test-html-report -- --version
```

Or install it into your profile:

```bash
nix profile install github:brpaz/go-test-html-report
```

**In a devenv project**

Add it as an input in your `devenv.yaml`:

```yaml
inputs:
  go-test-html-report:
    url: github:brpaz/go-test-html-report
```

Then reference the package in your `devenv.nix`:

```nix
{ pkgs, inputs, ... }: {
  packages = [ inputs.go-test-html-report.packages.${pkgs.stdenv.hostPlatform.system}.default ];
}
```

**In another flake**

Add it as an input in your `flake.nix` and reference `packages.<system>.default` from `inputs.go-test-html-report`, or add `overlays.default` to your nixpkgs overlays to get `pkgs.go-test-html-report`.

## 🔧 Usage

Pipe the output of `go test -json` into it:

```bash
go test -json -cover ./... 2>&1 | go-test-html-report -o report.html -t "Test Report"
```

`2>&1` includes errors that the go command prints outside the JSON stream.

Or read from a file:

```bash
go-test-html-report -i test-results.json -o report.html
```

### GitHub Actions

```yaml
- name: Test
  shell: bash
  run: |
    set -o pipefail
    go test -json -cover ./... 2>&1 |
      go-test-html-report -o report.html --summary "$GITHUB_STEP_SUMMARY" --fail-on-error
```

### Command flags

| Flag              | Short | Description                                                | Default Value    |
| ----------------- | ----- | ---------------------------------------------------------- | ---------------- |
| `--input`         | `-i`  | Input file containing Go test results (use '-' for stdin)  | `-`              |
| `--output`        | `-o`  | Output file for the HTML report                            | `report.html`    |
| `--title`         | `-t`  | Title for the HTML report                                  | `Go Test Report` |
| `--summary`       | `-s`  | File to append a Markdown summary to                       | -                |
| `--fail-on-error` |       | Exit with status 1 if the results contain a failure        | `false`          |
| `--help`          | `-h`  | Show help information                                      | -                |
| `--version`       | `-v`  | Show version information                                   | -                |

## 📚 Documentation

The guides are in [docs](docs/).

## 🤝 Contributing

All contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md). Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## 🫶 Support

If this project is useful to you, you can help by:

- Giving it a ⭐ on GitHub
- [Reporting bugs and suggesting features](https://github.com/brpaz/go-test-html-report/issues)
- [Contributing a pull request](CONTRIBUTING.md)
- Sponsoring its development

<div align="center">

[![Sponsor on GitHub](https://img.shields.io/badge/Sponsor-db61a2?style=for-the-badge&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/brpaz)
[![Buy Me A Coffee](https://img.shields.io/badge/Buy_Me_A_Coffee-ffdd00?style=for-the-badge&logo=buymeacoffee&logoColor=black)](https://www.buymeacoffee.com/Z1Bu6asGV)

</div>

## 📃 License

This project is licensed under the MIT license - see the [LICENSE](LICENSE) file for details.

## 📩 Contact

- **Email:** [oss@brunopaz.dev](mailto:oss@brunopaz.dev)
- **Issues:** [GitHub Issues](https://github.com/brpaz/go-test-html-report/issues)
- **Source:** [https://github.com/brpaz/go-test-html-report](https://github.com/brpaz/go-test-html-report)
