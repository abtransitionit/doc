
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



# Project Overview

**RMS (Resource Management System)** — referred to as *the system to be built* — is a software project developed in Go. Its purpose is to **provision and operate resources** on a target.

# System Architecture

RMS comprises two subsystems that are to be unified into a single coherent system.

1. **Declarative System**
   - Defines the desired state of one or more resources.
   - Provisions and operates the resources to reach and maintain that desired state.

2. **Imperative System**
   - Executes operations on resources through explicit instructions.
   - Manages resources through an imperative approach.



## The Declarative System

**Example:**

- **Desired state:** `Nginx` is installed and running on the target server.
- **Provisioning:**
  - RMS checks that the target server is accessible.
  - RMS installs Nginx if it is missing.
  - RMS ensures Nginx is running.

**Summary:**
- You specify the **desired end state** of a resource without prescribing the individual steps.
- The declarative system performs whatever actions are required to reach that state.

You're right — "A target server" isn't parallel with the declarative example, where the resource was the thing being managed (Nginx). Here's a more symmetric version:

## The Imperative System

**Example:**

- **Operation:** Install and start `Nginx` on the target server.
- **Execution:**
  - RMS connects to the target server.
  - RMS installs the Nginx package.
  - RMS executes the command to start Nginx.

**Summary:**
- You specify the **explicit instructions** to perform, step by step.
- The imperative system executes the requested operations.

## Go Structures in This Document

Several `Go` types are used throughout this document to illustrate examples. They do not represent the final types or interfaces that will be used in `RMS`.

# Terminology and Concepts

## Host, Cluster, and Target

A **Host** represents an execution environment. It can be:

- The local machine (localhost).
- A Virtual Machine (VM).
- A Container.

A **Cluster** is a collection of Hosts.

A **Target** represents the destination on which RMS operates — where resources are provisioned and/or operated. It can be a single **Host** or a **Cluster**.


## Resource

A **Resource** represents a concrete entity that RMS manages. It:

- Lives on a Host after being provisioned.
- Can already exist on a Host.
- Is described by:
  - An identity (a path or a name).
  - A **kind**.
  - A set of attributes.

**Examples of Resources:**

- A file or a folder.
- A kernel module or a kernel parameter.
- A VM or a container.
- An OS package or a package repository.

> **Important:** A VM or a container can be both a **Resource** and a **Host**:
> - As a **Resource**, it can be provisioned and/or operated on.
> - As a **Host**, it can provide an execution environment for other resources.


## Agent

An **Agent** is the entity that interacts with RMS to request or perform resource management operations. It can be:

- A human.
- An AI agent.
- A script.
- An application.
- Another automated process.


## Intent and Request

An **Intent** describes what an **Agent** wants RMS to do or accomplish — a goal, expressed in terms of an **Operation**, a **Resource**, and a **Target**.


**Examples of intents:**

- Install the package `nginx` on server `o1u`.
- Create the file `./.ssh/config`.
- Check whether the kernel module `overlay` is active.
- Add the `PATH` environment variable to the `.bashrc` file.

A **Request** represents an **Operation** that RMS needs to perform on a **Resource** on a **Target**. It:

- Is an internal representation within RMS.
- Provides RMS with a normalized representation of what needs to be done.
- References a **Resource**, an **Operation**, and a **Target**.
- May itself generate additional **Requests** during processing.

An **Atomic Request** is a **Request** that does not require further decomposition. It is the **unit** RMS actually executes on the **Target**.

**Examples of Requests**:

```json
Request{
    Resource:  {Kind: "package", Name: "nginx"},
    Operation: "install",
    Target:    "o1u",
}

Request{
    Resource:  {Kind: "file", Path: "./.ssh/config"},
    Operation: "create",
    Target:    "localhost",
}

Request{
    Resource:  {Kind: "kernel/module", Name: "overlay"},
    Operation: "is_active",
    Target:    "...",
}
```


### The Process

- An **Intent** may generate one or more **Requests**.
- A **Request** may generate one or more **Requests** and **Atomic Requests**.
- **Atomic Requests** are what RMS executes on the **Target**.

For example, the **Intent** `Install Nginx on server o1u and ensure it is running` might be translated by RMS into several **Requests**:

