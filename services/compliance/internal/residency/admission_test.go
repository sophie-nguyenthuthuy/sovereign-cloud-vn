package residency

import "testing"

func TestReviewPlacement(t *testing.T) {
	cases := []struct {
		name      string
		req       PlacementRequest
		wantAllow bool
		wantCode  string
	}{
		{
			name:      "home region",
			req:       PlacementRequest{TenantHomeRegion: "vn-hn-1", RequestedRegion: "vn-hn-1"},
			wantAllow: true, wantCode: "RESIDENCY_OK",
		},
		{
			name:      "cross VN region without opt-in",
			req:       PlacementRequest{TenantHomeRegion: "vn-hn-1", RequestedRegion: "vn-hcm-1", TenantID: "t1"},
			wantAllow: false, wantCode: "RESIDENCY_NEEDS_OPTIN",
		},
		{
			name: "cross VN region with opt-in",
			req: PlacementRequest{
				TenantHomeRegion: "vn-hn-1", RequestedRegion: "vn-hcm-1", TenantID: "t1",
				AllowedCrossRegionPairs: map[string][]string{"t1": {"vn-hcm-1"}},
			},
			wantAllow: true, wantCode: "RESIDENCY_OPTIN",
		},
		{
			name:      "non-VN region",
			req:       PlacementRequest{TenantHomeRegion: "vn-hn-1", RequestedRegion: "us-east-1"},
			wantAllow: false, wantCode: "RESIDENCY_NOT_VN",
		},
		{
			name:      "empty region",
			req:       PlacementRequest{TenantHomeRegion: "vn-hn-1"},
			wantAllow: false, wantCode: "RESIDENCY_NO_REGION",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := ReviewPlacement(c.req)
			if d.Allow != c.wantAllow || d.Code != c.wantCode {
				t.Fatalf("got Allow=%v Code=%s; want Allow=%v Code=%s — reason: %s", d.Allow, d.Code, c.wantAllow, c.wantCode, d.Reason)
			}
		})
	}
}
