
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

**RMS (Resource Management System)**, also referred to as *the system to build*, is a software project developed in Go.

Its purpose is to:

- **Provision resources** on target environments.
- **Operate resources** on target environments.

# System Architecture

RMS consists of two subsystems:

1. **Declarative System:**
   - Defines the desired state of resources.
   - Provisions and operates resources to reach and maintain the desired state.

2. **Imperative System:**
   - Executes operations on resources through explicit instructions.
   - Manages resources through an imperative approach.

The objective is to progressively **unify both subsystems into a single, coherent system**.

# Declarative System

**Example:**

- **Desired state:** A target server must have Nginx installed and running.
- **Provisioning:**
  - RMS checks the target server.
  - RMS installs Nginx if it is missing.
  - RMS ensures Nginx is running.

The declarative system:
- Describes *what the resource should look like*.
- Determines and performs the actions required to reach and maintain that state.

# Imperative System

**Example:**

- **Resource:** A target server.
- **Operation:**
  - RMS connects to the target server.
  - RMS provisions the Nginx package.
  - RMS executes the command to restart Nginx.

The imperative system:
- Operates on resources through explicit instructions.
- Executes the requested operations in a defined sequence.

# Terminology and Concepts

## Target

RMS uses the following concepts to describe where resources are managed (i.e. provisioned and/or operated).

### Host

A **Host** represents an execution environment. It can be:

- The local machine (localhost).
- A Virtual Machine (VM).
- A Container.

### Cluster

A **Cluster** is a collection of Hosts.

### Target

A **Target** represents the destination on which RMS operates. It can be:

- A single Host.
- A Cluster (a collection of Hosts).

## Resource

A **Resource** represents a concrete entity that RMS can provision and/or operate on.

A Resource:

- Can be provisioned on a Host.
- Can already exist on a Host.
- Can be the target of an operation.
- Is described by:
  - An identity (a path and a name).
  - A kind.
  - A Host or context in which it exists or is expected to exist.


Examples of Resources:

- A file or a folder.
- A kernel module or a kernel parameter.
- A VM or a container.
- A package.

> **Important:** A VM or a container can be both a Resource and a Host:
> - As a Resource, it can be provisioned and/or operated on.
> - As a Host, it can provide an execution environment for other resources.


## Agent

An **Agent** is an entity that interacts with RMS to request or perform resource management operations.

An Agent can be:

- A Human.
- An AI agent.
- A Script.
- An Application or another software system.
- Another automated process.

## Intent

An **Intent** describes what an Agent wants RMS to accomplish (i.e. what the Agent wants RMS to do).

An Intent can be expressed as:
- A string.
- A structured object (e.g. a Go struct).

Examples of Intents:
- Install the package `nginx` on server `o1u`.
- Create the file `./.ssh/config`.
- Check whether the kernel module `overlay` is active.
- Add the `PATH` environment variable to the `.bashrc` file.

### Intent Processing

An Intent can generate one or more Requests.

For example, the Intent: `Install Nginx on server o1u and ensure its service is running`.

Might be translated by RMS into several Requests:

1. `Check server o1u is accessible`
1. `Install Nginx package`
1. `Enable the Nginx service`.
1. `Start the Nginx service`.

### Intent Processing

An Intent can generate one or more Requests.

For example, even a simple Intent such as `Install Nginx on server o1u`.

Might require RMS to generate several Requests:

1. `Check whether server o1u is accessible`.
2. `Install the Nginx package`.
3. `Enable the Nginx service`.
4. `Start the Nginx service`.

The Agent expresses a single Intent, while RMS determines the Requests required to fulfill it.

## Request

A **Request** represents an operation that RMS needs to perform.

A Request:
- Is an internal representation of an operation within RMS.
- Provides RMS with a normalized representation of what needs to be done.
- Is represented as a structured Go object.
- References a Resource, an Operation, and a Target.

Examples of Requests:

