# auction

A small Go library to resolve auctions with automatic bidding. Each bidder provides:

* **StartBid** — initial offer
* **MaxBid** — maximum willing amount
* **Increment** — exact step used when the bidder is losing

The resolver returns the **lowest winning price** that satisfies these constraints. Ties are resolved by **earlier entry**.

---

## Install

```bash
go get github.com/csrar/code-challenge-auction
```

---

## Usage

```go
package main

import (
	"fmt"

	"github.com/csrar/code-challenge-auction"
)

func main() {
	a := auction.NewAuction()

	_ = a.AddBidder(auction.Bidder{Name: "Sasha", StartBid: 50, MaxBid: 80, Increment: 3})
	_ = a.AddBidder(auction.Bidder{Name: "John",  StartBid: 60, MaxBid: 82, Increment: 2})
	_ = a.AddBidder(auction.Bidder{Name: "Pat",   StartBid: 55, MaxBid: 85, Increment: 5})

	res := a.Resolve()
	fmt.Printf("Winner: %s at $%.2f\n", res.WinnerName, res.WinnerBid)
}
```

If no bidders are added, `Resolve()` returns the zero `Result`.

---

## Behavior

* All bidders start at **StartBid**.
* A bidder who is **losing** (lower bid, or equal bid but entered later) may increase by **exactly one** `Increment`, without exceeding **MaxBid**.
* The algorithm iterates until **no bidder can raise further**.
* The current leader wins; ties favor the **earliest** added bidder.

---

## Validation

`AddBidder` returns an error if:

* any required field is empty/zero (`Name`, `StartBid`, `MaxBid`, `Increment`)
* `MaxBid <= StartBid`
* `Increment <= 0`

```go
if err := a.AddBidder(auction.Bidder{Name: "Bad", StartBid: 100, MaxBid: 90, Increment: 5}); err != nil {
    // handle err
}
```

---

## Minimal API

```go
type Bidder struct {
    Name      string
    StartBid  float64
    MaxBid    float64
    Increment float64
}

type Result struct {
    WinnerName string
    WinnerBid  float64
}

type Auction struct{}

func NewAuction() Auction
func (a *Auction) AddBidder(b Bidder) error
func (a *Auction) Resolve() Result
```
