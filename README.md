# tipsy

`tipsy` is command line interface helps you work with the gin framework

English | [简体中文](README-zh.md)

## Introduction

Tipsy is a command-line tool written in Go for Gin framework projects. Similar to Laravel's `artisan`, it can initialize a new Gin project and quickly generate various components like entities, repositories, controllers, middlewares, and services.

## Installation

### Using `go install`

```bash
go install github.com/YianAndCode/tipsy/cmd/tipsy@latest
```

### Download from Releases

Prebuilt binaries for Linux, macOS, and Windows on amd64 and arm64 are published on the [Releases](https://github.com/YianAndCode/tipsy/releases) page.

Download the archive that matches your platform, extract it, and place `tipsy` (or `tipsy.exe` on Windows) on your `PATH`. Each release also includes `checksums.txt` with SHA-256 hashes of the archives.

## Usage

### Create a new project

To create a new Gin project:

```bash
tipsy create <project_name>
```

*(Note: `<project_name>` is a required parameter)*

This command will generate a well-structured Gin project with the following directory layout:

```
.
├── cmd
│   └── api
│       └── bootstrap
└── internal
    ├── config
    ├── contract
    │   ├── constant
    │   │   └── errcode
    │   ├── datatype
    │   └── error
    ├── controller
    │   └── user
    ├── data
    ├── entity
    ├── log
    ├── middleware
    │   └── auth
    ├── repo
    │   └── user
    ├── router
    ├── server
    └── service
        └── user
```

### Generate components

Tipsy provides several commands to generate different components. The `<name>` argument is **required** for all component generation commands.

1. Create a new entity:

```bash
tipsy new entity <name>
```

2. Create a new repo:

```bash
tipsy new repo <name>
```

3. Create a new controller:

```bash
tipsy new controller <name>
```

4. Create a new middleware:

```bash
tipsy new middleware <name>
```

5. Create a new service:

```bash
tipsy new service <name>
```

6. Create a new handler on an existing controller:

```bash
tipsy new handler <ControllerName> <HandlerName>
```

For example, `tipsy new handler User Login` adds the `Login` method to `UserController` and creates `UserLoginRequest` and `UserLoginResponse`.

Each command will generate the corresponding Go source files with proper structure and basic implementations.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

