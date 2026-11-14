// SPDX-License-Identifier: MIT

package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"bnema.dev/ermite-api/gen/ermite"
	"bnema.dev/ermite-api/gen/ermite/ermiteconnect"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type trafficServer struct {
	ermiteconnect.UnimplementedRepoServiceHandler
}

func (trafficServer) GetRepoTraffic(_ context.Context, req *ermite.GetRepoTrafficRequest) (*ermite.GetRepoTrafficResponse, error) {
	return &ermite.GetRepoTrafficResponse{
		Totals:    &ermite.TrafficCounts{Views: 42, ViewUniques: 30, Clones: 9, CloneUniques: 7, Partial: true},
		Points:    []*ermite.TrafficPoint{{Start: timestamppb.Now(), Counts: &ermite.TrafficCounts{Views: uint64(req.GetRange())}}},
		Referrers: []*ermite.TrafficReferrer{{Domain: req.GetRepo(), Count: 12}},
	}, nil
}

func TestRepoTrafficHTTP(t *testing.T) {
	server := connect.NewServer()
	ermiteconnect.RegisterRepoServiceHandler(server, trafficServer{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	httpServer := httptest.NewServer(mux)
	t.Cleanup(httpServer.Close)
	client := ermiteconnect.NewRepoServiceClient(connect.NewClient(connecthttp.NewTransport(httpServer.Client(), httpServer.URL)))
	for _, r := range []ermite.TrafficRange{ermite.TrafficRange_TRAFFIC_RANGE_UNSPECIFIED, ermite.TrafficRange_TRAFFIC_RANGE_24H, ermite.TrafficRange_TRAFFIC_RANGE_30D} {
		res, err := client.GetRepoTraffic(t.Context(), &ermite.GetRepoTrafficRequest{Repo: "example.org", Range: r})
		if err != nil {
			t.Fatal(err)
		}
		if !proto.Equal(res.GetTotals(), &ermite.TrafficCounts{Views: 42, ViewUniques: 30, Clones: 9, CloneUniques: 7, Partial: true}) {
			t.Fatalf("unexpected totals: %v", res.GetTotals())
		}
		if len(res.GetPoints()) != 1 || res.GetPoints()[0].GetStart() == nil || res.GetPoints()[0].GetCounts().GetViews() != uint64(r) {
			t.Fatalf("unexpected points: %v", res.GetPoints())
		}
		if len(res.GetReferrers()) != 1 || res.GetReferrers()[0].GetDomain() != "example.org" || res.GetReferrers()[0].GetCount() != 12 {
			t.Fatalf("unexpected referrers: %v", res.GetReferrers())
		}
	}
}
