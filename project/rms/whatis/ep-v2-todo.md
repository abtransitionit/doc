# POC 3 — Backend

## Backend association

A **Kind** associates **Operations** with one or more **Backend implementations**.

For example:

```
file
  Read
    backend1
    backend2
  Write
    backend1
    backend2
  Checksum
    backend
  Copy
    backend
```


```
Kind: file
  Operation: Read
    Backend 
      name: shell
      Implementation: executes a shell command
    Backend 
      name: xx
      Implementation: ...
    Backend
      name: go-fs
      Implementation: uses Go filesystem APIs
  Operation: write
    Backend 
      name: http
      Implementation: ...
    Backend 
      name: xx
      Implementation: ...
    Backend
      name: go-fs or what i want
      Implementation: uses Go filesystem APIs
```      
## Inheritance

A child Kind inherits:

- Its parent's Operations.
- All Backend implementations associated with those Operations.

⁉️ Inheritance is cumulative across the Kind hierarchy.

## Overrides and extensions

A Kind can:

- Override an inherited Backend implementation while retaining its identifier.
- Add a new Backend implementation to an inherited Operation.
- Define new Operations and associate Backend implementations with them.

Overrides affect only the matching Backend implementation. Other inherited implementations remain unchanged.

### **4. Deferred capability**

Explicitly disabling an inherited Backend implementation is not supported for now. We can revisit this if a real requirement emerges.

### **5. Backend identity**

Each Backend implementation has a stable identifier within its Kind/Operation association.

An override retains the identifier of the implementation it replaces. The Go representation of this identifier remains to be designed.

## **Next: Define the Backend concept**

Before writing code, I suggest one more distinction:

- **Backend:** the implementation mechanism itself (e.g. Go filesystem, Shell, APT).
- **Backend implementation:** the implementation of a specific Operation for a specific Kind.

For example, `Shell` could be a Backend, while `Shell` implementing `Read` for `file` is a Backend implementation.

**Do you agree with this distinction?**


---
---
---
---
---
---
---
---
---

**Q:** if (operation, resource, backend_name) = the registry Key  -> what is the registry value ?


**R1:** The registry value is **What is returned by the backend**



**R2:** The registry value is **the implementation** — but "the implementation" is worth being precise about, because there are two reasonable granularities:

**Option A — value = a function/handler (the callable itself)**

```
(op, resource, backend_name) → impl
```

where `impl` is the callable that performs the operation, e.g. `read_file_fs`, `read_file_go`. Simplest form. But then the value carries no metadata, and the caller must already know the signature for that `(op, resource)`.

**Option B — value = a backend descriptor/record**

```
(op, resource, backend_name) → { impl, meta... }
```

where the record bundles:

- `impl` — the callable/handler
- (optionally) `name` itself, for introspection
- (optionally) implementer/owner, version
- (optionally) capability/parameter info the contract needs

I'd lean **B**, because:

- You've already decided **collision → reject**, which means the registry does more than store a pointer — it validates registration. A descriptor gives it something to validate and report.
- You deferred **default selection**; a descriptor is the natural place a `default: true` flag would later live, without changing the key.
- Introspection ("list backends for `(read, file)`") needs the name/metadata anyway.

So: **key = `(operation, resource, backend_name)`, value = a descriptor whose essential field is the implementation, plus room for metadata (owner, version, later default flag).**

One thing to keep the two halves consistent: since `backend_name` is already *in the key*, the descriptor doesn't strictly need to repeat it — but keeping it in the value too makes listing/introspection self-contained. Minor redundancy, usually worth it.

