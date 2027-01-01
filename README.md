# go-test-html-report

> A CLI that generates HTML reports from go test results.

<div align="center">

![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/brpaz/go-test-html-report?style=for-the-badge)
[![Latest Release](https://img.shields.io/github/v/release/brpaz/go-test-html-report?style=for-the-badge)](https://github.com/brpaz/go-test-html-report/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/brpaz/go-test-html-report?style=for-the-badge)](https://goreportcard.com/report/github.com/brpaz/go-test-html-report)
[![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/brpaz/go-test-html-report/ci.yml?style=for-the-badge)](https://github.com/brpaz/go-test-html-report/actions)
[![Codecov](https://img.shields.io/codecov/c/gh/brpaz/go-test-html-report?style=for-the-badge)](https://codecov.io/gh/brpaz/go-test-html-report)
[![LICENSE](https://img.shields.io/github/license/brpaz/go-test-html-report?style=for-the-badge)](https://github.com/brpaz/go-test-html-report/blob/main/LICENSE)

</div>

## 🎯 Features

- Single, self-contained HTML page that works offline, with light and dark themes.
- Failures are listed at the top, including compiler errors and package-level panics.
- Subtests nested under their parent, with filtering by name and status.
- Slowest tests, per-package duration and coverage.
- Optional Markdown summary for GitHub Actions, and a non-zero exit code on failure.

## 🖼️ Example Output

![Screenshot](./docs/assets/images/screenshot.png)

You can find a full page screenshot of the resulting report [here](./docs/assets/images/screenshot-full.png) and a full HTML example [here](./example/test-report.html).

## 🚀 Getting Started

### Installation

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

After installing `go-test-html-report`, you can use it to generate an HTML report from your Go test results.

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

## 🤝 Contributing

Contributions are welcome! If you find a bug or have a feature request, please open an issue or submit a pull request.

## 🫶 Support

If you find this project helpful and would like to support its development, there are a few ways you can contribute:

[![Sponsor me on GitHub](https://img.shields.io/badge/Sponsor-%E2%9D%A4-%23db61a2.svg?&logo=github&logoColor=red&&style=for-the-badge&labelColor=white)](https://github.com/sponsors/brpaz)

<a href="https://www.buymeacoffee.com/Z1Bu6asGV" target="_blank"><img src="https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png" alt="Buy Me A Coffee" style="height: auto !important;width: auto !important;" ></a>

## 📩 Contact

✉️ **Email** - [oss@brunopaz.dev](oss@brunopaz.dev)

🖇️ **Source code**: [(https://github.com/brpaz/go-test-html-report)](https://github.com/brpaz/go-test-html-report)

## 📃 License

Distributed under the MIT License. See [LICENSE](LICENSE) file for details.