1. Check whether server `o1u` is accessible.
2. Install the Nginx package.
3. Enable the Nginx service.
4. Start the Nginx service.

The **Request** `Install Nginx package` might itself be translated by RMS into several **Requests**:

1. Check whether the Nginx package is already installed.
2. Install Nginx if it is missing.
3. Verify that the installation succeeded.

Decomposition continues until the initial **Intent** is reduced to only **Atomic Requests**.

## Resource Kinds

The **Kind** of a resource is a central concept and serves several purposes:

- It is used to categorize resources.
- It is used to build a hierarchy.

A **Category** is the top-level kind — the first segment of a kind name. **Every category is itself a kind**.

**Example of categories:**

| name | description |
| -- | -- |
| `file`    | Represents a file |
| `kernel`  | Identifies an object of the Linux kernel |
| `host`    | Represents a host |
| `package` | Identifies an OS package object |

**Examples of kinds:**

| category | kind | description |
| -- | -- | -- |
| `file`    | `file/file`       | Represents a linux regular file |
| `file`    | `file/file/txt`   | Represents a text file |
| `file`    | `file/regular/structured`   | Represents a structured file (e.g. `json`, `yaml`)|
| `file`    | `file/folder`        | Represents a directory |
| `kernel`  | `kernel/module`      | Identifies a Linux kernel module |
| `kernel`  | `kernel/param`       | Identifies a Linux kernel parameter |
| `host`    | `host/vm`            | Represents a VM |
| `host`    | `host/container`     | Represents a container |
| `package` | `package/repository` | Identifies an OS package repository |
| `package` | `package/pkg`        | Identifies an OS package |




### Why the Hierarchy exists


Kinds are hierarchical so that **behavior** can be **defined once and inherited**. An operation declared on a kind is available to that kind and to every kind beneath it.


For example, an operation **declared** by `file` category is **inherited** to every `file` child kind:

| Kind | operation | applies to |
| -- | -- | -- |
| `file`      | <li>**declared**`chmod`, `chown` | a linux file
| `file/file`| <li>**inherited**: `chmod`, `chown` <li>**declared**: `read`| a regular file | 
| `file/folder` | <li>**inherited**: `chmod`, `chown` <li>**declared**: -| a directory | 
| `file/file/txt`| <li>**inherited**: `read`, `chmod`, `chown` `read` <li>**declared**: `replace`, `read`| a text file | 
| `kernel`      | <li>**declared**: - | a linux kernel object
| `kernel/module`| <li>**inherited**: - <li>**declared**: `load`, `unload`| a kernel module | 
| `kernel/param` | <li>**inherited**: - <li>**declared**: `set`, `unset`| a kernel parameter | 
| `package`      | <li>**declared**: `install`, `remove`| a OS package object
| `package/repository`| <li>**inherited**: `install`, `remove` <li>**declared**: - | a package repository | 
| `package/pkg` | <li>**inherited**: `install`, `remove` <li>**declared**: - | an OS package | 

> **note**: This table is illustrative, not exhaustive.

### Rules

- The depth of the hierarchy is not limited.
- The **category** of a kind is the first segment of the kind.
- A **category** IS-A **kind**.
- An **operation** declared by a **kind** is inherited to its **child**
- All **categories** may inherits a set of operations. E.g.: `inspect`, `create`, `delete`


Here's the final cleaned version. Substantive fixes are called out after it.

## Backends

A **Backend** is the **named** implementation of a pair **(kind, operation)**. The same **operation** on the same **kind** can be implemented in **different ways**, and a Backend identifies which one is used.

For example, the kind–operation pair (`package/pkg`, `install`) may have several Backends:

| Kind | Operation | Backend Name | Implementation |
| -- | -- | -- | -- |
| `package/pkg` | `install` | `apt`  | Installs the package using the APT package manager |
| `package/pkg` | `install` | `dnf`  | Installs the package using the DNF package manager |
| `package/pkg` | `install` | `apk`  | Installs the package using Alpine Package Keeper |
| `package/pkg` | `install` | `brew` | Installs the package using Homebrew |

The **operation** stays the same (`install`); only the **Backend** changes the underlying implementation.

### More Examples

The pattern applies to any kind–operation pair:

