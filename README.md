# gopurs-node-fs

Go adaptation of the `Node.FS` PureScript library (`purescript-node-fs`).
The public API is in `src/Node/`; the sibling `.go` files supply the Go FFI
backed by Go's `os`, `path/filepath`, and `syscall` packages alongside
`gopurs-node-streams` and `gopurs-js-date`, and the `.js` files keep
JavaScript FFI parity.

## Local Go development

This checkout is part of the gopurs library family. Use the
[local Go development guide](../gopurs/README.md#develop-one-library-locally)
for toolchain setup, sibling dependencies, Spago configuration (`spago.yaml`),
and Go commands. Run the native preflight tests and PureScript test suite
(`Test.Main`) with:

```sh
./bin/test
./bin/test --dev
```

## Native behavior

`createReadStream` and `createWriteStream` preserve the opened file and open
errors through the paired `gopurs-node-streams` native adapters. The pipe
regression (`test/Streams.purs` + `test/streams-result.mjs`) copies arbitrary
multichunk UTF-8 content and an empty file, waits for destination completion,
and asserts exact contents; zero exits without both completed assertions fail
the suite.

`bin/test` also runs standalone native Go tests for permissions
(`test/chmod-native.mjs`) and `stat` error semantics (`test/stat-native.mjs`).
Set `GOPURS_NATIVE_TEST_RACE=1` to enable Go race detection.

## Overview

PureScript bindings to Node's `fs` module.

## Documentation

Module documentation is [published on Pursuit](https://pursuit.purescript.org/packages/purescript-node-fs).
