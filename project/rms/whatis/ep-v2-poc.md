
[//]: # (home)
[home domain]: ../../README.md
[home doc]: ../../../README.md

[↖ Project][home domain] · [↖ Doc][home doc]

[//]: # (doc)
[blue whatis]: /project/blueprj/whatis/ep.md
[agent whatis]: ../whatis/pp1.term.md#agent

<div align="center">

# Project RMS - POCs

RMS. A unified Resource Management System

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>

# The POCs

Each POC will focus on validating specific architectural concepts through working Go code. Each POC should:

- Validate a specific architectural concept.
- Introduce only the components required for that concept.
- Produce working Go code.
- Establish a foundation for subsequent POCs.
- Allow existing design decisions to be reviewed and refined based on implementation findings.

### POC Structure

Each POC should document the following:

1. **Objective:** What are we trying to validate?
2. **Scope:** What is included and excluded?
3. **Design:** Which packages, types, and interfaces are required?
4. **Implementation:** Implement the proposed design in Go.
5. **Validation:** Test and demonstrate the expected behavior.
6. **Outcome:** Document the results, decisions, and implications for subsequent POCs.

### POC Roadmap

The roadmapd introduce one concept at a time, understand its boundaries, and establish its structure before moving on.

Each POC introduces only the types, structures, and interfaces necessary to establish the concept being addressed.

Each POC introduces a limited set of concepts, types, structures, and interfaces. The objective is to establish each concept independently before progressively connecting it with the others.

The initial proposed sequence is:

| POC | Focus | Objective |
|---|---|---|
| 1 | Resource | Introduce the `Resource` concept and establish its initial Go structure. |
| 2 | Operation | Introduce the `Operation` concept and define its relationship with `Resource`. |
| 3 | Backend | Introduce the `Backend` concept and define its relationship with Operations and Resources. |
| 4 | Target | Introduce `Host`, `Cluster`, and `Target`. |
| 5 | Execution | Introduce the execution model and `AtomicRequest`. |
| 6 | Transport | Introduce the `Transport` concept and its relationship with execution. |
| 7 | Request | Introduce the `Request` concept and its relationship with the previously established concepts. |
| 8 | Intent | Introduce the `Intent` concept and its relationship with Requests. |
| 9 | Registry | Introduce the generic registry and domain-specific registries. |
| 10 | Integration | Bring the concepts together in an initial end-to-end workflow. |



## Roadman Evolution

The sequence and scope of POCs may evolve based on:

- Dependencies discovered during implementation.
- Architectural decisions validated or challenged by a POC.
- New requirements identified during development.


# POC 1 — Resource

**Objective**

- Define the `Resource` GO structure.

## Design

```go
// github.com/abtransitionit/go-rms/internal/resource
type Resource struct {
	kind string
	path string
	config map[string]any
}

func (r Resource) Name() string {
	return ""
}
```

## Resource sreation

Resources are created through a **constructor**.

```go
func New(kind, path string, config map[string]any) Resource
```

**Contract**
- `kind` is required.
- `path` is required.
- `config` is optional and can be `nil`.

**Validation**

- `kind` must not be empty.
- `path` must not be empty.
## Validation

- ✅ Verify that Resources can be instantiated.
- ⚠️ Verify that their identity and attributes can be represented.



## Todo ⚠️

### out scope
- `Parse()` requires a defined serialization format
- It includes how to encode and restore `config`. 


Let's start **POC 2 — Operation**.

As with POC 1, we'll introduce one concept at a time, validate it independently, then integrate it into the existing application.

## POC 2 — Operation

**Objective**

- Define the `Operation` GO structure.
- its relationship with `Resource`.

**Initial scope**

- Define the `Operation` structure.
- Define how an Operation is identified.
- Define how a Resource declares or exposes its supported Operations.
- Implement and test the initial Go code.
- Extend the integration scenario to demonstrate Resource and Operation together.

## **First design question**

I suggest starting with a simple definition:

An **Operation** represents an action that can be performed on a Resource.

For example, a file Resource might support:

- `Create`
- `Read`
- `Update`
- `Delete`

A package Resource might support:

- `Install`
- `Uninstall`
- `Upgrade`

**How do you envision an Operation in Go?** Would you prefer it to be identified by a simple string (e.g. `"install"`) initially, or do you already have a structure in mind?


# POC 3 — Backend


We split it into small, verifiable increments. In which each revision must:

1. Introduce at most a small number of new types or methods.
1. Reuse existing building blocks.
1. Update the integration application.
1. Include tests.
1. Produce a working, verifiable result.
1. Establish the foundation for the next revision.
1. **Never** redesign existing building blocks **unless** implementation demonstrates a concrete problem.

| Revision | Focus | Expected result |
| -- | -- | -- |
| 3r1 | Backend | Create and inspect Backend instances.                                          |
| 3r2 | Operation / Backend association | Associate one Operation with one or more Backends, independently of Kind. |
| 3r3 | Kind association | Associate an existing Kind with its Operation/Backend definitions. |
| 3r4 | Inheritance | Retrieve inherited associations from a Kind hierarchy. |
| 3r5 | Override | Override one inherited Backend implementation. |
| 3r6 | Integration | Use the associations to resolve a Backend for an Operation on a Resource Kind. |


---
---
---
---
---
---


**Objective**

**Scope**

- Defining what a Backend represents.
- Associating a Backend with the Operations it implements.
- Defining how a Backend relates to a Resource Kind.
- Supporting multiple Backends for the same Operation and Resource Kind.


**First design question**

Based on our previous discussions:

- **Operation** defines *what* should be done.
- **Backend** defines *how* that Operation is performed.

I suggest representing a Backend as an implementation capable of performing one or more Operations on a specific Resource Kind.

For example:

| Resource Kind | Operation | Backend       |
| ------------- | --------- | ------------- |
| `file`        | Read      | Go filesystem |
| `file`        | Read      | Shell         |
| `file`        | Write     | Go filesystem |
| `file`        | Delete    | Shell         |
| `package`     | Install   | APT           |
| `package`     | Install   | DNF           |

This allows multiple Backends to implement the same Operation for the same Kind.

**Question:** Should a Backend be associated directly with a `Kind`, or should it be independent and declare the Kinds and Operations it supports?

My recommendation is the second: keep Backend independent, and let it declare its supported Kind/Operation combinations.


# POC 3

**scope**
- read the content of a local file using Go's standard library.


