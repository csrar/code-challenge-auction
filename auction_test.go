package auction

import (
	"testing"
)

func TestResolve_Auction1(t *testing.T) {
	auction := NewAuction()
	_ = auction.AddBidder(Bidder{Name: "Sasha", StartBid: 50.00, MaxBid: 80.00, Increment: 3})
	_ = auction.AddBidder(Bidder{Name: "John", StartBid: 60.00, MaxBid: 82.00, Increment: 2})
	_ = auction.AddBidder(Bidder{Name: "Pat", StartBid: 55.00, MaxBid: 85.00, Increment: 5})

	got := auction.Resolve()

	wantWinner := "Pat"
	wantBid := float64(85)

	if got.WinnerName != wantWinner {
		t.Errorf("winner = %q, want %q", got.WinnerName, wantWinner)
	}
	if got.WinnerBid != wantBid {
		t.Errorf("winner bid = %f, want %f", got.WinnerBid, wantBid)
	}
}

func TestResolve_Auction2(t *testing.T) {
	auction := NewAuction()

	_ = auction.AddBidder(Bidder{Name: "Riley", StartBid: 700, MaxBid: 725, Increment: 2})
	_ = auction.AddBidder(Bidder{Name: "Morgan", StartBid: 599, MaxBid: 725, Increment: 15})
	_ = auction.AddBidder(Bidder{Name: "Charlie", StartBid: 625, MaxBid: 725, Increment: 8})

	got := auction.Resolve()

	wantWinner := "Riley"
	wantBid := float64(722)

	if got.WinnerName != wantWinner {
		t.Errorf("winner = %q, want %q", got.WinnerName, wantWinner)
	}
	if got.WinnerBid != wantBid {
		t.Errorf("winner bid = %f, want %f", got.WinnerBid, wantBid)
	}
}

func TestResolve_Auction3(t *testing.T) {
	auction := NewAuction()

	_ = auction.AddBidder(Bidder{Name: "Alex", StartBid: 2500, MaxBid: 3000, Increment: 500})
	_ = auction.AddBidder(Bidder{Name: "Jesse", StartBid: 2800, MaxBid: 3100, Increment: 201})
	_ = auction.AddBidder(Bidder{Name: "Drew", StartBid: 2501, MaxBid: 3200, Increment: 247})

	got := auction.Resolve()

	wantWinner := "Jesse"
	wantBid := float64(3001)

	if got.WinnerName != wantWinner {
		t.Errorf("winner = %q, want %q", got.WinnerName, wantWinner)
	}
	if got.WinnerBid != wantBid {
		t.Errorf("winner bid = %f, want %f", got.WinnerBid, wantBid)
	}
}

func TestError_AddBidderInvalid(t *testing.T) {
	cases := []struct {
		name          string
		expectedError string
		inputBid      Bidder
	}{
		{
			name:          "error due missing attributes",
			expectedError: "all Bidder attributes are required",
			inputBid:      Bidder{},
		},
		{
			name:          "error due MaxBid is lower than currentBid",
			expectedError: "MaxBid must be a higher than currentBid",
			inputBid:      Bidder{Name: "Alex", StartBid: 500, MaxBid: 100, Increment: 1},
		},
		{
			name:          "error due increment is lower than 1",
			expectedError: "Increment must be a higher than 0",
			inputBid:      Bidder{Name: "Alex", StartBid: 100, MaxBid: 500, Increment: -1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			auction := NewAuction()
			err := auction.AddBidder(tc.inputBid)
			if err == nil {
				t.Errorf("expected error: %s", tc.expectedError)
			}
			if err.Error() != tc.expectedError {
				t.Errorf("expected error = '%s' got ='%s'", tc.expectedError, err.Error())
			}
		})
	}
}
