# Opeartion

- An Intent can express one or several Operations.
- A Request references an Operation.
- A Resource defines which Operations it supports.
- A Backend implements an Operation for a Resource.


# Question
1. What exactly is an Operation?
1. How does a Resource declare which Operations it supports?


# Design

- A Kind **cannot redeclare an inherited Operation identifier**.
- However, the implementation of an inherited Operation **can be overridden** by a child Kind.
- That implementation will be represented later by `ImplementedOperation`, not by `Operation` itself.

So the concepts remain separate:

| Concept                | Responsibility                                     |
| ---------------------- | -------------------------------------------------- |
| `Operation`            | Identifies what can be done                        |
| `Kind`                 | Defines supported Operations                       |
| `ImplementedOperation` | Defines how an Operation is implemented for a Kind |

Therefore, **Operation inheritance supports implementation overrides, not Operation identifier redeclarations.**

- Operation inheritance supports implementation overrides, not Operation identifier redeclarations.



- **Operation:** Identifies an operation, such as `Read`, `Delete`, or `Inspect`.
- **Kind:** Defines the Operations supported by that resource kind, including inherited Operations.
- **ImplementedOperation:** Lists the Operations actually implemented by a Kind.


We're in **POC 2 — Operation**, specifically implementing the `Kind` model.

### **Current progress**



Completed

&#x20;Constructor and basic accessors:



- A Kind can own zero or more Operations.
- A child kind inherits its parent's supported Operations.
- A Kind cannot redeclare an inherited Operation **identifier**.
- Duplicate owned Operations are invalid.
- `ImplementedOperation` will be addressed separately. It will list the Operations implemented by a Kind.
- Implementation inheritance and overrides remain to be designed.

### **Next step**

We should update `New()` to reject:

1. Duplicate Operations in `ownOpe`.
2. Operations already inherited from the parent.
3. Operations already present in `commonOpe`.

Then implement `SupportedOperations()` without deduplication.

**One important distinction:** an Operation in `commonOpe` cannot be redeclared as an owned Operation either.