Want me to write the minimal descriptor shape (just the fields you've actually justified so far, nothing speculative)?


---
---
---
---
---
---





**summary**: 
- backend = named driver for a (operation, resource) contract; 
- implementers register names; 
- callers select
- default comes later. Want to go into the collision/registry question next?

---
---
---
---
---


---
---
---
---
---
---
---
---
---





# POC 3 — Backend

Good. We'll keep `Backend` independent from `Kind`. It will declare which Kind/Operation 

## 1. Responsibility

A **Backend** represents an implementation mechanism for performing Operations on Resources.

- `Operation` defines **what** should be done.
- `Kind` defines **which Operations** a Resource supports.
- `Backend` defines **how** an Operation is implemented for a Kind.

## 2. Relationship with Kind and Operation

A Backend declares one or more supported combinations of Kind and Operation.

For example:

| Backend       | Kind      | Operation |
| ------------- | --------- | --------- |
| Go filesystem | `file`    | Read      |
| Go filesystem | `file`    | Write     |
| Shell         | `file`    | Read      |
| Shell         | `file`    | Delete    |
| APT           | `package` | Install   |

This gives us two distinct sets of capabilities:

- **Kind capabilities:** Operations supported by a Resource Kind.
- **Backend capabilities:** Kind/Operation combinations implemented by a Backend.

A Backend can implement only a subset of the Operations supported by a Kind. Multiple Backends can implement the same combination.

### **3. One important design question**

How should Backend capabilities relate to Kind inheritance?

For example, suppose:

- `file` supports `Read`.
- `file/regular` inherits `Read`.
- A Backend declares support for `file` + `Read`.

Should that Backend automatically support `file/regular` + `Read` as well?

My recommendation is **yes**: Backend support should follow Kind inheritance. This avoids having to declare the same capability for every child Kind.

Does that match your intention?


---
---
---
---
---

My idea
```
file
├── copy            → backend
├── read            → backend1, backend2
├── checksum        → backend
└── write           → backend1, backend2

file/regular
└── (inherits all from file — nothing added)

file/regular/txt
└── + append, replace, line-in-file   (inherited: copy, read, checksum, write)

file/regular/structured
└── + append, replace, line-in-file   (each overridable)
```
---
---
---
---
---
---



1. ✅ A Kind owns Operations.
2. ✅ An Operation can have one or more Backend implementations.
3. ✅ Child Kinds inherit their parent's Operations and their associated Backend implementations.
4. ✅ A child Kind can override an inherited Backend implementation.
5. ✅ A child Kind can also own new Operations, potentially with their own Backend implementations.
6. ✅  Descendants inherit those new Operations and implementations, and can override them too.
7. ✅ A Kind can override one of several inherited Backends
    - For example, `file/regular` overrides `Read/backend1` but keeps `Read/backend2`.
8. ✅ A Kind can add another Backend implementation without overriding an inherited one?
    -  For example, `file/regular` inherits two Read backends and adds `backend3`.
9. ✅ A Kind can explicitly disable an inherited Backend implementation?**
    - ❌ For example, `file/regular` inherits `Read/backend2` but decides not to support it.

For example:

- `file` owns `Read`, implemented by `backend1` and `backend2`.
- `file/regular` inherits both implementations.
- `file/regular/txt` inherits them and adds `Append`, `Replace`, and `LineInFile`.
- `file/regular/structured` inherits everything from `file/regular/txt` and can override implementations.

### **One important distinction**

‼️ An override replaces an inherited **Backend implementation for an Operation**, not the Operation identifier itself.

### **My questions**




Perfect. We have two confirmed rules:

1. **Selective override:** A Kind can override one inherited Backend implementation without affecting the others.
2. **Extension:** A Kind can add Backend implementations while retaining inherited ones.

For the third point, I recommend the simplest solution for now:

3\. **No explicit disabling:** A Kind cannot explicitly disable an inherited Backend implementation in this POC.

If we need this later, we can introduce an explicit mechanism to exclude inherited implementations. We don't need to design that mechanism now.

### **Current inheritance rules**

- A Kind inherits its parent's Operations and their Backend implementations.
- A Kind can override an individual inherited Backend implementation.
- A Kind can add Backend implementations to an inherited Operation.
- A Kind can define new Operations and associate Backend implementations with them.
- These changes propagate to descendant Kinds.

**One remaining question:** Should Backend implementations have their own identifiers (names), so that an override explicitly identifies which inherited implementation it replaces? For example, `Read/backend1` is replaced by another implementation still identified as `backend1`.




---
---
---
---
---
---
---
---
---
---


Yes — that's driver selection, with one important nuance from your answers:

**It's driver selection where the implementer registers the driver names, not the caller inventing them.**

So the model is:

- `(operation, resource)` = the **interface/contract** — what must be done.
- **Each implementer** provides one or more **named backends** = the **drivers** implementing that contract.
- At least one named backend must exist per contract; a **default** (unnamed/selected-by-default) is a later concern.
- The caller then *selects among the registered names* — but the names come from the implementers, not the caller.

That's exactly how drivers work: the hardware/vendor (implementer) publishes `nvme`, `ahci`, etc.; the system (caller) picks one by name. The caller doesn't get to call its own implementation `fs` — the filesystem implementer does.

Two touchy points worth pinning down now, since they shape everything later:

1. **Name collisions.** If two implementers both register `go` for `(read, file)`, what happens? (Reject the second? Namespace by implementer? First-wins?) This is the "touchy" part of implementer-chosen names.

2. **Who resolves the name → implementation at call time?** A registry keyed by `(op, resource, name)`? That's the natural structure implied by "scoped to op+resource."

If you're happy with that, the concise summary is: **backend = named driver for a (operation, resource) contract; implementers register names; callers select; default comes later.** Want to go into the collision/registry question next?
---
---
---
---
---
---
---
---
---
---
---
---
---
---
---



# Operation vs. Action

Consider:

- Install a package.
- Read a file.
- Start a service.
- Load a kernel module.

These are actions that can be performed on Resources.

But our definition also says:

> An Operation defines what RMS is asked to do with a Resource.

That introduces another meaning: Operation is the *requested unit of work*, not necessarily the action itself.

## **2. A possible distinction**

I suggest we consider these two concepts:

| Concept   | Meaning                               | Example                          |
| --------- | ------------------------------------- | -------------------------------- |
| Action    | A type of action available to perform | `Install`, `Read`, `Start`       |
| Operation | An action applied to a Resource       | Install Nginx, Read `/etc/hosts` |

In this interpretation:

- **Action** is generic and reusable.
- **Operation** associates an Action with a Resource.
- **Intent** expresses what an Agent wants to accomplish.
- **Request** represents the work RMS needs to perform.

This would also explain why an Operation can require parameters and be referenced by a Request.

## **3. My recommendation**

Before changing the documentation or writing code, let's settle this conceptual distinction.

I lean towards introducing **Action** as the generic concept and keeping **Operation** as the application of an Action to a Resource.

However, there is one important question:

Does an Operation represent an individual action on a Resource, or can it represent a higher-level task composed of several actions?

For example, is "Install Nginx" one Operation, or is it a task that may involve several Operations?

That distinction will help us avoid confusion when we introduce Request and Intent.




----
----
----
----
----
----
----
----
----
----


I agree with you. **Action is probably too restrictive.** It suggests something actively changing the state of a Resource.

Consider these examples:

| Operation     | Nature                |
| ------------- | --------------------- |
| `Install`     | Changes state         |
| `Start`       | Changes state         |
| `Read`        | Retrieves information |
| `Check`       | Observes or verifies  |
| `IsValid`     | Evaluates a condition |
| `IsInstalled` | Evaluates a condition |
| `GetState`    | Retrieves information |

They are all valid Operations, but they don't all represent actions in the usual sense.

## **My recommendation: keep Operation**

I actually think **Operation is the right neutral term**. We don't necessarily need another concept called Action.

I'd refine its definition slightly:

> An **Operation** represents a behavior that RMS can invoke or evaluate on a Resource.


## **One important distinction**

I would also slightly change this sentence from our existing documentation:

Instead of:

> An Operation represents an action that can be performed on a Resource.

Use:

> An Operation represents a behavior that can be performed or evaluated on a Resource and that RMS can execute.

This accommodates all our examples, including passive checks and validations.

**My vote: retain&#x20;**`Operation`**, don't introduce&#x20;**`Action`**.** It is already sufficiently neutral and fits the architecture we've been defining.



---
---
---
---
---
---
---
---


This is exactly the distinction we need to clarify.

I think we have **three different things**, not two:

1. **Operation type:** `Install`, `Read`, `Create`, `IsValid`, etc.
2. **Resource:** the concrete entity concerned, e.g. Nginx package.
3. **Operation instance / invocation:** applying an Operation type to a particular Resource, with its parameters.

For example:

**Operation type**

`Install`

**Resource**

`Package: nginx`

**Operation invocation**

`Install` + `Package: nginx`

**Intent**

"Install Nginx on server o1u."

- "Install Nginx" is not an Operation type**. 
- It is an Operation **applied** to a specific Resource.

This also fits our earlier terminology:

- An Intent expresses what the Agent wants.
- RMS converts it into one or more Requests.
- A Request references the Resource and the Operation to perform.
- The Backend implements the Operation.

## **What I propose for POC 2**

We should introduce the distinction explicitly:

| Concept                         | Go representation (proposed)         |
| ------------------------------- | ------------------------------------ |
| Operation type                  | `Operation`                          |
| Operation types                 | `Install`, `Read`, `Create`, etc.    |
| Operation applied to a Resource | To be represented later by `Request` |

This means we can start with:

```
type Operation string

const (
    Create Operation = "create"
    Read   Operation = "read"
    Update Operation = "update"
    Delete Operation = "delete"
    Install Operation = "install"
)
```

**One important point:** I would not introduce an `OperationInstance` structure yet. The Request POC should define how the Resource and Operation are brought together.

I suggest we update the terminology documentation first, then proceed with the Go implementation.



---
---
---
---
---
---
---
---
---
---


## Target

- How does RMS connect to and interact with a target?
- Are targets servers, containers, cloud resources, or something else?

## Resource Model

- How are resources identified and represented?
- Are resources always associated with a target?
1. **Identity:** 
    - Is identity unique only within a Host, or across the entire RMS system?
    - Are both fields (path and name) mandatory for every resource, including resources such as packages and kernel parameters?

2. **Resource vs Host:** Since a VM or container can be both a Host and a Resource, I think we should explicitly acknowledge this dual role. It is an important architectural concept.

I'd keep these questions open for now rather than introduce assumptions into the documentation.

## Unification Objective

- What does unifying the declarative and imperative systems mean?
- Will they share the same resource model and execution engine?


## Backend


I think this is a much better structure. In fact, I would keep exactly that approach:

1. **Explain the concept:** What is a Backend, and why does RMS need one?
2. **Give one complete example:** Show the journey from Agent Intent to RMS Request and Backend selection.
3. **Give several focused examples:** Illustrate the variety of operations and implementation mechanisms.
4. **Explain Backend selection:** Establish automatic selection as the default, with optional explicit selection.

The first example should tell a small story. The other examples should reinforce the concept without repeating the whole story.

Here is how I would put it together. I've also made a few small wording adjustments for consistency.


### **A few technical observations**

I particularly like the distinction between the first example and the other examples. The first explains the role of Backend in the overall RMS architecture; the others illustrate the concept at a more concrete level.

Two details to keep in mind as the project evolves:

- `procfs` and `sysfs` are kernel interfaces rather than commands. That's intentional and useful: a Backend can use an interface instead of executing a program.
- `remote` is a slightly different kind of example: it describes an execution mechanism rather than a specific utility. It helps demonstrate that Backends can abstract different ways of reaching and operating on a resource.

**My recommendation:** Keep this structure. It explains the concept progressively, and the first example connects Backend directly to the Intent and Request concepts we've already documented.

**One thing to keep in mind:** automatic selection is only possible when RMS has enough information to make a valid choice. For example, the target's operating system might determine which package manager Backend is appropriate.

I think this is a good direction. We can refine the selection rules later without changing the core definition of Backend.

## Operation

**About arbitrary operations and declarative mode**

- **Imperative:** Execute `systemctl restart nginx` on a Target.
- The Agent explicitly specifies the instruction to execute.

For the Declarative System, I see a slightly different possibility:

- **Declarative:** Ensure that Nginx is running on a Target.
- The Agent specifies the desired state rather than the commands to execute.
- RMS determines which Operations and Backends are needed to reach that state.

This raises an interesting distinction worth preserving:

- An **Operation** is an action that can be performed on a Resource.
- A **desired state** describes what the Resource should look like.
- RMS can use Operations to bring the Resource to that desired state.

- I would not yet classify arbitrary shell commands as Operations supported by a Resource. 
- They could instead be generic imperative instructions executed on a Target. 
- That distinction may become important when we refine the relationship between Resources, Operations, and the two subsystems.


## Execution




An execution context defines where or through which environment an Operation is actually performed. It is typically a Host, but may also involve another execution environment or an external system.

One question worth keeping open: does RMS itself always initiate execution, or can a Backend delegate it to an Agent or another execution component? That could influence how we define execution context later.


answer: how RMS actually executes and coordinates all those Requests ?

let's progressively define what happens during execution, such as 
- parameters
- results
- errors
- execution context.



- An Intent generates Requests.
- A Request can generate additional Requests.
- An Operation is performed through a Backend.


I'd suggest this order:

1. **Execution** — How RMS processes and executes Requests.
2. **Execution Plan** — Whether RMS organizes derived Requests into a plan, including dependencies and execution order.
3. **Result** — What RMS returns after performing an Operation or processing a Request.
4. **Error / Failure** — How RMS handles unsupported Operations, unavailable Backends, and execution failures.

One important architectural question for Execution will be whether Requests 
- are always executed sequentially
- whether RMS can execute independent Requests in parallel.







## POC

### scope of Poc v1
- Define several **atomic Requests** that together fulfill an Agent's Intent.

| POC | Focus | Objective |
|---|---|---|
| 1 | Core Foundations | Define the fundamental types and interfaces. |
| 2 | Resource Management | Define Resources and their supported Operations. |
| 3 | Backend | Implement Operations through Backends. |
| 4 | Execution | Execute Atomic Requests locally. |
| 5 | Transport | Execute operations on remote Hosts. |
| 6 | Request Processing | Translate Requests into Atomic Requests. |
| 7 | Intent Processing | Translate Agent Intents into Requests. |
| 8 | Registry System | Introduce generic and domain-specific registries. |
| 9 | Integration | Bring the components together in an end-to-end workflow. |

## Other
- orchestration
- dependencies
- parallel execution
- execution planning.