| Kind | Operation | Backend Name | Implementation |
| -- | -- | -- | -- |
| `kernel/module` | `load` | `modprobe` | Loads the module using `modprobe` |
| `kernel/module` | `load` | `insmod`   | Loads the module using `insmod` |
| `host/container` | `start` | `docker`   | Starts the container using the Docker engine |
| `host/container` | `start` | `podman`   | Starts the container using Podman |
| `file/file`      | `read`  | `fs`   | Reads a file from a filesystem |
| `file/file`      | `read`  | `s3`   | Downloads an object from an S3-compatible bucket |
| `file/file`      | `read`  | `http` | Downloads a file over HTTP/HTTPS |
| `file/file`      | `write` | `fs`   | Writes a file onto a filesystem |
| `file/file`      | `write` | `s3`   | Uploads an object to an S3-compatible bucket |

### Why Backends Exist

Backends separate **what** an operation does from **how** it is done:

- The **Request** says *what* to do — e.g., `install` on `package/pkg`.
- The **Backend** says *how* — e.g., via `apt`, `dnf`, or `brew`.

This lets RMS target different environments without changing the **Intent**, the **Request**, or the **operation** itself.

### Inheritance

Suppose the following Backends:

| Kind | Operation | Backend Name | Implementation | Source |
| -- | -- | -- | -- | -- |
| `file/file` | `read`  | `fs`   | Reads a file from a filesystem | Declared by `file/file` |
| `file/file` | `read`  | `s3`   | Downloads an object from an S3-compatible bucket | Declared by `file/file` |
| `file/file` | `read`  | `http` | Downloads a file over HTTP/HTTPS | Declared by `file/file` |
| `file/file` | `write` | `fs`   | Writes a file onto a filesystem | Declared by `file/file` |
| `file/file` | `write` | `s3`   | Uploads an object to an S3-compatible bucket | Declared by `file/file` |

When defining the other kinds, the situation is:

| Kind | Operation | Backend Name | Implementation | Source |
| -- | -- | -- | -- | -- |
| `file/file`      | `read`  | `fs`   | Reads a file from a filesystem | Declared by `file/file` |
| `file/file`      | `read`  | `s3`   | Downloads an object from an S3-compatible bucket | Declared by `file/file` |
| `file/file`      | `read`  | `http` | Downloads a file over HTTP/HTTPS | Declared by `file/file` |
| `file/file`      | `write` | `fs`   | Writes a file onto a filesystem | Declared by `file/file` |
| `file/file`      | `write` | `s3`   | Uploads an object to an S3-compatible bucket | Declared by `file/file` |
| `file/file/txt`  | `read`  | `fs`   | Reads a file from a filesystem | **Inherited** from `file/file` |
| `file/file/txt`  | `read`  | `s3`   | Downloads an object from an S3-compatible bucket | **Inherited** from `file/file` |
| `file/file/txt`  | `read`  | `http` | Downloads a file over HTTP/HTTPS | **Inherited** from `file/file` |
| `file/file/txt`  | `read`  | `mmap` | Reads a file using memory mapping | Declared by `file/file/txt` |
| `file/file/txt`  | `write` | `fs`   | Writes a file onto a filesystem | **Inherited** from `file/file` |
| `file/file/txt`  | `write` | `s3`   | Uploads an object to an S3-compatible bucket | **Inherited** from `file/file` |

Here, `file/file/txt`:

- **inherits** the `fs`, `s3`, and `http` Backends for `read`, and the `fs` and `s3` Backends for `write`;
- **adds** the `mmap` Backend for `read`.

As a result, the kind–operation pair (`file/file/txt`, `read`) has the following Backends:

- `fs`, `s3`, `http` (inherited);
- `mmap` (declared).

Inheritance flows strictly downward: a child kind inherits from its ancestors but not from its siblings.

### Overriding

Suppose the following Backend:

| Kind | Operation | Backend Name | Implementation | Source |
| -- | -- | -- | -- | -- |
| `file/file` | `read` | `fs` | Reads a file from a filesystem | Declared by `file/file` |

When defining the kind `file/file/txt`, the situation is:

| Kind | Operation | Backend Name | Implementation | Source |
| -- | -- | -- | -- | -- |
| `file/file`     | `read` | `fs` | Reads a file from a filesystem | Declared by `file/file` |
| `file/file/txt` | `read` | `fs` | Reads a file from a filesystem | **Inherited** from `file/file` |