```go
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

> **Note:** The Go structures and fields shown in these examples are illustrative only. They do not represent the final data structures or interfaces that will be used in RMS.


### Request Processing
A Request may itself generate additional Requests during processing.

For example, processing the Request `Install Nginx` might require RMS to:

1. Check whether the Nginx package is already installed.
2. Install Nginx if it is missing.
3. Verify that the installation succeeded.

Each of these additional steps can be represented by its own Request.



### Atomic request
An **Atomic Request** 
- Is the smallest executable unit of work in RMS. 
- Does not require further decomposition.
- Represents an Operation to be performed on a Resource, on a Target, through a Backend.
- Establishes the boundary between request processing and actual execution.




## Backend

### The idea

The same operation on the same kind of resource can be performed in **different ways**.

### The definition

A **Backend** 
- is a named implementation of an operation on a resource. 
- defines the mechanism used to perform the operation, without changing what the operation is.
- is not necessarily a single command or executable. 
- Its implementation can use 
  - operating-system commands
  - `Go` libraries
  - APIs
  - other mechanisms.

Therefore, multiple Backends can implement the same operation on the same kind of resource, each using a different mechanism (i.e. implementation).

The key distinction is:

- **Operation:** Defines **What** RMS is asked to do.
- **Backend:** Defines **How** RMS performs that operation.




**Example:**

An Agent might express the following Intent:

```go
Install the `nginx` package on server `o1u`.
```

RMS converts this Intent into a Request describing 
- the operation (`install`)
- the resource (`package: nginx`)
- the Target (`o1u`).

To fulfill this Request, RMS needs to (automatically) select an appropriate **Backend** that is an implementation of `install` for the resource `package: nginx`. That selection is based on:
- the resource
- the operation
- the target
- available backend

In that example, depending on the target environment, different Backends could implement the requested operation:

- An `apt`-based Backend.
- A `dnf`-based Backend.

Both Backends implement the same operation (i.e `install a package`) but use different package managers to perform it.


**Other Examples:**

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

### Backend selection

- By default, RMS selects automatically the appropriate Backend, based on 
  - the Request
  - the target
  - the available Backends.
- When necessary, an Agent can explicitly specify which Backend to use.
- If no suitable Backend is available, RMS cannot fulfill the Request.

The operation defines **what** RMS is asked to do, while the Backend determines **how** RMS performs an operation


### Notes

A Backend provides an implementation of an operation. Depending on the Backend, this implementation can consist of:

- Go code executed by RMS.
- A shell command or a sequence of commands executed by RMS or on a remote Host.
- An API request sent to an external system.
- A combination of different mechanisms.

> **note**: depending on the execution model, either the Backend or RMS executes that implementation.



### Execution Model

A Backend **defines how an operation is implemented** on a resource — but it does **not always execute that implementation itself**.

 The implementation is executed in one of two ways:
 - **No delegation** — the Backend executes it derectly.
 - **Delegation** — the Backend delegates execution to RMS, which runs it.

In the second case, the Backend returns one of the following instead of executing:

- A single command to run.
- A sequence of commands to run.
- An execution description telling RMS *what* to run and *how*.

**Examples:**

- The Backend reads a file directly using Go's `os` package → **Backend executes**.
- The Backend returns `cat /etc/hostname` → **RMS executes**.
- The Backend returns an execution description for running the operation on a remote Host over SSH → **RMS executes**.

**Key idea:** The question is always **who executes the implementation** 
- the Backend itself
- RMS, to which the Backend delegates it. 

Either way, the Backend still **defines how the operation is implemented**.


### Example of Backends


Consider the Operation `read` on a resource `file/regular`. Different Backends can implement this Operation in different ways.

**1. Backend that executes the Operation directly**

The Backend implements the `read` Operation using Go's standard `os` package.

```go
func ReadFile(path string) ([]byte, error) {
    return os.ReadFile(path)
}
```

Another possible implementation:

```go
func read(r driver.Resource) (backend.Output, error) {
    data, err := os.ReadFile(r.Path)
    if err != nil {
        return backend.Output{}, err
    }

    return backend.Output{Text: string(data)}, nil
}
```

In this case:

- RMS invokes the Backend's `read` implementation.
- The Backend reads the file directly using Go.
- The Backend returns the result to RMS through `backend.Output`.

The Backend **executes** the operation itself directly and returns the result to RMS as `backend.Output`.


**2. Backend that delegates by providing a command**

The Backend generates a shell command and **delegates execution** to RMS.

```go
func ReadFile(path string) string {
    return fmt.Sprintf("cat %s", path)
}
```

In this case:

- RMS invokes the Backend to obtain the command.
- The Backend returns the command.
- RMS executes it in the appropriate execution context.

**3. Backend that delegates by providing an execution description**

The Backend gives RMS an execution description specifying how to perform the Operation on a remote Host.

```go
Execution{
    Command: "cat",
    Args:    []string{"/etc/hostname"},
    Target:  "server01",
    Method:  "ssh",
}
```

In this case:

- RMS invokes the Backend to obtain the execution description.
- The Backend specifies the command, arguments, target, and execution method.
- RMS interprets the description, establishes the SSH connection, and executes the command on the remote Host.

**Note:** `backend.Output` introduces a useful separation: the Backend performs the implementation and returns its result through a common output structure, independently of the mechanism it uses internally.

These examples illustrate three possible approaches:

- The Backend **executes** the Operation.
- The Backend **delegates** operation to RMS by providing a command for RMS to execute (or delegate).
- The Backend **delegates** operation to RMS by providing a structured execution description for RMS to interpret and execute (or delegate).


The Go structures and functions shown above are illustrative only. They do not represent the final interfaces or data structures that will be used in RMS.

### Todo ⚠️

- Can be implemented by one or more Backends, each defining a different mechanism for performing it.
- Can require parameters.
- Is implemented by one or more Backends.

# Operation

- An **Operation** represents a type of behavior that RMS can invoke or evaluate on a Resource.
- A Resource defines the Operations it supports or allows to be performed on it.

## Categories of Operations

An Operation:

- Defines what can be done with, determined about, or evaluated on a Resource.
- Can modify a Resource.
- Can retrieve information about a Resource.
- Can evaluate a condition or validate a Resource.
- Describes a reusable behavior.
- When associated with a specific Resource, represents the behavior requested for that Resource. This association is represented by a Request.

Operations can be categorized as follows:

1. **Mutating:** Install, Start, Delete.
2. **Observational:** Read, GetState, GetStatus.
3. **Evaluative:** IsValid, IsInstalled, Exists.

These categories are descriptive and do not necessarily imply separate types or implementations.

**Examples of Operations:**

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

- **Kernel module:**
  - Load.
  - Unload.
  - Check whether the module is loaded.

- **Service:**
  - Start.
  - Stop.
  - Restart.
  - Check its status.

The Operation defines **what** is requested, while the Backend defines **how** it is performed.

**Operation Processing:**

The processing flow is:

1. **Agent:** Expresses an Intent describing what it wants RMS to accomplish.
2. **RMS:** Converts the Intent into one or more Requests, associating each Operation with the relevant Resource.
3. **RMS:** Checks whether each requested Operation is supported by its Resource.
4. **RMS:** Selects a suitable Backend to perform each Operation.



# Kind

A `Kind` 
- identifies a type of Resource 
- defines the Operations supported by that type.

Kinds form a hierarchy using path-like names:
- The Category first segment of Kind; and IS-A kind.
- A Kind can define Operations it own.
- A Kind cannot redeclare an inherited Operation **identifier**.

## Kind vs. Operation

- all Category support **common operations**

## Example of kind

| Name | resourceit identifies | 
| -- | -- |
| `file`              | a file     |
| `file/regular`      | a txt file |
| `file/regular/structure`      | a file json, yaml, toml, |
| `kernel` | the resource in the kernel Category |
| `kernel/module` | a kernel module |
| `kernel/param` | a kernel parameter |


# Terminology

- **Category** 
    - is the first segment of Kind
    - it is also a Kind that has no parents
- **Kind** represents the full (kind) hierarchy of a Resource


# The big picture

1. RMS receives an Agent's Intent.
1. RMS translates the Intent into one or more Requests.
1. A Request can generate additional Requests during processing.
1. This process eventually produces Atomic Requests.
1. RMS executes each Atomic Request by performing the specified Operation on the Resource, on the Target, using the selected Backend.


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