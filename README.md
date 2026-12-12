# Go Workbench

A practical, project-based learning repository for developing independent software engineering skills with Go, Gin, and PostgreSQL.

## Objective

Build readable, maintainable, working software while learning Go from first principles. Introduce backend frameworks, databases, testing, deployment, and continuous integration incrementally as projects require them.

## Technology stack

- Go and the standard library — current focus
- Gin and PostgreSQL — planned backend development
- SQLite — introductory database lessons when appropriate
- Git and GitHub — version control and collaboration
- HTML, CSS, vanilla JavaScript, and HTMX — when needed
- Docker and GitHub Actions — later development and deployment workflows

## Current application

A small command-line developer introduction utility demonstrating packages, imports, the main function, and sequential function calls.

### Run locally

From the repository root with a compatible Go toolchain installed:

```bash
go run .
```

### Format and build

```bash
go fmt .
go build -o workbench .
./workbench
```

The generated executable is excluded from version control by `.gitignore`.

## Learning notes

| Lesson   | Topic                                                                        |
| -------- | ---------------------------------------------------------------------------- |
| 00.01    | [Development environment](notes/00.01-environment-setup.md)                  |
| 01.01    | [Go program structure](notes/01.01-go-program-structure.md)                  |
| 01.02.01 | [Variable Declaration](notes/01.02.01-variable-declarations.md)              |
| 01.02.02 | [Variable Assignment](notes/01.02.02-variable-assignment.md)                 |
| 01.02.03 | [Type Inference](notes/01.02.03-type-inference.md)                           |
| 01.02.04 | [Short Variable Declarations](notes/01.02.04-short-variable-declarations.md) |
| 01.02.05 | [Strings and Concatenation](notes/01.02.05-strings.md)                       |
| 01.02.06 | [Integers](notes/01.02.06-integers.md)                                       |
| 01.02.07 | [Floating-Point Numbers](notes/01.02.07-floating-point-numbers.md)           |
| 01.02.08 | [Booleans](notes/01.02.08-booleans.md)                                       |
| 01.02.09 | [Zero Values](notes/01.02.09-zero-values.md)                                 |
| 01.02.10 | [Constants](notes/01.02.10-constants.md)                                     |
| 01.02.11 | [Formatted Output](notes/01.02.11-formatted-output.md)                       |
| 01.03.01 | [Arithmetic Operators](notes/01.03.01-arithmetic-operators.md)               |
| 01.03.02 | [Integer Division](notes/01.03.02-integer-division.md)                       |
| 01.03.03 | [Remainder Operator](notes/01.03.03-remainder-operator.md)                   |
| 01.03.04 | [Compound Assignment](notes/01.03.04-compound-assignment.md)                 |
| 01.03.05 | [Increment and Decrement](notes/01.03.05-increment-and-decrement.md)         |
| 01.03.06 | [Comparison Operators](notes/01.03.06-comparison-operators.md)               |
| 01.03.07 | [Logical Operators](notes/01.03.07-logical-operators.md)                     |
| 01.03.08 | [Operator Precedence](notes/01.03.08-operator-precedence.md)                 |
| 01.04.01 | [If Statements](notes/01.04.01-if-statements.md)                             |
| 01.04.02 | [If and Else](notes/01.04.02-if-else.md)                                     |
| 01.04.03 | [Else If](notes/01.04.03-else-if.md)                                         |
| 01.04.03 | [Else If](notes/01.04.03-else-if.md)                                         |
| 01.04.04 | [Combining Conditions](notes/01.04.04-combining-conditions.md)               |
| 01.04.05 | [If with a Short Statement](notes/01.04.05-if-short-statement.md)            |
| 01.04.06 | [Switch Statements](notes/01.04.06-switch-statements.md)                     |

Next lesson: variables, constants, and primitive data types.

## Repository structure

```text
go-workbench/
├── .gitignore
├── go.mod
├── main.go
├── README.md
└── notes/
    ├── 00.01-environment-setup.md
    └── 01.01-go-program-structure.md
```

## Learning workflow

Study one manageable concept, implement a practical exercise, review and debug the implementation, document the lesson, and commit verified work using meaningful Git commit messages. Add architecture and dependencies only when they solve a real problem.

## Author

[hermit-codes](https://github.com/hermit-codes)
