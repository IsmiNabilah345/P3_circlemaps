package handlers

import "testing"

func TestEstimateActivityImpact(t *testing.T) {
	tests := []struct {
		name      string
		request   createActivityRequest
		wantWaste float64
		wantCO2   float64
	}{
		{
			name:      "completed item receives estimates",
			request:   createActivityRequest{Status: "Completed"},
			wantWaste: estimatedWasteDivertedPerActivityKG,
			wantCO2:   estimatedCO2SavedPerActivityKG,
		},
		{
			name:      "listed item receives estimates",
			request:   createActivityRequest{Status: "Listed"},
			wantWaste: estimatedWasteDivertedPerActivityKG,
			wantCO2:   estimatedCO2SavedPerActivityKG,
		},
		{
			name:      "provided estimate is preserved",
			request:   createActivityRequest{Status: "Donated", WasteDivertedKG: 2.5},
			wantWaste: 2.5,
			wantCO2:   estimatedCO2SavedPerActivityKG,
		},
		{
			name:    "in progress item does not receive estimates",
			request: createActivityRequest{Status: "In Progress"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			estimateActivityImpact(&test.request)
			if test.request.WasteDivertedKG != test.wantWaste {
				t.Errorf("WasteDivertedKG = %v, want %v", test.request.WasteDivertedKG, test.wantWaste)
			}
			if test.request.CO2SavedKG != test.wantCO2 {
				t.Errorf("CO2SavedKG = %v, want %v", test.request.CO2SavedKG, test.wantCO2)
			}
		})
	}
}
