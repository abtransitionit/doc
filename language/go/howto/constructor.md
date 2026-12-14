[//]: #(home)
[home domain]: ../../README.md
[home doc]:    ../../../README.md
[home topic]:  ../whatis/ep.md

[↖ Go][home topic] · [↖ Language][home domain] · [↖ Doc][home doc]

[//]: #(doc)
[topic whatis]: ../whatis/context.md

<div align="center">

# Langage Go — Howto - Constructor

[↑ Whatis][topic whatis]

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>

# Define an object
```go
type Resource struct {
	kind string
	path string
	config map[string]any
}
```

# Define constructor

**Constructor v1**
```go
// WithConfig returns a copy of the instance (Resource) with the given config
func (r Resource) WithConfig(cfg map[string]any) Resource {
	r.config = cfg  // update the config of the copy
	return r        // return the adress of the copy
}
```
Meaning:
- `r Resource` : The instance Resource is passed by value - a copy of the instance

Usage:

```go
r1 := Resource{}         // create one instance
r2 := r1.WithConfig(cfg) // r1 is still empty; r2 has the config
```

What happens:
- the instance is n ot mutated => immutable

**Constructor v2**

```go
// SetConfig returns the original instance with the given config
func (r *Resource) SetConfig(cfg map[string]any) {
	r.config = cfg // update the config of the original
}
```

Meaning:
- `r *Resource` : The instance Resource is passed by address - a pointer to the instance

Usage:

```go
r1 := &Resource{}        // create one instance
r2 := r1.SetConfig(cfg) // updated the instance
```

What happens:
- the instance is mutated => not immutable


# Define methods

**To validate**

```go
func (r Resource) Validate() error {
	// check
	if r.kind == "" {
		return ErrEmptyKind
	}
	// check
	if r.path == "" {
		return ErrEmptyPath
	}
	return nil
}
```
**To init config**

```go
func (r *Resource) SetConfig(key string, val any) {
	if r.config == nil {
		r.config = make(map[string]any)
	}
	r.config[key] = val
}
```

# Create an instance


```go
res := New("file", "/var/log/app.log")
if err := res.Validate(); err != nil {
	log.Fatal(err) or return err
}
```

# Initialize the config

**method**

```go
config = map[string]any{
	"region": "eu-west-1",
	"retries": 3,
}
res.SetConfig(config)
```


# If a Resource (instance) should never exists in an invalid state

**define a constructor like this**

```go
func New(kind, path string) (Resource, error) {
	// define a Resource
	r := Resource{
		kind:   kind,
		path:   path,
		config: make(map[string]any), // prevents nil-map panics later
	}
	// validate it
	if err := r.Validate(); err != nil {
		// if it is not valid
		return Resource{}, err
	}
	// on success
	return r, nil
}
```

**use it** 

```go
res, err := New("http", "https://example.com/api")
if err != nil {
	return err
}
```