Suppose now `file/file/txt` overrides the implementation of `read` / `fs`:

| Kind | Operation | Backend Name | Implementation | Source |
| -- | -- | -- | -- | -- |
| `file/file`     | `read` | `fs` | Reads a file from a filesystem | Declared by `file/file` |
| `file/file/txt` | `read` | `fs` | Reads a file using memory mapping | **Override** by `file/file/txt` |

- For `file/file/txt` and its descendants, Backend `fs` now uses the memory-mapping implementation.
- The `file/file` implementation remains unchanged on `file/file` itself and on any sibling kind that has not overridden it.

### Rules

- A kind–operation pair may have any number of Backends.
- A child kind inherits the Backends of its parent kind.
- A child kind may declare a new Backend.
- The implementation of an inherited Backend may be overridden.

## Backend implementation 
A **Backend** implementation defines a mechanism to perform an operation on a resource kind. It can be:

- Go code executed by RMS or another component.
- A CLI or a sequence of CLI commands.
- An API request sent to an external system.
- An execution description telling RMS *what* to run and *how*.

An implementation may also combine several of these mechanisms.


## Backend Selection

When an **Agent** expresses the **Intent**:

```
Install the `nginx` package on server `o1u`.
```

RMS first converts this Intent into a **Request** describing:

- The **operation**: `add`
- The **resource**: `package/pkg: nginx`
- The **Target**: `host/vm: o1u`

RMS then attempts to fulfill the Request in three steps:


1. **Select a Backend.** RMS determines which Backend to use for the kind–operation pair (`package/pkg`, `add`).
   - An Agent may explicitly specify which Backend to use; if it does, RMS uses that Backend.
   - If no suitable Backend is available, RMS cannot fulfill the Request.
1. **Attach the implementation.** RMS records a reference to the selected Backend's implementation on the Request, so the Request now identifies *how* it will be carried out.
1. **Execute or delegate.** RMS executes the resolved Request, or delegates it to another component.



### Other Examples

- **Package management — Install a package:**
  - `apt`: Uses `apt` to install the package.
  - `dnf`: Uses `dnf` to install the package.
  - `pacman`: Uses `pacman` to install the package.
- **Kernel module management — Load a module:**
  - `modprobe`: Loads the module using `modprobe`.
  - `insmod`: Loads the module using `insmod`.
- **Kernel module management — Check whether a module is loaded:**
  - `procfs`: Checks `/proc/modules`.
  - `sysfs`: Checks the information exposed through `/sys/module`.
- **File management — Read a file:**
  - `os`: Reads the file using Go's standard `os` package.
  - `shell`: Reads the file by executing a shell command, such as `cat`.
  - `remote`: Reads the file through a remote connection, such as SSH.
- **File management — Create a file:**
  - `os`: Creates the file using Go's standard `os` package.
  - `shell`: Creates the file using shell commands.
  - `remote`: Creates the file on a remote Host through SSH.
- **Service management — Start a service:**
  - `systemd`: Starts the service using `systemctl`.
  - `openrc`: Starts the service using `rc-service`.
  - `sysvinit`: Starts the service using the corresponding init script.
- **User management — Create a user:**
  - `useradd`: Creates the user using the `useradd` command.
  - `adduser`: Creates the user using the `adduser` command.
  - `api`: Creates the user through an available operating-system or platform API.

The operation defines **what** RMS is asked to do, while the Backend determines **how** RMS performs an operation




### Request Execution Model


 The implementation is executed in one of two ways:
 - **No delegation** — RMS knows how to execute it derectly.
 - **Delegation**    — RMS needs to delegate to another component.


**Examples:**

- The Backend reads a file directly using Go's `os` package → **Backend executes**.
- The Backend returns `cat /etc/hostname` → **RMS executes**.
- The Backend returns an execution description for running the operation on a remote Host over SSH → **RMS executes**.

**Key idea:** The question is always **who executes the implementation** 
- RMS, to which the Backend delegates it. 
- the Backend itself
- another component


### Example of implementtion

Consider the kind-ope pair (`file/file`,`read`). here are different possible implementations

**1. GO code**

