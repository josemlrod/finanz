# Weekly summary API

The Go server uses fictional transactions and a $500 weekly budget. It runs
without Plaid, Clerk, or Convex credentials.

From `server/`, run `go run .`. In another terminal, try:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/v1/week
```

## How the week works

`GET /v1/week` uses New York time, `America/New_York`. Each week starts at
00:00 on Monday. A purchase at 23:59 on Sunday belongs to the closing week.
A purchase one minute later belongs to the new week. Sunday has one day left
because the allowance includes today.

`filterTransactions` checks each transaction's `Date` against those boundaries.
It skips pending entries, then keeps purchases and refunds.

| Transaction | Effect on weekly spending |
| --- | --- |
| Posted purchase | Add its positive amount in cents. |
| Posted refund | Add its negative amount in the week of the refund. |
| Transfer | Skip it. Moving money between accounts doesn't consume the budget. |
| Credit card payment | Skip it. The original purchases already count. |
| Pending purchase | Skip it until it posts. If both versions appear, only the posted one counts. |
| Unknown category | Skip it until we define how it counts. |

The filter assumes one posted entry per transaction. It doesn't deduplicate
multiple posted entries by ID.

`calculateSpending` sums the signed cents. `calculateAllowance` subtracts that
total from the budget and divides the balance by the days left. A negative
balance shows how far over budget you are. The daily allowance stays at zero
when you're over budget or have no days left.

The sample purchases and refund add up to `20000 + 15000 - 3400 = 31600`
cents. That leaves `18400` cents. On Thursday, four days remain, so the
allowance is `4600` cents. The sample dates move with the week, and the
endpoint includes the full week's sample entries even early in the week.
`last_synced_at` is a fixed example timestamp.

## Go learning notes

### 1.1 and 1.2: Running the server and handling requests

[`go.mod`](go.mod) defines the module. `go run .` builds the current package
and runs `main`. In [`main.go`](main.go), `newMux` routes `GET /health` and
`GET /v1/week` to their handlers.

`http.Error` writes a response. The handler still needs `return` to stop.
For example, if `time.LoadLocation` fails and we keep going, `time.Date`
can panic when it receives a nil location.

### 1.3: Structs and JSON

`WeeklySummary` describes the response. Go exports fields whose names begin
with an uppercase letter. `encoding/json` uses the tag to choose the JSON key:

```go
SpentCents int `json:"spent_cents"`
```

In a struct literal with named fields, omitted fields get their zero values.
`Pending` defaults to `false`. An omitted `Date` is January 1 of year 1 UTC.
That explained why the weekly filter initially excluded all the sample entries.

### 1.4: Functions and integer cents

```go
func calculateAllowance(budget, spent, daysLeft int) (remaining, allowance int)
```

- Consecutive parameters or results can share a type. Named results start at
  their zero values, so `remaining = budget - spent` assigns an existing variable.
  A bare `return` returns the current values of `remaining` and `allowance`.
- The caller uses `remaining, allowance := calculateAllowance(budget, spent, daysLeft)`
  to declare both variables. Inside a function, `:=` needs at least one new
  nonblank variable in the current scope. At package level, use `var` for variables.
- Integer division truncates toward zero. `10000 / 3` gives `3333` cents and
  `10000 % 3` gives the one undistributed cent. That cent stays in the balance.
  The guard for `daysLeft <= 0` also prevents a division by zero.
- A pure function returns the same results for the same inputs and has no side
  effects. Passing dates into `weekBounds` keeps it pure. Reading the clock
  inside it or printing the result there would break that property.

### 1.5: Slices, loops, and dates

`[3]Transaction{}` is an array with three zero-valued entries. `[]Transaction{}`
is an empty slice. Go's `append` accepts a slice and returns the updated slice.
Assign the result back, as in `res = append(res, t)`.

```go
for _, t := range trans {
    outsideWeek := t.Date.Before(weekStart) || !t.Date.Before(weekEnd)
    if t.Pending || outsideWeek {
        continue
    }
    if t.Category == CategoryPurchase || t.Category == CategoryRefund {
        res = append(res, t)
    }
}
```

The first value from `range` is the index. `_` discards it. The second is a
copy of the element. Changing `t.Pending` changes that copy. To edit the
original, use `for i := range trans` and assign to `trans[i].Pending`.
`continue` skips the rest of one iteration. `return` exits the function.

`type Category string` gives category values a distinct type. Typed constants
like `CategoryPurchase` help avoid spelling mistakes. Unlike a TypeScript string
literal union, Go still accepts `var c Category = "unknown"`. Converting a
`string` with `Category(value)` doesn't validate it. That's why the filter
explicitly names the categories it accepts.

```go
for today.Weekday() != time.Monday {
    today = today.AddDate(0, 0, -1)
}
```

`weekBounds` receives a copy of `today`. `AddDate` returns a new value, and
the loop checks the weekday again after each assignment. A boolean calculated
before the loop would keep its original value unless we reassigned it too.
Calendar days can last 23 or 25 hours in New York, so the server moves by
calendar dates with `AddDate` instead of adding 24 hours.

`Before` and `After` both exclude equality. Two places where that matters:

- `date.Before(start) || !date.Before(end)` rejects dates outside `[start, end)`.
- `for today.Before(weekEnd)` stops even if `today` has already passed the end.
  A loop using `!today.Equal(weekEnd)` could keep advancing past its target.

### Checking time-dependent behavior

`newMux(time.Now)` passes a function. Calling `now()` inside the handler reads
the clock on each request. A call to `time.Now()` at startup would capture
just the instant the server started.

[`TestWeekEndpoint`](main_test.go) supplies a function that returns a fixed
instant. It checks Thursday's allowance and the change from Sunday at 23:59 to
Monday at 00:00 in New York. Both boundary requests fall on Monday in UTC.
That distinction catches a handler that accidentally uses the UTC weekday.

Run `go test -v ./...` to see each case, `go vet ./...` for static checks,
and `gofmt -d main.go main_test.go` to preview formatting changes.
