
[//]: # (home)
[home domain]: ../../README.md
[home doc]: ../../../README.md

[↖ Project][home domain] · [↖ Doc][home doc]

[//]: # (doc)
[blue whatis]: /project/blueprj/whatis/ep.md
[agent whatis]: ../whatis/pp1.term.md#agent

<div align="center">

# Project RMS - Vision

RMS. A unified Resource Management System

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>







# Intent Format

An **Intent** describes what an **Agent** wants RMS to do or accomplish — a goal, expressed in terms of an **Operation**, a **Resource**, and a **Target**. It:

- Is the external representation of a goal submitted by an Agent.
- Is expressed as a single string.
- References a **Resource**, an **Operation**, and a **Target**.
- Generates a **Requests** when processed by RMS.

An **Intent** is expressed as a string:

```
kind:path@operation[@host]
```


| Field | Description | Required | Default |
| -- | -- | -- | -- |
| `kind` | The resource **Kind** | **Mandatory** | — |
| `path` | The resource path | **Mandatory** | — |
| `operation` | The **Operation** to perform | **Mandatory** | — |
| `host` | The **Target** | Optional | `localhost` |


## Examples

| Intent | kind | path | operation | host |
| -- | -- | -- | -- | -- |
| `package/pkg:nginx@install@o1u` | `package/pkg` | `nginx` | `install` | `o1u` |
| `package/pkg:nginx@install` | `package/pkg` | `nginx` | `install` | `localhost` *(default)* |
| `package/pkg:nginx@install@` | `package/pkg` | `nginx` | `install` | `localhost` *(default)* |
| `file/file/txt:/etc/nginx/nginx.conf@read@o1u` | `file/file/txt` | `/etc/nginx/nginx.conf` | `read` | `o1u` |
| `kernel/module:overlay@load` | `kernel/module` | `overlay` | `load` | `localhost` *(default)* |


## Rules

- `kind`, `path`, and `operation` are mandatory; `host` is optional.
- The last `@` may be omitted entirely when `host` is omitted (e.g., `…@install`).
- `host` cannot contain `@` or spaces.
- `kind` segments, `path` segments, and `operation` contain only letters, digits, and `_`, `.`, `-`.
- `kind` segments and `path` segments are joined by `/`.
- The last segment of `path` is the resource `name`

Here's a documentation section for the Request, consistent with the Intent format and the rest of the document.


# Request Structure

A **Request** represents an **operation** that RMS needs to perform on a **resource** on a **target**. It:

- Is an internal representation of an operation within RMS.
- Provides RMS with a normalized representation of what needs to be done.
- References a **Resource**, an **Operation**, and a **Target**.
- May itself generate additional **Requests** during processing.


| Intent part | Request field |
| -- | -- |
| `kind` | `Resource.Kind` |
| `path` | `Resource.Path` |
| `operation` | `Operation` |
| `host` (defaults to `localhost`) | `Target.Name` |

```go
type Request struct {
    Operation string
    Resource  Resource
    Target    Target
}

type Resource struct {
    Kind string
    Path string
}

type Target struct {
    Name string
}

// KindOperation identifies the kind–operation pair a Backend is bound to.
type KindOperation struct {
    Kind      string
    Operation string
}
```



# From Intent to Request

A **Request** object is created from an **Intent** string: RMS parses the Intent string and maps its fields to the Request object.

The Intent `kind:path@operation[@host]` maps directly to a Request:

| Intent part | Request field |
| -- | -- |
| `kind` | `Resource.Kind` |
| `path` | `Resource.Path` |
| `operation` | `Operation` |
| `host` | `Target.Name` (defaults to `localhost`) |

## The Go type

```go
type Request struct {
    Operation string
    Resource  Resource
    Target    Target
}

type Resource struct {
    Kind string
    Path string
}

type Target struct {
    Name string
}
```


## Parse + build

```go
func ParseIntent(s string) (Request, error) {
    // split kind:path from the rest on the first '@'
    // then operation[@host] on the next '@'
    ...
}

func (r Request) Validate() error {
    if r.Operation == "" {
        return errors.New("empty operation")
    }
    if r.Resource.Kind == "" || r.Resource.Path == "" {
        return errors.New("empty kind or path")
    }
    if r.Target.Name == "" {
        return errors.New("empty target")
    }
    return nil
}
```

## Three decisions I need from you

1. **Is `path` the resource name?** Your Intent has `kind:path` but the Request in your doc says `Resource.Name`. Two options:
   - `Resource.Path` — keep the Intent's term (my table above).
   - `Resource.Name` — rename on parse; then say what happens to paths like `/etc/nginx/nginx.conf` (they're not really "names").
2. **Does `Target` carry a kind?** The doc says Target can be a Host or a Cluster, both of which have kinds (`host/vm`, `host/container`). The Intent only gives a name. So either the kind is resolved by lookup, or the Target kind is out of scope for v0.
3. **Can a Request carry a Backend pin?** Your Backend Selection section says an Agent *may* specify a Backend — but the Intent format has no slot for it. Options: leave it out of v0, or extend the Intent later (e.g., `kind:path@operation@host#backend`).

Answer those three and I'll write the complete `ParseIntent` with the string-splitting logic (including the "last `@` optional" rule) and the matching tests.