A simple go instruction

```go
func ReadFile(path string) ([]byte, error) {
    return os.ReadFile(path)
}
```

A more complex code with output

```go
func read(r driver.Resource) (backend.Output, error) {
    data, err := os.ReadFile(r.Path)
    if err != nil {
        return backend.Output{}, err
    }

    return backend.Output{Text: string(data)}, nil
}
```

The process:

- RMS invokes the Backend's `read` implementation.
- A component reads the file directly using `Go`.
- The component returns the result to RMS through `backend.Output`.

The Backend **executes** the operation itself directly and returns the result to RMS as `backend.Output`.


**2. shell cli**

A simple shell instruction

```go
func ReadFile(path string) string {
    return fmt.Sprintf("cat %s", path)
}
```

The process:

- RMS invokes the Backend to obtain the command.
- The Backend returns the command.
- RMS executes it in the appropriate execution context.

**3. execution description**

A description of what to do
```go
Execution{
    Command: "cat",
    Args:    []string{"/etc/hostname"},
    Target:  "server01",
    Method:  "ssh",
}
```

Process:

- RMS invokes the Backend to obtain the execution description.
- The Backend specifies the command, arguments, target, and execution method.
- RMS interprets the description, establishes the SSH connection, and executes the command on the remote Host.

**Note:** `backend.Output` introduces a useful separation: the Backend performs the implementation and returns its result through a common output structure, independently of the mechanism it uses internally.

These examples illustrate three possible approaches:

- The Backend **executes** the Operation.
- The Backend **delegates** operation to RMS by providing a command for RMS to execute (or delegate).
- The Backend **delegates** operation to RMS by providing a structured execution description for RMS to interpret and execute (or delegate).


# Operation

An **Operation:** 
- Represents an **atomic** behavior that RMS can invoke or evaluate on a Resource kind.
- Defines what can be done with, determined about, or evaluated on a Resource.
- Can modify a Resource.
- Can retrieve information about a Resource.
- Can evaluate a condition or validate a Resource.
- Describes a reusable behavior.

> **note**: A Resource defines the Operations it supports or allows to be performed on it.

## Categories of Operations

Operations can be categorized as follows:

1. **Mutating:** Install, Start, Delete.
2. **Observational:** Read, GetState, GetStatus.
3. **Evaluative:** IsValid, IsInstalled, Exists.

These categories are descriptive and do not necessarily imply separate types or implementations.

**Examples of Operations:** (associate to `kind`)

- **Package:**
  - Install.
  - Remove.
  - Upgrade.
  - Check whether the package is installed.

- **File:**
  - Create.
  - Read.
  - Write.
  - Delete.
  - Check whether the file exists.

- **Kernel/module:**
  - Load.
  - Unload.
  - Check whether the module is loaded.

- **Service:**
  - Start.
  - Stop.
  - Restart.
  - Check its status.


**Operation Processing:**

The processing flow is:

1. **Agent:** Expresses an Intent describing what it wants RMS to accomplish.
2. **RMS:** Converts the Intent into one or more Requests, associating each Operation with the relevant Resource.
3. **RMS:** Checks whether each requested Operation is supported by its Resource.
4. **RMS:** Selects a suitable Backend to perform each Operation.


### Rules

- all category should support **common operations**



# The big picture

1. An Agent's invokes RMS passing it its **intent**.
1. RMS receives the Agent's Intent.
1. RMS translates the intent into one or more requests.
1. A Request can generate additional requests during processing.
1. This process eventually produces atomic requests.
1. RMS executes or delegates each atomic request to perfom the intent


# Execution

**Execution** is the process through which RMS performs Atomic Requests.

An Atomic Request is executed by:
- Performing the specified Operation.
- On the specified Resource.
- Within an execution context.
- Through the selected Backend.

### Target and Execution Context

It is important to distinguish two concepts:

- **Target:** Where RMS intends to manage resources. It can be a Host or a Cluster.
- **Execution Context:** Where the **Backend** implementation is executed.

In the common case, the execution context is a Host:

- For a local operation, it is the local machine running RMS.
- For a remote operation, it is the remote Host.
- For a Cluster Target, execution may take place on one or more Hosts belonging to that Cluster.

However, execution is not necessarily limited to a Host. For example:

