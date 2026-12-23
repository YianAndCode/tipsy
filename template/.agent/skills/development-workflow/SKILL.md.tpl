---
name: development-workflow
description: Comprehensive guidelines for the development lifecycle, from rapid code scaffolding using tipsy to compiling, formatting, and debugging using the project Makefile.
version: 1.0.0
---

# Development Workflow Skill

## 1. Rapid Code Scaffolding with Tipsy

Before writing code manually, you should use [Tipsy](https://github.com/YianAndCode/tipsy), a command-line interface that helps you work with the Gin framework and quickly generate code skeletons (boilerplates) for various components.

### Generating Code Skeletons

Whenever you need to create a new module, controller, service, repository, or other components, you should **proactively use `tipsy`** to generate the initial structure rather than creating folders and files manually.

The `tipsy new --help` command lists the available subcommands:

```text
Create a new component for your Gin project.
        Supported types: entity, repo, controller, middleware, service, handler
        For example:
          tipsy new entity User
          tipsy new repo User
          tipsy new controller User
          tipsy new middleware Auth
          tipsy new service User
          tipsy new handler User Login

Usage:
  tipsy new [command]

Available Commands:
  controller  Create a new controller
  entity      Create a new entity
  handler     Create a new handler on an existing controller
  middleware  Create a new middleware
  repo        Create a new repo
  service     Create a new service

Flags:
  -h, --help   help for new
```

Pass the module name only. Tipsy adds the layer suffix, so `tipsy new controller User` creates `UserController`, `tipsy new service User` creates `UserService`, and `tipsy new repo User` creates `UserRepo`.

To add an API method to an existing controller, run `tipsy new handler <ControllerName> <HandlerName>`. For example, `tipsy new handler User Login` adds `UserController.Login` and creates `UserLoginRequest` and `UserLoginResponse` in `internal/controller/dto`.

### Installation

If `tipsy` is not installed or available in your environment, you can install it using:

```sh
go install github.com/YianAndCode/tipsy/cmd/tipsy@latest
```

## 2. Compilation and Code Formatting via Makefile (Mandatory)

After scaffolding and writing your code, the project uses a `Makefile` to streamline common tasks. **You MUST prioritize the `Makefile` over direct Go commands.**

### Strict Guidelines:

1. **Makefile First**: Before performing any build, format, or generation task, you **MUST** check if a corresponding target exists in the `Makefile`.
2. **Forbidden Commands**: If a `Makefile` target exists, you are **FORBIDDEN** from using direct commands like `go build`, `go fmt`, `go mod tidy`, or `wire`.
3. **Self-Check**: During the first verification phase of any task, you **MUST** read the `Makefile` to identify the correct entry points.

### Common Commands:

 - `make wire`: Generates dependency injection code using Wire.
 - `make fmt`: Formats the codebase using `go fmt`.
 - `make tidy`: Runs `go mod tidy` to sync module dependencies.
 - `make api`: Builds the API server.
