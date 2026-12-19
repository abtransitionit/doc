[//]: #(home)
[home domain]: ../../README.md
[home doc]:    ../../../README.md
[home topic]:  ../whatis/ep.md

[↖ Go][home topic] · [↖ Language][home domain] · [↖ Doc][home doc]

[//]: #(doc)
[topic whatis]: ../whatis/go.mod
[module howto]: ../howto/module

<div align="center">

# Langage Go - Howto - gowork

[↑ Whatis][topic whatis]

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>

# Related topics

| Kind | Topic | Location |
|-|-|-|
| Howto | [Module][module howto]| internal |



# create the file `go.mod`
```sh
# 1. Where is the workspace, and is it being used here?
go env GOWORK
# → /Users/max/wkspc/git/go.work  (workspace active)
# → ""                            (tool disabled it or you're outside)

# 2. What modules does it use?
go work edit -json | jq '.Use'
# (or just: cat go.work)

# 3. Does any workspace module require cobra?
go list -m all | grep cobra
# (empty → nobody requires it → that's your error)

# 4. Does go-tutorial even see the workspace when the tool runs?
(cd /Users/max/wkspc/git/go-tutorial && go env GOWORK)
```

# update `go.mod`
```sh
# add missing dependencies
go mod tidy
```
