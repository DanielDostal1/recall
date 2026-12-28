# Go notes: values and references

## Slices and backing arrays

An array holds a fixed number of values. A slice describes a window into an array: a reference to its first element,
a length, and a capacity. Assigning a slice copies the window, not the array.

```go
letters := []string{"a", "b", "c"}
pair := letters[1:3]
pair[1] = "z"
```

`pair` starts at index 1 of `letters`. The end index is excluded. Its index 1 is index 2 of `letters`, so the last
letter becomes `"z"`. Use `copy` into a separate allocation if your changes should be independent.

## Length and capacity

Length counts visible elements. Capacity measures how far a slice can extend from its start. Appending within capacity
can overwrite values visible to other slices. If more space is needed, `append` allocates a new array and copies the
values. Always keep its return value.

## Pointers

Function parameters are passed by value. Passing a pointer copies an address, so the function can assign through
`*p` to change the value at that address. Reassigning `p` only changes the local copy of the pointer.

## Interfaces

A type implements an interface by having the required methods. A small interface lets the consumer describe what it
needs rather than naming a concrete implementation. For example, `io.Reader` only needs `Read`.

## Errors

An error is a value. Return it to the caller with useful context, or handle it where the program can recover.
`fmt.Errorf("open config: %w", err)` keeps the original cause available to `errors.Is` and `errors.As`.

Further reading: [Go slices: usage and internals](https://go.dev/blog/slices-intro) and
[A Tour of Go](https://go.dev/tour/).
