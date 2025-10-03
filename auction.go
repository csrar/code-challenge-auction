package auction

import (
	"fmt"
)

type Auction struct {
	bidders []Bidder
}

type Bidder struct {
	Name       string
	StartBid   float64
	MaxBid     float64
	Increment  float64
	currentBid float64
}

type Result struct {
	WinnerName string
	WinnerBid  float64
}

func NewAuction() Auction {
	return Auction{
		bidders: []Bidder{},
	}
}

func validateBidder(bidder Bidder) error {
	if bidder.StartBid == 0 || bidder.Increment == 0 || bidder.MaxBid == 0 || bidder.Name == "" {
		return fmt.Errorf("all Bidder attributes are required")
	}
	if bidder.MaxBid <= bidder.StartBid {
		return fmt.Errorf("MaxBid must be a higher than currentBid")
	}
	if bidder.Increment <= 0 {
		return fmt.Errorf("Increment must be a higher than 0")
	}
	return nil
}

func (a *Auction) AddBidder(bidder Bidder) error {
	err := validateBidder(bidder)
	if err != nil {
		return err
	}

	a.bidders = append(a.bidders, bidder)
	return nil
}

func (a *Auction) returnWinner(leaderIndex int) Result {
	return Result{
		WinnerName: a.bidders[leaderIndex].Name,
		WinnerBid:  a.bidders[leaderIndex].currentBid,
	}
}

func (a *Auction) Resolve() Result {
	biddersLength := len(a.bidders)
	if biddersLength == 0 {
		return Result{}
	}

	leaderIndex := getInitialLeader(a.bidders)
	leadBid := a.bidders[leaderIndex].currentBid

	for {
		changed := false
		for bidderIndex := 0; bidderIndex < biddersLength; bidderIndex++ {
			if bidderIndex == leaderIndex {
				continue
			}

			currentBid := a.bidders[bidderIndex].currentBid
			losing := currentBid < leadBid || (currentBid == leadBid && bidderIndex > leaderIndex)
			if !losing {
				continue
			}

			next := currentBid + a.bidders[bidderIndex].Increment
			if next <= a.bidders[bidderIndex].MaxBid {
				a.bidders[bidderIndex].currentBid = next
				changed = true

				if next > leadBid || (next == leadBid && bidderIndex < leaderIndex) {
					leaderIndex = bidderIndex
					leadBid = next
				}
			}
		}

		if !changed {
			return a.returnWinner(leaderIndex)
		}
	}
}

func getInitialLeader(bidders []Bidder) int {
	leaderIndex := 0
	for i := 0; i < len(bidders); i++ {
		bidders[i].currentBid = bidders[i].StartBid
		if bidders[i].currentBid > bidders[leaderIndex].currentBid {
			leaderIndex = i
		}
	}
	return leaderIndex
}
