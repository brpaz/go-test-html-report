# Changelog

## v0.2.0 - 2027-01-01

### Breaking Changes

- `--input` now defaults to stdin instead of `test_results.json`.
- The Nix flake drops `x86_64-darwin` and the `apps` output.
- **💥 BREAKING:** report package failures and make the report self-contained (#50) by [@brpaz](https://github.com/brpaz) ([1a17296](https://github.com/brpaz/go-test-html-report/commit/1a1729649c85ea3b9a4044cf02537e95166993c2))

Also: arm64 binaries, and the flake version now comes from the git revision.

### 🧩 Dependency Updates

- update all dependencies (#48) by [@brpaz](https://github.com/brpaz) ([b23f354](https://github.com/brpaz/go-test-html-report/commit/b23f3545d842ec258b28333aca5958b1bc77f58e))
- update module github.com/urfave/cli/v3 to v3.14.0 (#38) by [@renovate\[bot\]](https://github.com/apps/renovate) ([0515c95](https://github.com/brpaz/go-test-html-report/commit/0515c95bf8e5a16fe83ac2ae80bc3d1052d3bb34))

### 🐛 Bug Fixes

- use v7 change template variables by [@brpaz](https://github.com/brpaz) ([ed1241f](https://github.com/brpaz/go-test-html-report/commit/ed1241f1bf9fdeb7d9a2a0fde205e55e24a89dd8))
- skip minimum release age for GitHub Actions digest updates (#37) by [@brpaz](https://github.com/brpaz) ([7ed8f8d](https://github.com/brpaz/go-test-html-report/commit/7ed8f8de6ae3cc22f7f15a80bb09d81ef510c148))

### ⚠️ Maintenance

- bump draftsman to v0.4.1 (#49) by [@brpaz](https://github.com/brpaz) ([f04856f](https://github.com/brpaz/go-test-html-report/commit/f04856fe30b128b9f0e2f914ef33c68a26291dc9))
- replace release-drafter with draftsman (#47) by [@brpaz](https://github.com/brpaz) ([1ebb4cc](https://github.com/brpaz/go-test-html-report/commit/1ebb4cc8418f6df1640b93f90d9bb05af720142b))
- add FUNDING.yml by [@brpaz](https://github.com/brpaz) ([e0e13f9](https://github.com/brpaz/go-test-html-report/commit/e0e13f95db44523745213d19c0faf81f0d170230))
- \[skip ci\] 0.1.4 by [@brpaz](https://github.com/brpaz) ([7bc20f7](https://github.com/brpaz/go-test-html-report/commit/7bc20f7608a05c1a826a49c8d13729834945a129))

**Full Changelog**: https://github.com/brpaz/go-test-html-report/compare/v0.1.4...v0.2.0

## 0.1.4 - 2026-09-06

### What's Changed

- chore(renovate): upgrade config to best-practices structure @brpaz (#26)

#### 🧩 Dependency Updates

<details>
<summary>12 changes</summary>
- chore(deps): pin dependencies @[renovate[bot]](https://github.com/apps/renovate) (#27)
- chore(deps): update actions/upload-artifact action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#13)
- chore(deps): update stefanzweifel/git-auto-commit-action action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#11)
- chore(deps): update ytanikin/pr-conventional-commits action to v1.5.2 @[renovate[bot]](https://github.com/apps/renovate) (#16)
- chore(deps): update golangci/golangci-lint-action action to v9 @[renovate[bot]](https://github.com/apps/renovate) (#14)
- chore(deps): update goreleaser/goreleaser-action action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#17)
- chore(deps): update actions/create-github-app-token action to v3 @[renovate[bot]](https://github.com/apps/renovate) (#19)
- fix(deps): update module github.com/stretchr/testify to v1.12.1 @[renovate[bot]](https://github.com/apps/renovate) (#24)
- chore(deps): update release-drafter/release-drafter action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#18)
- chore(deps): update codecov/codecov-action action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#21)
- chore(deps): update actions/checkout action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#22)
- chore(deps): update actions/setup-go action to v7 @[renovate[bot]](https://github.com/apps/renovate) (#23)
</details>
**Full Changelog**: https://github.com/brpaz/go-test-html-report/compare/0.1.3...v0.1.4
## 0.1.3 - 2025-09-27

### What's Changed

#### 🐛 Bug Fixes

- fix: missing release information in the final binary + added codecov @brpaz (#10)

**Full Changelog**: https://github.com/brpaz/go-test-html-report/compare/0.1.2...v0.1.3

## 0.1.2 - 2025-09-27

### What's Changed

#### ⚠️ Maintenance

- chore: fix for skip ci not working @brpaz (#9)

#### 🧩 Dependency Updates

- chore(deps): update ytanikin/pr-conventional-commits action to v1.4.2 @[renovate\[bot\]](https://github.com/apps/renovate) (#3)
- chore(deps): update danielchabr/pr-labels-checker action to v3.3 @[renovate\[bot\]](https://github.com/apps/renovate) (#4)

**Full Changelog**: https://github.com/brpaz/go-test-html-report/compare/0.1.1...v0.1.2

## 0.1.1 - 2025-09-27

### What's Changed

#### ⚠️ Maintenance

- chore(release-drafter): fix autolabeler typo @brpaz (#2)
- ci(github-actions): fix release permissions and secrets @brpaz (#1)

#### 🧩 Dependency Updates

- chore(deps): update actions/checkout action to v5 @[renovate\[bot\]](https://github.com/apps/renovate) (#5)
- chore(deps): update actions/setup-go action to v6 @[renovate\[bot\]](https://github.com/apps/renovate) (#6)
- chore(deps): update stefanzweifel/git-auto-commit-action action to v6 @[renovate\[bot\]](https://github.com/apps/renovate) (#7)

**Full Changelog**: https://github.com/brpaz/go-test-html-report/compare/0.1.0...v0.1.1
