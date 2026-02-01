# 01 - Introduction
https://gobyexample.com/values

## Packages

Every Go program is made up of `packages`.

Programs start running in package `main`.

This program is using the packages with import paths "fmt" and "math/rand".

By convention, the package name is the same as the last element of the import path. For instance, the "math/rand" package comprises files that begin with the statement package rand.

```shell
package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("My favorite number is", rand.Intn(10))
}

```

## Run or build

[text](01.go)

Go programs can run directly
```shell
$ go run hello-world.go
hello world
```
Sometimes we’ll want to build our programs into binaries. We can do this using go build.

```shell
$ go build hello-world.go
$ ls
hello-world    hello-world.go
```

We can then execute the built binary directly.
```shell
$ ./hello-world
hello world
```
## Values

```go
```

## Variables

https://gobyexample.com/variables
```

```


https://devhints.io/go