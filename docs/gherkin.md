# Gherkin tests

Gherkin describes expected behavior in plain language. The `.feature` file uses:

- **Given**: the starting situation
- **When**: the action
- **Then**: the expected result

The example in [`../features/todos.feature`](../features/todos.feature) creates a todo and checks the response. Its Go step definitions are in `test/gherkin_test.go`.

Run this example with:

```sh
go test ./test -run TestGherkinFeatures -v
```

You can also run it along with all Go tests using `go test ./...`.
