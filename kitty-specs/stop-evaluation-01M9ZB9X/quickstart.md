# Quickstart: Stop an evaluation in progress

```go
ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
defer cancel()

next, errFn := set.IteratorContext(ctx)
for t, ok := next(); ok; t, ok = next() {
	render(t)
}
if err := errFn(); err != nil {
	return err // superseded or timed out: discard the partial result
}

days, err := set.BetweenContext(ctx, from, to, true)
if err != nil {
	return err // days is not a complete answer
}
```

Verify the mission:

```bash
go test -run 'Context' ./...
go test -race -run 'Context' ./...
go test -run '^$' -bench 'Context|Iterator' -count=10 ./... | tee new.txt   # compare with benchstat
go run ./docs/repro/17-cancellation
```
