// Package testapi is the module tests import to be run by udone test, with
// its types, and the messages its harness sends udone test about a test file.
package testapi

import _ "embed"

// Specifier is what a test imports the API by. With a scheme it is no
// package name: tidy does not look for it on npm, and dev does not take it
// for a package it lacks. The import map of udone test points it at JS.
const Specifier = "udone:test"

// Path is where the module is below udone's own files: dev serves it at
// /@udone/test.js.
const Path = "test.js"

// JS is the module: test, as Deno.test, and the harnesses' runFile (a
// browser page) and runEngine (udone's engine).
//
//go:embed test.js
var JS []byte

// Types declares the module for the type checker.
//
//go:embed test.d.ts
var Types string

// Event is what the harness says of a test file as its tests run.
type Event struct {
	// Type is start, pass, fail or ignore for a test or a step; console for
	// what the page logs; uncaught for an error no test caught; load when the
	// file does not load; only when a test has only; browser, from udone's
	// engine, for a test it leaves to the browser; done when every test has
	// ended. udone test adds closed when the page goes before done, and skip
	// for a test that needs a browser when there is none.
	Type string `json:"type"`
	// Name is the test's, and a step's below it after a slash, as Go names
	// subtests.
	Name  string  `json:"name,omitempty"`
	Ms    float64 `json:"ms,omitempty"`
	Error *Error  `json:"error,omitempty"`
	Level string  `json:"level,omitempty"` // of console: log, info, warn, error, debug
	Text  string  `json:"text,omitempty"`  // of console
	// Where is where a test ran, engine or browser: udone test sets it on
	// start.
	Where string `json:"-"`
}

// Error is an error a test threw, or an uncaught one.
type Error struct {
	Message string `json:"message"`
	Stack   string `json:"stack,omitempty"` // as the browser wrote it, the message first
}
