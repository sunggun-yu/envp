# ENVP

![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/sunggun-yu/envp)
![GitHub all releases](https://img.shields.io/github/downloads/sunggun-yu/envp/total)
![test](https://github.com/sunggun-yu/envp/actions/workflows/test.yaml/badge.svg)
![release](https://github.com/sunggun-yu/envp/actions/workflows/release.yaml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/sunggun-yu/envp)](https://goreportcard.com/report/github.com/sunggun-yu/envp)
[![codecov](https://codecov.io/gh/sunggun-yu/envp/branch/main/graph/badge.svg?token=3V5SJ002BS)](https://codecov.io/gh/sunggun-yu/envp)

`ENVP` is a shell wrapper command-line tool for macOS and Linux that enables you to run commands or shells with specific environment variable configurations based on profiles. It also allows you to run scripts to set up these profiles. With ENVP, you can easily switch between different environment configurations, even simultaneously in different terminal windows. This tool provides a convenient way to manage and control your environment variables for various development and testing scenarios.

![envp intro](docs/assets/envp-intro.gif)

## Installation

brew:

```bash
brew install sunggun-yu/tap/envp
```

### Verify a release

Each release archive on the [releases page](https://github.com/sunggun-yu/envp/releases) comes with an SPDX SBOM (`*.sbom.json`) and a signed build provenance attestation. Check that an archive was built from this repository by its release workflow with the [GitHub CLI](https://cli.github.com/):

```bash
gh attestation verify envp_<version>_darwin_arm64.tar.gz -R sunggun-yu/envp
```

## Quick Start

### Config file

Location of config file is `~/.config/envp/config.yaml`, or `$XDG_CONFIG_HOME/envp/config.yaml` when `XDG_CONFIG_HOME` is set.

To use another file, pass `--config <path>` (`-c`) or set `ENVP_CONFIG`. The flag wins over the variable. `envp config path` prints the file envp uses, and commands run by envp get `ENVP_CONFIG` set to it, so a nested `envp` reads the same file. A file named with `--config` or `ENVP_CONFIG` must exist; envp only creates the default file.

Whatever sets `ENVP_CONFIG` (a `.envrc`, a wrapper script, an agent's settings) decides which init-scripts run, just as `KUBECONFIG` decides which cluster you talk to. Check it with `envp config path`.

```bash
envp --config ./team.yaml list
ENVP_CONFIG=./team.yaml envp dev -- kubectl get pods
```

> please create folder and config file if it is not created.
>
> ```bash
> mkdir -p ~/.config/envp
> vim ~/.config/envp/config.yaml
> ```

config file example:

```yaml
default: ""
profiles:
  my-profile:
    desc: profile description
    env:
      - name: HTTPS_PROXY
        value: http://some-proxy:3128
      - name: MY_PASSWORD
        value: $(cat ~/.config/my-password-file)
    init-script:
      - run: |
          echo "this is init script 1"
      - run: |
          echo "this is init script 2"
```

### Editor support and checks

A JSON Schema for the config file is at [`schema/config.schema.json`](schema/config.schema.json). Editors that use the YAML language server (VS Code with the Red Hat YAML extension, Neovim, Zed, JetBrains) give completion, hover docs and errors when the first line of the config is:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/sunggun-yu/envp/main/schema/config.schema.json
```

The schema catches mistakes envp would otherwise ignore or misread: a misspelled field such as `init_script`, an `env` entry without `name` or with a misspelled key, an init-script step without `run`, and spaces or dots in profile names. Top-level keys other than `profiles` are allowed, so blocks that only hold YAML anchors keep working.

Any JSON Schema validator can check a config from the command line, for example [check-jsonschema](https://github.com/python-jsonschema/check-jsonschema):

```bash
check-jsonschema --schemafile https://raw.githubusercontent.com/sunggun-yu/envp/main/schema/config.schema.json ~/.config/envp/config.yaml
```

A validator's error can quote the value it rejects, such as a whole init-script. For a config that holds secrets, don't paste that output into an issue, a CI log or an agent's context. The exit code alone tells you whether the file is valid.

envp keeps the modeline when `add`, `edit`, `delete` or `use` rewrites the file, as long as it is the first line and the file has no other comments. This schema describes the 1.x format and stays at this URL; a 2.0 format will get its own file.

### Start new shell with profile

You can create new shell session with injected environment variable from your profile.

```bash
# start new shell session with specific profile
envp start my-profile
```
