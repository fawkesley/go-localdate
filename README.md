# go-localdate

A Go type for calendar dates (year/month/day) without a time-of-day or timezone.

## Install

```
go get github.com/fawkesley/go-localdate
```

## Usage

```go
import "github.com/fawkesley/go-localdate"

d := localdate.NewLocalDate(2026, 9, 16)
fmt.Println(d.ISO())              // 2026-09-16
fmt.Println(d.Format("2 January 2006")) // 16 September 2026

// Parse ISO
d2, err := localdate.NewLocalDateFromISO("2026-09-16")

// JSON round-trip: marshals to "2026-09-16", null when zero.
b, _ := json.Marshal(d)

// SQL: implements sql.Scanner and driver.Valuer. Zero date stores as NULL.
```

`LocalDate` methods that return values do not log or panic on the zero date;
they return the zero result for the type (empty string, 0, false). Use
`IsZero()` to guard if you need to.

## License

MIT
