[//]: #(home)
[home domain]: ../../README.md
[home doc]:    ../../../README.md
[home topic]:  ../whatis/ep.md

[↖ Go][home topic] · [↖ Language][home domain] · [↖ Doc][home doc]

[//]: #(doc)
[topic whatis]: ../whatis/build
[package whatis]: ../whatis/build


<div align="center">

# Langage Go — Tutorial - manage service

[↑ Whatis][topic whatis]

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>

# Related topics

| Kind | Topic | Location |
|-|-|-|
| Whatis | [Package][package whatis]| internal |



# Project Files

- This folder contains the following files to manage services:
- All files are located in the same directory as this README file.

## Bash version

**create a linux service (idempotent)**
- [`create-svc`](./create-svc) – create-svc

**delete a linux service (idempotent)**
- [`delete-svc`](./delete-svc) – delete-svc

**manage services**
- [`manage-svc`](./manage-svc) – manage-svc

## Go Files

**manage services**
- [`manage-svc.go`](./manage-svc.go) – manage-svc

**how-to compile**
- on linux: `go build -o mxtest mxtest.go ./mxtest`
- cross-ptf: 
    - std: `GOOS=linux GOARCH=amd64 go build -o manage-svc-linux manage-svc.go`
    - ensure static code: it won't need glibc on the target
        -  `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o manage-svc-linux manage-svc.go`


