# Load testing with k6

The k6 scenario in [`loadtest/todos.js`](../loadtest/todos.js) exercises the
TODO CRUD endpoints. Each iteration creates a task, retrieves it, lists tasks,
updates it, and deletes it, so it does not leave test tasks behind.

Start the API in one terminal:

```powershell
go run .
```

In another terminal, run k6 from the repository root:

```powershell
k6 run loadtest/todos.js
```

The default workload uses 10 virtual users for 1 minute against
`http://localhost:8080`. Override the target and workload with environment
variables:

```powershell
$env:BASE_URL = "http://localhost:8080"
$env:VUS = "25"
$env:DURATION = "2m"
k6 run loadtest/todos.js
```

The run fails its thresholds if more than 1% of HTTP requests fail or the
95th-percentile HTTP request duration reaches 500 ms. Run against a dedicated
test instance; the scenario creates and deletes its own tasks but its list
requests also read any tasks already present.