- An Operation might be performed through a remote API.
- An Operation might be executed by a container runtime or another external system.
- A Backend might delegate execution to another service.

### Examples

in the following example RMS runs on `localhost`.

**1. Remote file management through SSH**

```go
Request{
    Resource:  {Kind: "file/regular", Path: "/etc/hostname"},
    Operation: "read",
    Target:    "o1u", // A remote VM
}
```

- **Backend:** `ssh`.
- **Execution Context:** `localhost`, where RMS runs.

**Execution lifecycle:**

1. RMS executes the SSH client locally.
2. The SSH client connects to the remote Host `o1u`.
3. The **file-reading** command is executed remotely on `o1u`.
4. The result is returned to RMS.

**Notes**:
- The SSH client runs locally. 
- The execution context is localhost, because the SSH client runs there. 
- The command itself executes on the remote Host. 
- The execution context and operation destination are not necessarily the same.


**2. Cluster management through an API**

```go
Request{
    Resource:  {Kind: "k8s/config", Path: "..."},
    Operation: "create",
    Target:    "production", // A Cluster of Hosts
}
```

- **Backend:** Kubernetes API.
- **Execution Context:** `localhost`, where RMS runs.

**Execution lifecycle:**
1. RMS sends the API request locally through its Kubernetes client.
1. The Kubernetes API server receives and processes the request.
1. The Kubernetes control plane coordinates the creation of the resource in the cluster.


**Notes**:
- The Kubernetes client runs locally
- while the API server processes the request. 
- The control plane does not necessarily perform the actual work of creating the resource; 
- The control plane coordinates that work across the cluster.


**3. Container management through Docker**

```go
Request{
    Resource:  {Kind: "host/container", Name: "cnginx"},
    Operation: "restart",
    Target:    "docker-host01", // A Host running a Docker daemon
}
```

- **Backend:** Docker API.
- **Execution Context:** The remote Host `docker-host01`.

**Execution lifecycle:**

1. RMS communicates with the Docker daemon on `docker-host01` through the Docker API.
2. RMS sends a request to restart the container `cnginx`.
3. The Docker daemon performs the restart on the target container.


**Notes**:
- `docker-host01` is the Host running the Docker daemon. 
- It can be a physical machine, a VM, or a container, depending on the deployment. 
- If the Docker daemon runs locally, the execution context would instead be localhost.


## Execution Model

A Backend can implement an Operation using two different execution models:

### Model 1: Backend Executes its Implementation

In this model, the Backend is responsible for executing the implementation of the Operation.

RMS invokes the Backend, and the Backend performs the requested Operation using its own implementation.

**Example: Read a local file using Go**

The Backend implements the `read` Operation using Go's standard `os` package:

```go
func read(r driver.Resource) (backend.Output, error) {
    data, err := os.ReadFile(r.Path)
    if err != nil {
        return backend.Output{}, err
    }

    return backend.Output{Text: string(data)}, nil
}
```

**Execution lifecycle:**

1. RMS invokes the Backend's `read` implementation.
2. The Backend reads the file using `os.ReadFile`.
3. The Backend returns the result to RMS through `backend.Output`.

In this example:

- **Backend:** Go file-reading implementation.
- **Execution Context:** The Host where the Go implementation runs (in this case, `localhost`).
- **Operation Execution Location:** The Host where the file exists (also `localhost` in this example).

The Backend performs the Operation directly and returns its result to RMS.

### Model 2: RMS Executes an Implementation Provided by the Backend

In this model, the Backend provides an implementation of the Operation, but does not execute it directly.

Instead, the Backend returns a command, a sequence of commands, or an execution description that RMS is responsible for executing.

**Example 1: Read a local file using a shell command**

The Backend generates a shell command:

```go
func ReadFile(path string) string {
    return fmt.Sprintf("cat %s", path)
}
```

**Execution lifecycle:**

1. RMS invokes the Backend to obtain the implementation.
2. The Backend returns the command `cat /etc/hostname`.
3. RMS executes the command in the appropriate execution context.
4. RMS captures the command's output and makes it available as the Operation result.

In this example:

- **Backend:** Shell command generator.
- **Execution Context:** The Host where RMS executes the shell command (`localhost`).
- **Operation Execution Location:** `localhost`.

