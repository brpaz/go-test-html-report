# Contributing to go-test-html-report

Thank you for taking the time to contribute to go-test-html-report.

## Ways to contribute

- Report a bug or suggest a feature in the [issues](https://github.com/brpaz/go-test-html-report/issues). Search the existing ones first.
- Improve the documentation.
- Send a pull request. Open an issue before starting a large change.

Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## Getting started

This project uses [devenv](https://devenv.sh/), which defines the tools and Git hooks in `devenv.nix` using [Nix](https://nixos.org/). Everyone gets the same versions, pinned in `devenv.lock`.

### Prerequisites

- [devenv](https://devenv.sh/getting-started/)
- [direnv](https://direnv.net/docs/installation.html), optional: loads the environment when you enter the folder

### Setup

```bash
git clone https://github.com/brpaz/go-test-html-report.git
cd go-test-html-report
direnv allow
```

The shell provides the tools and installs the Git hooks. Without direnv, open it with `devenv shell`.

### Alternatives

If you cannot install devenv, use the dev container, which runs the same environment:

- [GitHub Codespaces](https://codespaces.new/brpaz/go-test-html-report)
- [DevPod](https://github.com/skevetter/devpod): `devpod up https://github.com/brpaz/go-test-html-report`

## Commands

| Command                 | Does                                  |
| ----------------------- | ------------------------------------- |
| `task test`             | Runs the tests, with reports in `reports/` |
| `task test-with-report` | Renders this project's test results   |
| `task lint`             | Runs golangci-lint                    |
| `task lint-fix`         | Fixes what it can                     |
| `task snapshot`         | Builds a local GoReleaser snapshot    |
| `task nix-build`        | Builds the Nix flake                  |

`task --list` shows the tasks.

## Commit guidelines

This project uses the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) specification for commit messages. A Git hook checks that each message follows this format:

```text
<type>(<optional scope>): <description>
```

| Type          | Use for                                                   |
| ------------- | --------------------------------------------------------- |
| `feat`        | A new feature                                             |
| `fix`         | A bug fix                                                 |
| `perf`        | A performance improvement                                 |
| `refactor`    | A code change that neither fixes a bug nor adds a feature |
| `docs`        | Documentation only                                        |
| `test`        | Tests only                                                |
| `build`, `ci` | The build or the CI workflows                             |
| `chore`       | Other maintenance                                         |

A breaking change is marked with `!`, as in `feat!: drop the old API`, or with a `BREAKING CHANGE:` footer. Each commit should contain a single change. The release notes are generated from these messages.

## Pull requests

External contributors fork the repository and open the pull request from a branch based on `main`. Pull request titles follow the same Conventional Commits format, and the description explains what changes and why.

A reminder on the pull request after a week without a review is welcome.

## Releases

A push to `main` updates the draft release from the commits since the last one. Publishing the draft releases the version and updates the changelog.

## Further reading

- [Architecture decisions](docs/adr/)

## License

Contributions are licensed under the project's [MIT license](LICENSE).
