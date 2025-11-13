# goapt

APT package manager TUI application built with goui framework.

![Preview](./docs/preview.png)

## Features

- List packages with table view
- Show package details
- Install packages (mock implementation)
- Search functionality
- Command autocomplete

## Commands

- `:lp` or `:list_packages` - List all packages
- `:sp <name>` or `:show_package <name>` - Show package details
- `:ip <name>` or `:install_package <name>` - Install package
- `/` - Enter search mode
- `:` - Enter command mode

## Run

```bash
go run ./cmd/goapt
```

## Build

```bash
go build ./cmd/goapt
```

## States

- **APT Packages**: Table view listing available packages
- **Package Details**: Text view showing package information

The application demonstrates clean architecture patterns with mock APT commands.
