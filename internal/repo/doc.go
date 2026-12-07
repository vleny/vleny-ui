// Package repo holds the repository-wide checks that used to sit beside the
// module: the dependency boundary, the source rules and the documentation
// gates. They are not part of the library API, so one package keeps them
// together and leaves the module root free of test-only code.
package repo
