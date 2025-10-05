# treelint
A pure syntax tree based static analyzer with linters to identify code bugs.

### module structure

The following structures the project top-level architect.

```
treelint
|-- cmd                     # command-line entry
|-- conf                    # configuration file
|-- lint                    # core linter module
|-- |-- astcode                 ## syntax tree based code model
|-- |-- config                  ## configuration model
|-- |-- filesys                 ## virtual file system
|-- |-- linters                 ## linters of various languages
|-- |-- |-- clang                   ### linter for C/C++
|-- |-- |-- java                    ### linter for Java
|-- |-- |-- golang                  ### linter for Golang
|-- |-- |-- python                  ### linter for python
|-- |-- logging                 ## logging system
|-- |-- report                  ## report generator
|-- |-- util                    ## infrascture utility funcs
|-- Makefile                # binary build script
|-- go.mod                  # module dependency
```

### package structure

For each of `*_lint` package in `lints` module, it contains the following structure of linter implementation.

```
|-- *_lint
|-- |-- analyze         ### static analyzing implementation of the language
|-- |-- checker         ### static bug check implementation of the language
|-- |-- parser          ### IR/CFG/PDG parse implementation of the language
|-- |-- xxx_rule.go     ### `xxx` rule implementation of `Linter` interface
|-- |-- ***
```

### dependency layer

The packages dependency strictly adhere to the following layers.

```
cmd       --> linters | report
report    --> linters 
linters   --> cpp_linter | go_linter | java_linter | ***_linter ...
*_linter  --> astcode | filesys | logging | ruleset | util
astcode   --> filesys | logging
filesys   --> util
logging   --> util
util
```
