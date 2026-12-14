# Part 1 — Kinds, Operations, Implementation, Override

**Constants**
```
commonOpe    = [inspect, delete, create]
categoryKind = [file, host, package, kernel, service]
```

**Definitions**
- An **operation** is a string.
- A **kind** is a string of one or more `/`-separated *segments*, each a non-empty string with no `/`.
- The *depth* of a kind is its number of segments. Depth is unlimited.
- The *parent* of a kind `K` is the kind obtained by removing its last segment. A depth-1 kind has no parent.
- The ***category*** of a kind is its first segment.
- A ***category*** is a kind of depth 1 whose segment is one of `categoryKind`.

**Syntax**

Declarative

```
kind <dec>  ope      —  means: kind declares ope   - ⟺ ope ∈ DeclaredOpe(kind)
kind <impl> ope      —  means: kind implements ope - ⟺ ope ∈ ImplementedOpe(kind)
kind <over> ope      —  means: kind overrides ope  - ⟺ ope ∈ OverridenOpe(kind)
```

Derived:
```
kind <inh>  ope      —  means: kind inherites ope   - ⟺  ope ∈ InheritedOpe(kind)
kind <sup>  ope      —  means: kind supports  ope   - ⟺  ope ∈ SupportedOpe(kind)
```

**Operation groups per kind K**
- `CommonOpe(K)` = `commonOpe` if K is a category, else ∅
- `DeclaredOpe(K)` = `{ ope | K <dec> ope }`
- `InheritedOpe(K)` = `SupportedOpe(parent(K))` if K has a parent, else ∅
- `SupportedOpe(K) = CommonOpe(K) ∪ InheritedOpe(K) ∪ DeclaredOpe(K)`
- `ImplementedOpe(K) = ImplementedOpe(parent(K)) ∪ { ope | K <impl> ope }` (parent term = ∅ for categories)
- `OverridenOpe(K) = OverridenOpe(parent(K)) ∪ { ope | K <over> ope }`     (parent term = ∅ for categories)

**Constraints**
- `ImplementedOpe(K) ⊆ SupportedOpe(K)`.
- `OverridenOpe(K) ⊆ InheritedOpe(K) ∩ ImplementedOpe(K)`.

**Resolution**
- `SupportedOpe`, `ImplementedOpe`, `OverridenOpe` are computed top-down: categories first, then children in depth order.


# Part 2 — Backends

**Definitions**
- A **backend** is a pair `(label, implementation)`, attached to a pair `(kind, ope)`.
- A **backend** is a pair `(L, impl)`: `L` is a label, `impl` an implementation.
- `Backends(K, ope)` = the set of backends attached to the pair `(K, ope)` (all available backend of a pair `(K,ope)`)

**Syntax**

Declarative 

```
kind <impl> ope with (L, impl)   —  define a backend for (kind, ope)
kind <over> ope with (L, impl)   —  override an inherited backend for (kind, ope)
```

Derived:
```
kind <inh>  ope with (L, impl)   ⟺  (L, impl) ∈ Backends(parent(kind), ope)
```

**Backends per kind K**
- `Backends(K, ope) = Backends(parent(K), ope)`
  `\ { (L, _) | K <over> ope with (L, _) }`
  `∪ { (L, impl) | K <impl> ope with (L, impl) }`
  `∪ { (L, impl) | K <over> ope with (L, impl) }`
  (parent term = ∅ for categories)

**Constraints**
- `Backends(K, ope) ≠ ∅ ⟺ ope ∈ ImplementedOpe(K)`.
- `<impl>` with label `L` is valid only if `(L, _) ∉ Backends(parent(K), ope)`.
- `<over>` with label `L` is valid only if `(L, _) ∈ Backends(parent(K), ope)`.


**Behavior**
- Multiple backends may exist for the same `(kind, ope)` — each with a distinct label.
- A backend defined at a kind is inherited by all its descendants, unless overridden.
- Override replaces exactly the inherited backend with the **same label**; other labels are untouched.
- Override never adds a new label — it only substitutes the implementation of an existing inherited label.
- A label can be introduced only by `<impl>` and changed only by `<over>`; each label is unique per `(kind, ope)`.
- Backends are computed top-down: a kind's backends depend only on its parent's backends and its own `<impl>`/`<over>` declarations.

**Resolution**
- `Backends(K, ope)` is computed top-down, together with `ImplementedOpe` and `OverridenOpe`.



## Rules


Yes — everything can be written as rules with that shape. Suggested section:

---

# Rules

Each rule has the form: **if** (declarations) **then** (derived facts).
```go
// Rule: 
if
    file/regular       <impl> read with (L1, impl1)
    file/regular/ascii <impl> read with (L2, impl2)
then
    file/regular/ascii <inh>  read with (L1, impl1)      // via inheritance
    Backends(file/regular/ascii, read) = {(L1, impl1), (L2, impl2)}
```


```go
// Rule: backend inheritance
if
    P <impl> ope with (L, impl)          // declarative
    K is a descendant of P               // K <inh> reaches P
then
    K <inh> ope with (L, impl)           // derived
```

```go
// Rule: backend set
if
    K <impl> ope with (L, impl)
    (or) K <inh> ope with (L, impl)
then
    (L, impl) ∈ Backends(K, ope)
```

```go
// Rule: override replaces same label
if
    K <over> ope with (L, impl2)
    (L, impl1) ∈ Backends(parent(K), ope)
then
    (L, impl1) ∉ Backends(K, ope)
    (L, impl2) ∈ Backends(K, ope)
```

```go
// Rule: impl cannot reuse inherited label
if
    K <impl> ope with (L, impl)
    (L, _) ∈ Backends(parent(K), ope)
then
    error
```

```go
// Rule: over requires inherited label
if
    K <over> ope with (L, impl)
    (L, _) ∉ Backends(parent(K), ope)
then
    error
```

```go
// Rule: implemented ⟺ has backend
if
    ope ∈ ImplementedOpe(K)
then
    Backends(K, ope) ≠ ∅
if
    Backends(K, ope) ≠ ∅
then
    ope ∈ ImplementedOpe(K)
```


> **One caveat**: `K is a descendant of P` uses transitive `<inh>`, so strictly the inheritance rule is recursive — either state it as *"for every descendant K"* or unfold it as *"if P `<impl>`, then each direct child `<inh>`; and `<inh>` propagates one level down"*. Both express the same thing.