**Example 2: Read a remote file through SSH**

The Backend provides an execution description:

```go
Execution{
    Command: "cat",
    Args:    []string{"/etc/hostname"},
    Target:  "server01",
    Method:  "ssh",
}
```

**Execution lifecycle:**

1. RMS invokes the Backend to obtain the execution description.
2. The Backend returns the command, arguments, target, and execution method.
3. RMS interprets the description and establishes an SSH connection to `server01`.
4. RMS executes the command on the remote Host.
5. RMS retrieves the command's output.

In this example:

- **Backend:** SSH execution-description provider.
- **Execution Context:** `localhost`, where RMS executes the SSH client.
- **Operation Execution Location:** Remote Host `server01`.

The Backend provides the implementation, while RMS is responsible for executing it.

### Summary

The two models differ in who executes the implementation:

| Aspect | Model 1 | Model 2 |
|---|---|---|
| **Backend** responsibility | Implements and executes the Operation | Provides the implementation |
| **RMS** responsibility | Invokes the Backend and receives the result | Obtains and executes the implementation |
| Example | <li>Go code: `os.ReadFile` <li>API clients <li>library calls <li>other mechanisms executed directly by the Backend.| <li>Shell command <li>SSH execution description <li>Commands, scripts <li>execution plans <li>API requests <li>structured execution descriptions <li>other instructions provided by the Backend for RMS to execute.|
| Result handling | Backend returns the result | RMS captures and returns the result |

In both models, the Backend defines **how the Operation is implemented**. The difference is whether the Backend executes that implementation itself or provides it for RMS to execute.


I'd incorporate both the comparison table and the Transport Composition examples into the section. I'd also preserve the important architectural principle about keeping Backend independent of Transport.

# Transport

A **Transport** defines how RMS reaches an execution environment and delivers or executes an Operation's implementation within that environment.

Transport is responsible for providing the communication and execution path between RMS and the environment where the implementation must run.

Examples of Transports include:

- **Local:** Executes an implementation on the local Host.
- **SSH:** Reaches a remote Host through SSH.
- **Docker:** Reaches and executes an implementation inside a container.
- **API:** Communicates with an external system through an API.

## Transport and Backend

Transport and Backend have distinct responsibilities:

- **Backend:** Defines how an Operation is implemented.
- **Transport:** Defines how RMS reaches the execution environment and delivers or executes that implementation there.

For example, a `shell` Backend generates a shell command, while a Transport determines where and how that command is executed.

This separation is particularly valuable: a `shell` Backend doesn't need to know whether the command runs locally, over SSH, or inside a remote Docker container.

## Transport Composition

Multiple Transports can be composed to reach an execution environment.

For example:

| Execution Environment      | Transport      |
| -------------------------- | -------------- |
| Local Host                 | `local`        |
| Remote Host                | `ssh`          |
| Local container            | `docker`       |
| Container on a remote Host | `ssh + docker` |

- Each Transport handles one step in reaching the final execution environment.
- Transport composition allows RMS to support different execution environments without requiring every Backend to implement its own connectivity and execution mechanisms.

Transport composition allows RMS to combine different mechanisms to reach the final execution environment.

Examples:

**1. Local execution**

```
RMS → Local → Execution Environment
```

**2. Remote Host**

```
RMS → SSH → Remote Host
```

**3. Local container**

```
RMS → Docker → Container
```

**4. Container on a remote Host**

```
RMS → SSH → Remote Host → Docker → Container
```

Each Transport handles one step in reaching the final execution environment.

Transport composition allows RMS to support different execution environments without requiring every Backend to implement its own connectivity and execution mechanisms.

It means you can potentially reuse the same Backend across many execution environments without coupling its implementation to SSH, Docker, or other connectivity mechanisms.




# Atomic Request Lifecycle

The lifecycle of an **Atomic Request**, from the moment RMS receives it until execution is completed and the result is returned, consists of the following steps:

1. **Request validation:** Check the Request and its Resource.
2. **Operation validation:** Check whether the Resource supports the requested Operation.
3. **Backend selection:** Select a suitable Backend.
4. **Execution:** Execute the Operation according to the Backend's execution model.
5. **Result handling:** Collect and return the result.

