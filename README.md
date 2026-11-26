# dotman

A simple command-line tool to manage your dotfiles.

## Description

dotman helps you manage your dotfiles by installing and uninstalling them based on a configuration file. It creates symbolic links from your dotfiles directory to your home directory, making it easy to keep your dotfiles in a version-controlled repository.

## Why not GNU Stow?

While GNU Stow is a popular tool for managing dotfiles, it has several limitations that motivated the creation of this project:

| Stow Limitation | Our Solution |
|---|---|
| **Directory symlinks** - Stow creates directory-level symlinks, which can lead to software modifications polluting your dotfile repository | **File-only linking** - Only creates file-level symbolic links, preventing accidental pollution of your dotfiles |
| **No environment-specific configs** - Cannot handle different configurations for different environments (Linux/macOS/work/home) | **Template system** - Supports environment-specific configurations through templating with per-root variables |
| **Unreliable uninstallation** - `unstow` cannot accurately track which files were originally installed | **State tracking** - Maintains a manifest of installed files for reliable uninstallation |

## Installation

To install the tool, you can clone this repository and build it using Go:

```bash
git clone https://github.com/elmhuangyu/dotman.git
cd dotman
go build -o dotman .
```

## Usage

The CLI tool provides professional subcommand handling with Cobra and structured logging with zerolog.

### Global Flags

- `--debug`: Enable debug logging for verbose output
- `--dir <path>`: Specify custom dotfiles directory (default: `~/dotfiles` if it exists, otherwise `~/.config/dotfiles`)

### Configuration

dotman supports modular dotfile management using "Dotfile" configuration files. Each module directory can contain a `Dotfile` YAML that specifies where files should be mapped.

#### Example Directory Structure

```
~/.config/dotfiles/
├── DotRoot                 # Root configuration file
├── nvim/
│   ├── init.vim
│   ├── Dotfile
│   └── lua/
│       └── config.lua
├── git/
│   ├── .gitconfig
│   └── Dotfile
├── bash/
│   ├── .bashrc
│   └── Dotfile
├── temp/                   # Will be excluded by DotRoot, see below
│   └── Dotfile
└── backup/                 # Will be excluded by DotRoot, see below
    └── old-config/
```

#### Root Configuration (DotRoot)

You can create a `DotRoot` file in your dotfiles root directory to configure global settings:

```yaml
# ~/.config/dotfiles/DotRoot
vars:
  USERNAME: "john"
  HOMEDIR: "/home/john"
  VERSION: "1.0.0"
exclude_modules:
  - "temp"
  - "backup"
  - "old-config"
```

**Root Configuration Fields:**
- `vars`: Define variables that can be used in template files (.dot-tmpl)
- `exclude_modules`: List of module directory names to skip during installation


#### Template Files

dotman supports template files with `.dot-tmpl` extension. These files are processed with Go templates and can use variables from the root configuration.

Built-in template variables:
- `{{.OS}}`: Target operating system (`runtime.GOOS`, e.g. `linux`, `darwin`)
- `{{.Arch}}`: Target architecture (`runtime.GOARCH`, e.g. `amd64`, `arm64`)
- `{{.Hostname}}`: Machine hostname
- `{{.Username}}`: Current username
- `{{.HomeDir}}`: User home directory
- `{{.ORIGINAL_FILE_PATH}}`: The absolute path to the original template file

Built-in template functions:
- `{{env "VAR_NAME"}}`: Reads an environment variable via `os.Getenv`

**Variable Precedence:** Variables defined under `vars` in `DotRoot` take precedence over built-in variables with the same name (except `ORIGINAL_FILE_PATH`, which is always set to the source template path). Any other variable must be defined under `vars` in `DotRoot`.

Example template file:

```bash
# {{.ORIGINAL_FILE_PATH}}

os = "{{.OS}}"
user_name = "{{.Username}}"
token = "{{env "MY_TOKEN"}}"
```

#### Dotfile Configuration Format

Each module can contain a `Dotfile` YAML configuration:

```yaml
# nvim/Dotfile
target_dir: "~/.config/nvim"
ignores:
  - "*.bak"
  - "scratch"
  - "**/*.log"
```

- `target_dir` (required): absolute target directory. A leading `~`, `$HOME` or
  `${HOME}` (as a whole path component only) is expanded to your home directory.
  A trailing `/` is accepted.
- `ignores` (optional): glob patterns for files that should not be linked. Patterns are matched
  against the path relative to the module directory:
  - `*` and `?` match within a single path component (they never match `/`)
  - `**` as a path component matches zero or more directories
  - a pattern that matches a directory ignores everything beneath it
  - like `.gitignore`, a pattern without a `/` (e.g. `*.bak`) matches at any depth; a pattern
    containing a `/` (e.g. `lua/plugins`) is anchored at the module root
- `when` (optional): conditional deployment criteria; if any specified condition does not match,
  the entire module is skipped:
  - `os`: matches `runtime.GOOS` (e.g. `linux`, `darwin`)
  - `arch`: matches `runtime.GOARCH` (e.g. `amd64`, `arm64`)
  - `hostname`: matches `os.Hostname()`
  - `env`: map of environment variable name to expected value
### Commands

#### `install`

The `install` subcommand creates symbolic links for your dotfiles based on module configurations.
It automatically runs a cleanup phase (uninstall) before installation to ensure a clean state
and prevent conflicts from previous installations.

```bash
# Basic usage - installs all modules with Dotfile configurations
dotman install

# With debug logging to see detailed operations
dotman --debug install

# With custom dotfiles directory
dotman --dir /path/to/dotfiles install

# Force installation (overwrite existing files)
dotman install --force

# Create missing target directories
dotman install --mkdir

# Dry-run mode (show what would be installed without making changes)
dotman install --dry-run
```

#### `uninstall`

The `uninstall` subcommand removes symbolic links created by dotman, safely leaving other files untouched.

```bash
dotman uninstall

# With debug mode
dotman --debug uninstall
```


#### Getting Help

```bash
# Show main help
dotman --help

# Show help for a specific command
dotman install --help
```

### Features

- **Modular Configuration**: Each module has its own `Dotfile` configuration
- **Safe Installation**: Only creates symbolic links, never overwrites files without warning
- **Safe Uninstallation**: Only removes links created by dotman
- **Detailed Logging**: Debug mode provides detailed operation information

## License

This project is licensed under the Apache-2 License.
