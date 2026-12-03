# script-moon-go-coverage

These scripts hold a Go module to its coverage floors. The `go-test-coverage` task of every project with the tag `go` runs `check-go-package-coverage.sh` in the module directory.

- `check-go-package-coverage.sh` runs the unit tests of the module once and holds each package to its floor in `GO_PACKAGE_FLOORS`, one `PACKAGE=MINIMUM` or `PACKAGE=exempt` for each package, and the module without its exempt packages to `GO_COVERAGE_MIN`. A package with no floor fails the gate. It leaves the profile in `coverage.out`.
- `strip-generated-coverage.sh PROFILE` removes the blocks of generated files from a coverage profile, so the floors measure hand-written code only.