# Backend Selection Lifecycle

Backend Selection is the process through which RMS identifies and selects a suitable Backend to execute an Operation on a Resource.

It involves the following steps:

1. **Backend discovery:** Identify the Backends available to RMS.
2. **Backend matching:** Determine which Backends can implement the requested Operation on the specified Resource.
3. **Backend selection:** Select the most suitable Backend among the available candidates.
4. **Backend availability:** Handle situations where no suitable Backend is available.

# Execution Results Lifecycle

Execution Results describe the outcome of an Atomic Request after its execution.

RMS is responsible for collecting and handling the results returned by Backends.

This involves:

1. **Result collection:** Collect the result produced by the Backend or the execution mechanism.
2. **Result representation:** Represent the result using a common structure, such as `backend.Output`.
3. **Error handling:** Handle errors encountered during execution.
4. **Result delivery:** Return the execution result to the component or process that initiated the Request.

# Transport Lifecycle

The Transport Lifecycle describes how RMS establishes the execution path required to reach an execution environment and deliver or execute an Operation's implementation.

It involves the following steps:

1. **Transport resolution:** Identify the Transport or combination of Transports required to reach the execution environment.
2. **Transport composition:** Combine multiple Transports when necessary to reach the final execution environment.
3. **Connection establishment:** Establish the required connections between RMS and the execution environment.
4. **Implementation delivery:** Make the Operation's implementation available within the execution environment.
5. **Execution support:** Provide the mechanisms required to execute the implementation in the appropriate execution context.


# Request Processing Model

RMS processes an Agent's Intent by progressively translating it into Requests and, ultimately, Atomic Requests.

This process involves three stages:

1. **Intent Processing:** Translate an Agent's Intent into one or more Requests.
2. **Request Processing:** Process a Request, potentially generating additional Requests.
3. **Atomic Request Generation:** Translate a Request into one or more Atomic Requests, which represent the executable units of work in RMS.

A Request can generate additional Requests during processing. This allows RMS to progressively decompose higher-level Requests into more specific Requests until they can be translated into Atomic Requests.

An Atomic Request represents the smallest executable unit of work in RMS.




# Go Module and Package Structure

RMS will initially be developed as a **single Go module** named `github.com/abtransitionit/go-rms`, organized into multiple packages with clearly defined responsibilities.

## Initial Structure

```text
rms/
├── go.mod
├── go.sum
├── core/
│   └── registry/
│       └── registry.go
└── internal/
    └── resource/
        └── registry/
            └── registry.go
```

## Package Organization

### `core/`

Contains public, reusable packages that can be imported by other Go modules.

- **`core/registry`:** Provides a generic registry implementation, independent of specific RMS domains.

### `internal/`

Contains implementation-specific packages that are restricted to RMS and its permitted internal importers.

- **`internal/resource/registry`:** Provides a resource-specific registry built on top of the generic registry.


## Design Principles

- Start with a single Go module.
- Organize functionality into packages with clear responsibilities.
- Place reusable public packages under `core/`.
- Place RMS-specific implementation packages under `internal/`.
- Keep dependencies flowing from domain-specific packages toward generic packages.

This structure can evolve as RMS grows, without introducing multiple Go modules prematurely.

# Development Roadmap

RMS will be developed through a sequence of **Proofs of Concept (POCs)**. The objective is to **progressively** build a working RMS while keeping the architecture simple, coherent, and adaptable.




# Operations a Resource Support

Our terminology establishes that a Resource defines the Operations it supports.

Let's consider a simple example:

A `file` Resource could support:

- `Create`
- `Read`
- `Write`
- `Delete`
- `Inspect`
- `Exists`

A `package` Resource could support:

- `Install`
- `Upgrade`
- `Delete`
- `Inspect`
- `Exists`

## Proposed design

I suggest that **Operation remains independent of Resource**.

The Resource should declare its supported Operations. Operation itself should not contain a Resource reference or a list of supported Resource kinds.

Conceptually:

```
type Resource struct {
    // Resource fields...
    operations []operation.Operation
}
```

However, before defining the Go structure, there's one important design decision:

**Should a Resource instance declare its supported Operations, or should the Resource kind define them?**

For example, should every `file` Resource share the same supported Operations, or could two file Resources support different Operations?