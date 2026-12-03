/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/ubiquiti-community/go-unifi/unifi"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1beta2 "github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/api/v1beta2"

	ipamv1beta2 "sigs.k8s.io/cluster-api/api/ipam/v1beta2"
)

func TestAPIClient_ValidateCredentials(t *testing.T) {
	type fields struct {
		client *unifi.ApiClient
		site   string
	}
	type args struct{}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &APIClient{
				api:  tt.fields.client,
				site: tt.fields.site,
			}
			if err := c.ValidateCredentials(context.Background()); (err != nil) != tt.wantErr {
				t.Errorf("APIClient.ValidateCredentials() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAPIClient_GetNetwork(t *testing.T) {
	type fields struct {
		client *unifi.ApiClient
		site   string
	}
	type args struct {
		networkID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *unifi.Network
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &APIClient{
				api:  tt.fields.client,
				site: tt.fields.site,
			}
			got, err := c.GetNetwork(context.Background(), tt.args.networkID)
			if (err != nil) != tt.wantErr {
				t.Errorf("APIClient.GetNetwork() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("APIClient.GetNetwork() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestAPIClient_GetOrAllocateIP tests GetOrAllocateIP function.
// TODO: Update test to match new signature with pool and claim parameters
/*
func TestAPIClient_GetOrAllocateIP(t *testing.T) {
	type fields struct {
		client *unifi.ApiClient
		site   string
	}
	type args struct {
		pool           *v1beta2.IPPool
		claim          *ipamv1beta2.IPAddressClaim
		networkID      string
		macAddress     string
		hostname       string
		addressesInUse []ipamv1beta2.IPAddress
	}
	tests := []struct {
		name    string
		fields  args    want    *IPAllocation
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{
				client: tt.fields.client,
				site:   tt.fields.site,
			}
			got, err := c.GetOrAllocateIP(context.Background(), tt.args.pool, tt.args.claim, tt.args.networkID, tt.args.macAddress, tt.args.hostname, tt.args.addressesInUse)
			if (err != nil) != tt.wantErr {
				t.Errorf("APIClient.GetOrAllocateIP() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("APIClient.GetOrAllocateIP() = %v, want %v", got, tt.want)
			}
		})
	}
*/

// TestAPIClient_allocateNextIP tests the allocateNextIP function.
// TODO: Update test to match new signature with context, pool, claim, and 4 return values (ip, prefix, gateway, error)
/*
func TestAPIClient_allocateNextIP(t *testing.T) {
	type fields struct {
		client *unifi.ApiClient
		site   string
	}
	type args struct {
		ctx            context.Context
		pool           *v1beta2.IPPool
		claim          *ipamv1beta2.IPAddressClaim
		network        *unifi.Network
		addressesInUse []ipamv1beta2.IPAddress
	}
	tests := []struct {
		name        string
		fields      args        wantIP      string
		wantPrefix  int32
		wantGateway string
		wantErr     bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{
				client: tt.fields.client,
				site:   tt.fields.site,
			}
			gotIP, gotPrefix, gotGateway, err := c.allocateNextIP(tt.args.ctx, tt.args.pool, tt.args.claim, tt.args.network, tt.args.addressesInUse)
			if (err != nil) != tt.wantErr {
				t.Errorf("APIClient.allocateNextIP() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotIP != tt.wantIP {
				t.Errorf("APIClient.allocateNextIP() gotIP = %v, want %v", gotIP, tt.wantIP)
			}
			if gotPrefix != tt.wantPrefix {
				t.Errorf("APIClient.allocateNextIP() gotPrefix = %v, want %v", gotPrefix, tt.wantPrefix)
			}
			if gotGateway != tt.wantGateway {
				t.Errorf("APIClient.allocateNextIP() gotGateway = %v, want %v", gotGateway, tt.wantGateway)
			}
		})
	}
*/

func TestDerefString(t *testing.T) {
	value := "10.0.0.1"
	empty := ""

	tests := []struct {
		name string
		in   *string
		want string
	}{
		{name: "nil pointer is unset", in: nil, want: ""},
		{name: "pointer to empty string is unset", in: &empty, want: ""},
		{name: "pointer to value yields the value", in: &value, want: "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DerefString(tt.in); got != tt.want {
				t.Errorf("DerefString() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestCollectDNSServers pins the unset semantics the pointer migration has to
// preserve: go-unifi v1.34.0 models an unconfigured DHCP DNS slot as either a
// nil *string or a pointer to "", and both must be skipped exactly the way the
// pre-migration `!= ""` check skipped a plain empty string.
func TestCollectDNSServers(t *testing.T) {
	tests := []struct {
		name    string
		network *unifi.Network
		want    []string
	}{
		{
			name:    "all slots nil",
			network: &unifi.Network{},
			want:    []string{},
		},
		{
			name: "all slots point at empty strings",
			network: &unifi.Network{
				DHCPDDNS1: new(""),
				DHCPDDNS2: new(""),
				DHCPDDNS3: new(""),
				DHCPDDNS4: new(""),
			},
			want: []string{},
		},
		{
			name: "empty and nil slots are skipped, order preserved",
			network: &unifi.Network{
				DHCPDDNS1: new(""),
				DHCPDDNS2: new("1.1.1.1"),
				DHCPDDNS3: nil,
				DHCPDDNS4: new("9.9.9.9"),
			},
			want: []string{"1.1.1.1", "9.9.9.9"},
		},
		{
			name: "all slots configured",
			network: &unifi.Network{
				DHCPDDNS1: new("1.1.1.1"),
				DHCPDDNS2: new("1.0.0.1"),
				DHCPDDNS3: new("8.8.8.8"),
				DHCPDDNS4: new("8.8.4.4"),
			},
			want: []string{"1.1.1.1", "1.0.0.1", "8.8.8.8", "8.8.4.4"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := collectDNSServers(tt.network); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("collectDNSServers() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNewAPIClient_DefaultsSite covers the one piece of behavior NewAPIClient owns
// itself; everything else it does is handed to unifi.New.
func TestNewAPIClient_DefaultsSite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"meta":{"rc":"ok"},"data":[]}`))
	}))
	defer srv.Close()

	tests := []struct {
		name     string
		site     string
		wantSite string
	}{
		{name: "empty site falls back to default", site: "", wantSite: "default"},
		{name: "explicit site is kept", site: "office", wantSite: "office"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAPIClient(Config{Host: srv.URL, APIKey: "test-key", Site: tt.site})
			if err != nil {
				t.Fatalf("NewAPIClient() unexpected error = %v", err)
			}
			if got.site != tt.wantSite {
				t.Errorf("NewAPIClient() site = %q, want %q", got.site, tt.wantSite)
			}
			if got.api == nil {
				t.Error("NewAPIClient() did not build a go-unifi APIClient")
			}
		})
	}
}

// TestNewAPIClient_RejectsBadBaseURL checks that a construction failure from
// go-unifi is surfaced rather than swallowed.
func TestNewAPIClient_RejectsBadBaseURL(t *testing.T) {
	if _, err := NewAPIClient(Config{Host: "http://unifi.example.com/api", APIKey: "test-key"}); err == nil {
		t.Error("NewAPIClient() with a base URL ending in /api: got nil error, want an error")
	}
}

func TestAPIClient_ReleaseIP(t *testing.T) {
	type fields struct {
		client *unifi.ApiClient
		site   string
	}
	type args struct {
		networkID  string
		ipAddress  string
		macAddress string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &APIClient{
				api:  tt.fields.client,
				site: tt.fields.site,
			}
			if err := c.ReleaseIP(context.Background(), tt.args.networkID, tt.args.ipAddress, tt.args.macAddress); (err != nil) != tt.wantErr {
				t.Errorf("APIClient.ReleaseIP() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// fakeController is a stand-in UniFi controller serving the handful of REST
// endpoints GetOrAllocateIP touches, so the real go-unifi client (and its real
// error types) sit between the test and the code under test.
type fakeController struct {
	// clients is what GET rest/user returns.
	clients []unifi.Client
	// networks is what GET rest/networkconf returns.
	networks []unifi.Network
	// clientGetFailures makes the first N GETs of rest/user answer with
	// clientGetStatus, so a lookup can fail while later calls succeed.
	clientGetFailures int
	clientGetStatus   int

	clientGets int
	created    []unifi.Client
	// updated records every PUT to rest/user/{id}, with ID set from the path.
	updated []unifi.Client
}

func (f *fakeController) start(t *testing.T) *APIClient {
	t.Helper()

	const base = "/proxy/network/api/s/default/rest/"
	mux := http.NewServeMux()
	mux.HandleFunc(base+"user", f.usersHandler(t))
	mux.HandleFunc(base+"user/", f.userByIDHandler(t, base+"user/"))
	mux.HandleFunc(base+"networkconf", func(w http.ResponseWriter, _ *http.Request) {
		writeUnifiData(t, w, f.networks)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := NewAPIClient(Config{Host: srv.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatalf("NewAPIClient() unexpected error = %v", err)
	}
	return c
}

// usersHandler serves GET (list) and POST (create) on rest/user.
func (f *fakeController) usersHandler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			f.clientGets++
			if f.clientGets <= f.clientGetFailures {
				w.WriteHeader(f.clientGetStatus)
				return
			}
			writeUnifiData(t, w, f.clients)
		case http.MethodPost:
			var created unifi.Client
			if err := json.NewDecoder(r.Body).Decode(&created); err != nil {
				t.Errorf("fake controller could not decode create body: %v", err)
			}
			f.created = append(f.created, created)
			writeUnifiData(t, w, []unifi.Client{created})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// userByIDHandler serves GET and PUT (update) on rest/user/{id}.
func (f *fakeController) userByIDHandler(t *testing.T, prefix string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, prefix)
		switch r.Method {
		case http.MethodPut:
			var updated unifi.Client
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				t.Errorf("fake controller could not decode update body: %v", err)
			}
			updated.ID = id
			f.updated = append(f.updated, updated)
			writeUnifiData(t, w, []unifi.Client{updated})
		case http.MethodGet:
			for _, c := range f.clients {
				if c.ID == id {
					writeUnifiData(t, w, []unifi.Client{c})
					return
				}
			}
			writeUnifiData(t, w, []unifi.Client{})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

func writeUnifiData[T any](t *testing.T, w http.ResponseWriter, data []T) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(struct {
		Meta struct {
			RC string `json:"rc"`
		} `json:"meta"`
		Data []T `json:"data"`
	}{
		Meta: struct {
			RC string `json:"rc"`
		}{RC: "ok"},
		Data: data,
	}); err != nil {
		t.Errorf("fake controller could not encode response: %v", err)
	}
}

func testPool() *v1beta2.IPPool {
	return &v1beta2.IPPool{
		Spec: v1beta2.IPPoolSpec{
			Subnets: []v1beta2.SubnetSpec{{CIDR: "192.168.1.0/24"}},
			Gateway: "192.168.1.1",
		},
	}
}

func testNetworks() []unifi.Network {
	return []unifi.Network{{
		ID: "net-1",
		// Purpose drives Network's custom marshaller; without a valid one the
		// fake controller cannot even encode the network.
		Purpose:  unifi.PurposeCorporate,
		IPSubnet: new("192.168.1.0/24"),
	}}
}

// TestAPIClient_GetOrAllocateIP_NotFoundAllocates covers the normal
// first-allocation case. go-unifi reports "this MAC has no assignment" by
// returning *unifi.NotFoundError from GetClientByMAC -- which is not a failure,
// it is the signal to allocate.
func TestAPIClient_GetOrAllocateIP_NotFoundAllocates(t *testing.T) {
	tests := []struct {
		name    string
		clients []unifi.Client
	}{
		// GetClientByMAC returns NotFoundError for both of these.
		{name: "no clients at all", clients: nil},
		{
			name:    "clients exist but none match the MAC",
			clients: []unifi.Client{{MAC: "02:aa:bb:cc:dd:ee", FixedIP: "192.168.1.9"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeController{clients: tt.clients, networks: testNetworks()}
			c := f.start(t)

			got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
				"net-1", "02:11:22:33:44:55", "", nil)
			if err != nil {
				t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
			}
			if got == nil {
				t.Fatal("GetOrAllocateIP() returned no allocation")
			}
			if got.IPAddress == "" {
				t.Error("GetOrAllocateIP() allocated an empty IP address")
			}
			if got.IPAddress == "192.168.1.1" {
				t.Error("GetOrAllocateIP() allocated the gateway address")
			}
			if got.MacAddress != "02:11:22:33:44:55" {
				t.Errorf("GetOrAllocateIP() MacAddress = %q, want the requested MAC", got.MacAddress)
			}
			if len(f.created) != 1 {
				t.Fatalf("expected exactly one client to be created, got %d", len(f.created))
			}
			if !f.created[0].UseFixedIP || f.created[0].FixedIP != got.IPAddress {
				t.Errorf("created client = %+v, want UseFixedIP with FixedIP %q", f.created[0], got.IPAddress)
			}
		})
	}
}

// TestAPIClient_GetOrAllocateIP_LookupErrorPropagates covers the opposite case:
// a genuine failure looking the MAC up says nothing about whether the MAC is
// assigned, so it must not be mistaken for "unassigned" and must not allocate.
// Only the first lookup fails here, so a caller that ignores the error would
// sail on and allocate successfully.
func TestAPIClient_GetOrAllocateIP_LookupErrorPropagates(t *testing.T) {
	f := &fakeController{
		networks:          testNetworks(),
		clientGetFailures: 1,
		clientGetStatus:   http.StatusUnauthorized,
	}
	c := f.start(t)

	got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
		"net-1", "02:11:22:33:44:55", "", nil)
	if err == nil {
		t.Fatalf("GetOrAllocateIP() returned no error for a failed lookup; got allocation %+v", got)
	}

	loginRequired := &unifi.LoginRequiredError{}
	if !errors.As(err, &loginRequired) {
		t.Errorf("GetOrAllocateIP() error = %v, want it to wrap *unifi.LoginRequiredError", err)
	}
	if len(f.created) != 0 {
		t.Errorf("expected no client to be created on a failed lookup, got %d", len(f.created))
	}
}

// TestAPIClient_GetOrAllocateIP_ReusesExisting guards the path that already
// worked: a MAC with an assignment gets that assignment back, with no write.
func TestAPIClient_GetOrAllocateIP_ReusesExisting(t *testing.T) {
	f := &fakeController{
		networks: testNetworks(),
		clients: []unifi.Client{{
			MAC:        "02:11:22:33:44:55",
			FixedIP:    "192.168.1.50",
			Hostname:   "existing-host",
			UseFixedIP: true,
			NetworkID:  "net-1",
		}},
	}
	c := f.start(t)

	got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
		"net-1", "02:11:22:33:44:55", "", nil)
	if err != nil {
		t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
	}
	want := &IPAllocation{
		IPAddress:  "192.168.1.50",
		MacAddress: "02:11:22:33:44:55",
		Hostname:   "existing-host",
		UseFixedIP: true,
		Prefix:     24,
		Gateway:    "192.168.1.1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetOrAllocateIP() = %+v, want %+v", got, want)
	}
	if len(f.created) != 0 {
		t.Errorf("expected no client to be created when reusing, got %d", len(f.created))
	}
}

// TestAPIClient_GetOrAllocateIP_SeesFixedIPsWithoutNetworkID reproduces the
// api.err.DuplicateFixedIP loop seen in the field. A reservation made from the
// UniFi UI carries no network_id, yet UniFi enforces it site-wide, so the
// allocator must count it as taken instead of offering it again.
func TestAPIClient_GetOrAllocateIP_SeesFixedIPsWithoutNetworkID(t *testing.T) {
	f := &fakeController{
		networks: testNetworks(),
		clients: []unifi.Client{{
			MAC:        "88:a2:9e:87:76:6c",
			FixedIP:    "192.168.1.2",
			UseFixedIP: true,
			// No NetworkID: this is what a UI-created reservation looks like.
		}},
	}
	c := f.start(t)

	got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
		"net-1", "02:11:22:33:44:55", "", nil)
	if err != nil {
		t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
	}
	if got.IPAddress != "192.168.1.3" {
		t.Errorf("GetOrAllocateIP() = %q, want 192.168.1.3 because 192.168.1.2 is reserved in UniFi", got.IPAddress)
	}
}

// TestAPIClient_GetOrAllocateIP_MovesKnownClientIntoPool covers a MAC UniFi
// already knows (a real device) whose reservation is outside the pool, or which
// has none. It must get an address from the pool written onto its existing
// record: a second record for a known MAC is exactly what UniFi rejects.
func TestAPIClient_GetOrAllocateIP_MovesKnownClientIntoPool(t *testing.T) {
	tests := []struct {
		name     string
		existing unifi.Client
	}{
		{
			name: "reservation outside the pool",
			existing: unifi.Client{
				ID: "u1", MAC: "f4:4d:30:6f:a7:93", Name: "talos-10-1-40-21",
				FixedIP: "10.1.40.21", UseFixedIP: true,
			},
		},
		{
			name:     "no reservation",
			existing: unifi.Client{ID: "u1", MAC: "f4:4d:30:6f:a7:93", Name: "talos-10-1-40-21"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeController{networks: testNetworks(), clients: []unifi.Client{tt.existing}}
			c := f.start(t)

			got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
				"net-1", "f4:4d:30:6f:a7:93", "", nil)
			if err != nil {
				t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
			}

			want := &IPAllocation{
				IPAddress:  "192.168.1.2",
				MacAddress: "f4:4d:30:6f:a7:93",
				UseFixedIP: true,
				Prefix:     24,
				Gateway:    "192.168.1.1",
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("GetOrAllocateIP() = %+v, want %+v", got, want)
			}
			if len(f.created) != 0 {
				t.Errorf("expected no client to be created for a known MAC, got %d", len(f.created))
			}

			// The pool address lands on the existing record; everything else on
			// it, the user's alias included, is left as it was.
			wantRecord := tt.existing
			wantRecord.FixedIP = "192.168.1.2"
			wantRecord.UseFixedIP = true
			wantRecord.NetworkID = "net-1"
			if !reflect.DeepEqual(f.updated, []unifi.Client{wantRecord}) {
				t.Errorf("updated records = %+v, want exactly %+v", f.updated, wantRecord)
			}
		})
	}
}

func newTestClaim(name string, annotations map[string]string) *ipamv1beta2.IPAddressClaim {
	return &ipamv1beta2.IPAddressClaim{
		ObjectMeta: metav1.ObjectMeta{Name: name, Annotations: annotations},
	}
}

func TestMACForClaim_Annotated(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		want        string
		wantErr     bool
	}{
		{
			name:        "uses the neutral annotation, normalized to lower case",
			annotations: map[string]string{v1beta2.IPAMMACAddressAnnotation: "F4:4D:30:6F:A7:93"},
			want:        "f4:4d:30:6f:a7:93",
		},
		{
			name: "prefers the neutral annotation over the provider-specific one",
			annotations: map[string]string{
				v1beta2.IPAMMACAddressAnnotation: "f4:4d:30:6f:a7:93",
				v1beta2.MACAddressAnnotation:     "00:11:22:33:44:55",
			},
			want: "f4:4d:30:6f:a7:93",
		},
		{
			name:        "uses the provider annotation, normalized to lower case",
			annotations: map[string]string{v1beta2.MACAddressAnnotation: "F4:4D:30:6F:A7:93"},
			want:        "f4:4d:30:6f:a7:93",
		},
		{
			name:        "recognizes the CAPT annotation",
			annotations: map[string]string{"capt.tinkerbell.org/mac-address": "b8:ae:ed:76:79:61"},
			want:        "b8:ae:ed:76:79:61",
		},
		{
			name:        "rejects an annotation that is not a MAC",
			annotations: map[string]string{v1beta2.MACAddressAnnotation: "not-a-mac"},
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MACForClaim(newTestClaim("c", tt.annotations))
			if (err != nil) != tt.wantErr {
				t.Fatalf("MACForClaim() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("MACForClaim() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestMACForClaim_DerivesWhenUnannotated pins the fallback: a stable, valid,
// locally administered MAC that differs between claims. The two names here have
// the same length, which is exactly what made the old length-based scheme hand
// both nodes the same MAC.
func TestMACForClaim_DerivesWhenUnannotated(t *testing.T) {
	a, err := MACForClaim(newTestClaim("discovery-f4-4d-30-6f-a7-93-talos-nodes", nil))
	if err != nil {
		t.Fatalf("MACForClaim() unexpected error = %v", err)
	}
	b, _ := MACForClaim(newTestClaim("discovery-b8-ae-ed-76-79-61-talos-nodes", nil))
	again, _ := MACForClaim(newTestClaim("discovery-f4-4d-30-6f-a7-93-talos-nodes", nil))

	if a == b {
		t.Errorf("two claims of equal name length derived the same MAC %q", a)
	}
	if a != again {
		t.Errorf("MACForClaim() is not deterministic: %q then %q", a, again)
	}
	if !strings.HasPrefix(a, "02:") {
		t.Errorf("MACForClaim() = %q, want a locally administered 02: prefix", a)
	}
	if _, err := net.ParseMAC(a); err != nil {
		t.Errorf("MACForClaim() = %q is not a valid MAC: %v", a, err)
	}
}

// TestAPIClient_GetOrAllocateIP_SkipsPreAllocatedAddresses: an address reserved
// in spec.preAllocations for one claim must not be handed to another claim by
// dynamic allocation, whether or not the owning claim exists yet.
func TestAPIClient_GetOrAllocateIP_SkipsPreAllocatedAddresses(t *testing.T) {
	f := &fakeController{networks: testNetworks()}
	c := f.start(t)

	pool := testPool()
	pool.Spec.PreAllocations = map[string]string{"other-claim": "192.168.1.2"}

	got, err := c.GetOrAllocateIP(context.Background(), pool, newTestClaim("this-claim", nil),
		"net-1", "02:11:22:33:44:55", "", nil)
	if err != nil {
		t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
	}
	if got.IPAddress != "192.168.1.3" {
		t.Errorf("GetOrAllocateIP() = %q, want 192.168.1.3 because 192.168.1.2 is pre-allocated to other-claim", got.IPAddress)
	}
}

func testNetworksWithDomain(domain string) []unifi.Network {
	networks := testNetworks()
	networks[0].DomainName = new(domain)
	return networks
}

func TestHostnameForClaim(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		want        string
		wantErr     bool
	}{
		{name: "no annotation means unmanaged", annotations: nil, want: ""},
		{
			name:        "uses the neutral annotation, normalized to lower case",
			annotations: map[string]string{v1beta2.IPAMHostnameAnnotation: "Talos-10-1-40-32"},
			want:        "talos-10-1-40-32",
		},
		{
			name:        "rejects a value that is not a hostname",
			annotations: map[string]string{v1beta2.IPAMHostnameAnnotation: "not_a_host!"},
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HostnameForClaim(newTestClaim("c", tt.annotations))
			if (err != nil) != tt.wantErr {
				t.Fatalf("HostnameForClaim() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("HostnameForClaim() = %q, want %q", got, tt.want)
			}
		})
	}
}

// writtenRecords returns every record the fake controller was asked to create
// or update, in order.
func (f *fakeController) writtenRecords() []unifi.Client {
	return append(append([]unifi.Client{}, f.created...), f.updated...)
}

// TestAPIClient_GetOrAllocateIP_ManagesHostname: given a hostname, whichever
// record UniFi ends up with -- created, rewritten into the pool, or merely
// reused -- carries it as the display name and as an enabled local DNS record
// under the network's domain.
func TestAPIClient_GetOrAllocateIP_ManagesHostname(t *testing.T) {
	const (
		mac      = "f4:4d:30:6f:a7:93"
		hostname = "talos-10-1-40-32"
	)
	tests := []struct {
		name     string
		existing []unifi.Client
		wantIP   string
	}{
		{
			name:   "created for an unknown MAC",
			wantIP: "192.168.1.2",
		},
		{
			name: "written onto a known device moved into the pool",
			existing: []unifi.Client{{
				ID: "u1", MAC: mac, FixedIP: "10.1.40.21", UseFixedIP: true, Name: "old-alias",
			}},
			wantIP: "192.168.1.2",
		},
		{
			name: "written onto a known device that already holds a pool address",
			existing: []unifi.Client{{
				ID: "u1", MAC: mac, FixedIP: "192.168.1.50", UseFixedIP: true, NetworkID: "net-1", Name: "old-alias",
			}},
			wantIP: "192.168.1.50",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeController{networks: testNetworksWithDomain("lab.internal"), clients: tt.existing}
			c := f.start(t)

			got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
				"net-1", mac, hostname, nil)
			if err != nil {
				t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
			}
			if got.IPAddress != tt.wantIP {
				t.Errorf("GetOrAllocateIP() = %q, want %q", got.IPAddress, tt.wantIP)
			}

			written := f.writtenRecords()
			if len(written) != 1 {
				t.Fatalf("expected exactly one record write, got %d: %+v", len(written), written)
			}
			rec := written[0]
			if rec.Name != hostname || rec.LocalDNSRecord != hostname+".lab.internal" || !rec.LocalDNSRecordEnabled {
				t.Errorf("written record = %+v, want Name %q and an enabled local DNS record %q", rec, hostname, hostname+".lab.internal")
			}
		})
	}
}

// TestAPIClient_GetOrAllocateIP_HostnameAlreadyApplied: reuse stays a read when
// the record already carries the hostname and DNS record.
func TestAPIClient_GetOrAllocateIP_HostnameAlreadyApplied(t *testing.T) {
	const hostname = "talos-10-1-40-32"
	f := &fakeController{
		networks: testNetworksWithDomain("lab.internal"),
		clients: []unifi.Client{{
			ID: "u1", MAC: "f4:4d:30:6f:a7:93", FixedIP: "192.168.1.50", UseFixedIP: true, NetworkID: "net-1",
			Name: hostname, LocalDNSRecord: hostname + ".lab.internal", LocalDNSRecordEnabled: true,
		}},
	}
	c := f.start(t)

	got, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
		"net-1", "f4:4d:30:6f:a7:93", hostname, nil)
	if err != nil {
		t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
	}
	if got.IPAddress != "192.168.1.50" {
		t.Errorf("GetOrAllocateIP() = %q, want the existing 192.168.1.50", got.IPAddress)
	}
	if written := f.writtenRecords(); len(written) != 0 {
		t.Errorf("expected no writes when the hostname is already applied, got %+v", written)
	}
}

// TestAPIClient_GetOrAllocateIP_HostnameWithoutDomain: a network with no domain
// gets the bare hostname as its DNS record.
func TestAPIClient_GetOrAllocateIP_HostnameWithoutDomain(t *testing.T) {
	f := &fakeController{networks: testNetworks()}
	c := f.start(t)

	if _, err := c.GetOrAllocateIP(context.Background(), testPool(), nil,
		"net-1", "02:11:22:33:44:55", "talos-10-1-40-32", nil); err != nil {
		t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
	}
	if len(f.created) != 1 || f.created[0].LocalDNSRecord != "talos-10-1-40-32" || !f.created[0].LocalDNSRecordEnabled {
		t.Errorf("created records = %+v, want one with an enabled bare local DNS record talos-10-1-40-32", f.created)
	}
}

// reKeyedNetworks is the network list after UniFi Network 11 re-keyed every
// network from a MongoDB ObjectID to a UUID: the network a pool discovered as
// oldNetworkID is still there, unchanged, as newNetworkID.
const (
	oldNetworkID = "6531fc98540608444132dd19"
	newNetworkID = "1991ed24-36b6-49d8-b8c6-c5e2ed76990b"
)

func reKeyedNetworks() []unifi.Network {
	return []unifi.Network{
		{ID: "290302e1-7661-4340-a840-0dd2ec1a1c77", Purpose: unifi.PurposeCorporate, IPSubnet: new("10.0.0.1/16")},
		{ID: newNetworkID, Purpose: unifi.PurposeCorporate, IPSubnet: new("10.1.0.1/16"), Name: new("Internal")},
	}
}

// reKeyedPool is a pool like the one that broke: a Start/End range with a /16
// prefix, which discovered the old ID.
func reKeyedPool() *v1beta2.IPPool {
	prefix := int32(16)
	return &v1beta2.IPPool{
		Spec: v1beta2.IPPoolSpec{
			Subnets: []v1beta2.SubnetSpec{{Start: "10.1.40.32", End: "10.1.40.62"}},
			Prefix:  &prefix,
			Gateway: "10.1.0.1",
		},
		Status: v1beta2.IPPoolStatus{DiscoveredNetworkID: oldNetworkID},
	}
}

func TestAPIClient_GetNetwork_UnknownIDIsNotFound(t *testing.T) {
	c := (&fakeController{networks: reKeyedNetworks()}).start(t)

	_, err := c.GetNetwork(context.Background(), oldNetworkID)
	if !errors.Is(err, ErrNetworkNotFound) {
		t.Fatalf("GetNetwork(%s) error = %v, want ErrNetworkNotFound", oldNetworkID, err)
	}
}

func TestAPIClient_ResolvePoolNetwork(t *testing.T) {
	tests := []struct {
		name    string
		pool    func() *v1beta2.IPPool
		want    string
		wantErr error
	}{
		{
			name: "discovered network still exists",
			pool: func() *v1beta2.IPPool {
				p := reKeyedPool()
				p.Status.DiscoveredNetworkID = newNetworkID
				return p
			},
			want: newNetworkID,
		},
		{
			name: "discovered network was re-keyed: discovered again by subnet",
			pool: reKeyedPool,
			want: newNetworkID,
		},
		{
			name: "nothing discovered yet",
			pool: func() *v1beta2.IPPool {
				p := reKeyedPool()
				p.Status.DiscoveredNetworkID = ""
				return p
			},
			want: newNetworkID,
		},
		{
			name: "configured network wins over discovery",
			pool: func() *v1beta2.IPPool {
				p := reKeyedPool()
				p.Spec.NetworkID = "290302e1-7661-4340-a840-0dd2ec1a1c77" //nolint:staticcheck // the deprecated field is still honored
				return p
			},
			want: "290302e1-7661-4340-a840-0dd2ec1a1c77",
		},
		{
			name: "configured network gone: an error, not rediscovered",
			pool: func() *v1beta2.IPPool {
				p := reKeyedPool()
				p.Spec.NetworkID = oldNetworkID //nolint:staticcheck // the deprecated field is still honored
				return p
			},
			wantErr: ErrNetworkNotFound,
		},
		{
			name: "discovered network gone and no network contains the pool",
			pool: func() *v1beta2.IPPool {
				p := reKeyedPool()
				p.Spec.Subnets = []v1beta2.SubnetSpec{{CIDR: "172.16.0.0/24"}}
				return p
			},
			wantErr: ErrNetworkNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := (&fakeController{networks: reKeyedNetworks()}).start(t)

			got, err := c.ResolvePoolNetwork(context.Background(), tt.pool())
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ResolvePoolNetwork() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolvePoolNetwork() unexpected error = %v", err)
			}
			if got.ID != tt.want {
				t.Errorf("ResolvePoolNetwork() = %s, want %s", got.ID, tt.want)
			}
		})
	}
}

func TestDiscoverySubnet(t *testing.T) {
	got, err := DiscoverySubnet(reKeyedPool())
	if err != nil {
		t.Fatalf("DiscoverySubnet() unexpected error = %v", err)
	}
	if got.String() != "10.1.0.0/16" {
		t.Errorf("DiscoverySubnet() = %s, want 10.1.0.0/16", got)
	}
}

// TestAPIClient_GetOrAllocateIP_RepairsStaleNetworkID covers a record that
// already holds its pool address but names a network the controller no longer
// has, as the provider wrote while it still used the pre-upgrade ID: reusing it
// points it at the pool's network. A record with no network, as the UniFi UI
// writes them, is left alone.
func TestAPIClient_GetOrAllocateIP_RepairsStaleNetworkID(t *testing.T) {
	tests := []struct {
		name       string
		networkID  string
		wantUpdate bool
	}{
		{name: "stale network ID", networkID: oldNetworkID, wantUpdate: true},
		{name: "pool's network ID", networkID: newNetworkID},
		{name: "no network ID", networkID: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeController{
				networks: reKeyedNetworks(),
				clients: []unifi.Client{{
					ID:         "client-1",
					MAC:        "9c:6b:00:70:59:8a",
					FixedIP:    "10.1.40.37",
					UseFixedIP: true,
					NetworkID:  tt.networkID,
				}},
			}
			c := f.start(t)

			got, err := c.GetOrAllocateIP(context.Background(), reKeyedPool(), nil,
				newNetworkID, "9c:6b:00:70:59:8a", "", nil)
			if err != nil {
				t.Fatalf("GetOrAllocateIP() unexpected error = %v", err)
			}
			if got.IPAddress != "10.1.40.37" {
				t.Errorf("GetOrAllocateIP() = %s, want the record's 10.1.40.37", got.IPAddress)
			}
			if len(f.created) != 0 {
				t.Errorf("created %d records, want none", len(f.created))
			}
			if !tt.wantUpdate {
				if len(f.updated) != 0 {
					t.Errorf("updated the record: %+v", f.updated)
				}
				return
			}
			if len(f.updated) != 1 || f.updated[0].NetworkID != newNetworkID || f.updated[0].FixedIP != "10.1.40.37" {
				t.Errorf("updates = %+v, want one update pointing the record at %s and keeping its address", f.updated, newNetworkID)
			}
		})
	}
}

// UniFi writes ip_subnet as the router's own address with the network's prefix
// length. The router is the gateway; it is not the first address after it.
func TestSubnetSpecForNetwork(t *testing.T) {
	tests := []struct {
		name        string
		network     unifi.Network
		wantCIDR    string
		wantGateway string
		wantErr     bool
	}{
		{
			name:        "router address",
			network:     unifi.Network{ID: "n", IPSubnet: new("10.1.0.1/16")},
			wantCIDR:    "10.1.0.0/16",
			wantGateway: "10.1.0.1",
		},
		{
			name:        "router not at .1",
			network:     unifi.Network{ID: "n", IPSubnet: new("192.168.7.254/24")},
			wantCIDR:    "192.168.7.0/24",
			wantGateway: "192.168.7.254",
		},
		{
			name:        "written as the network address",
			network:     unifi.Network{ID: "n", IPSubnet: new("192.168.7.0/24")},
			wantCIDR:    "192.168.7.0/24",
			wantGateway: "192.168.7.1",
		},
		{
			name:        "DHCP gateway override",
			network:     unifi.Network{ID: "n", IPSubnet: new("10.1.0.1/16"), DHCPDGatewayEnabled: true, DHCPDGateway: new("10.1.0.2")},
			wantCIDR:    "10.1.0.0/16",
			wantGateway: "10.1.0.2",
		},
		{
			name:        "DHCP gateway set but disabled",
			network:     unifi.Network{ID: "n", IPSubnet: new("10.1.0.1/16"), DHCPDGateway: new("10.1.0.2")},
			wantCIDR:    "10.1.0.0/16",
			wantGateway: "10.1.0.1",
		},
		{
			name:    "invalid subnet",
			network: unifi.Network{ID: "n", IPSubnet: new("10.1.0.1")},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SubnetSpecForNetwork(&tt.network)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SubnetSpecForNetwork() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.CIDR != tt.wantCIDR || got.Gateway != tt.wantGateway {
				t.Errorf("SubnetSpecForNetwork() = %s via %s, want %s via %s", got.CIDR, got.Gateway, tt.wantCIDR, tt.wantGateway)
			}
		})
	}
}

// A claim bound before the UniFi Network 11 upgrade never revisits its
// reservation, which kept the network ID the controller dropped. The pool sync
// points such reservations at the pool's network, and nothing else.
func TestAPIClient_RepairReservationNetworks(t *testing.T) {
	record := func(id, mac, ip string, fixed bool, networkID string) unifi.Client {
		return unifi.Client{ID: id, MAC: mac, FixedIP: ip, UseFixedIP: fixed, NetworkID: networkID}
	}
	f := &fakeController{
		networks: reKeyedNetworks(),
		clients: []unifi.Client{
			record("stale", "b8:ae:ed:76:79:61", "10.1.40.35", true, oldNetworkID),
			record("current", "88:ae:dd:75:3d:a0", "10.1.40.38", true, newNetworkID),
			record("ui-made", "88:a2:9e:87:76:6c", "10.1.40.32", true, ""),
			record("other-address", "88:a2:9e:a6:3f:b1", "10.1.40.99", true, oldNetworkID),
			record("not-fixed", "88:a2:9e:87:77:6b", "10.1.40.34", false, oldNetworkID),
			record("not-ours", "f4:4d:30:6f:a7:93", "10.1.40.36", true, oldNetworkID),
		},
	}
	c := f.start(t)

	repaired, err := c.RepairReservationNetworks(context.Background(), newNetworkID, map[string]string{
		"b8:ae:ed:76:79:61": "10.1.40.35",
		"88:ae:dd:75:3d:a0": "10.1.40.38",
		"88:a2:9e:87:76:6c": "10.1.40.32",
		"88:a2:9e:a6:3f:b1": "10.1.40.33",
		"88:a2:9e:87:77:6b": "10.1.40.34",
	})
	if err != nil {
		t.Fatalf("RepairReservationNetworks() error = %v", err)
	}
	if len(repaired) != 1 || repaired[0] != "10.1.40.35" {
		t.Errorf("repaired = %v, want only 10.1.40.35", repaired)
	}
	want := record("stale", "b8:ae:ed:76:79:61", "10.1.40.35", true, newNetworkID)
	if len(f.updated) != 1 || !reservationEqual(f.updated[0], want) {
		t.Errorf("updates = %+v, want one update pointing b8:ae:ed:76:79:61 at %s and keeping its reservation", f.updated, newNetworkID)
	}
}

func TestAPIClient_RepairReservationNetworks_NothingToRepair(t *testing.T) {
	f := &fakeController{networks: reKeyedNetworks()}
	c := f.start(t)

	repaired, err := c.RepairReservationNetworks(context.Background(), newNetworkID, nil)
	if err != nil || repaired != nil {
		t.Errorf("RepairReservationNetworks(no reservations) = %v, %v, want nothing", repaired, err)
	}
}

func reservationEqual(got, want unifi.Client) bool {
	return got.MAC == want.MAC && got.FixedIP == want.FixedIP && got.UseFixedIP == want.UseFixedIP && got.NetworkID == want.NetworkID
}

const clearMAC = "aa:bb:cc:dd:ee:01"

func reservedClient() unifi.Client {
	return unifi.Client{
		ID: "c1", MAC: clearMAC, Name: "talos-1", Note: "kept",
		UseFixedIP: true, FixedIP: "10.0.0.5",
		LocalDNSRecordEnabled: true, LocalDNSRecord: "talos-1.lan",
	}
}

func TestAPIClient_ClearReservation_ClearsAndKeepsTheRecord(t *testing.T) {
	f := &fakeController{clients: []unifi.Client{reservedClient()}}
	c := f.start(t)

	if err := c.ClearReservation(context.Background(), clearMAC, "10.0.0.5"); err != nil {
		t.Fatalf("ClearReservation() error = %v", err)
	}
	if len(f.updated) != 1 {
		t.Fatalf("got %d updates, want 1", len(f.updated))
	}
	got := f.updated[0]
	if got.UseFixedIP || got.LocalDNSRecordEnabled {
		t.Errorf("reservation still on: use_fixedip=%v local_dns_record_enabled=%v", got.UseFixedIP, got.LocalDNSRecordEnabled)
	}
	if got.ID != "c1" || got.Name != "talos-1" || got.Note != "kept" {
		t.Errorf("the client record must be kept as it was: %+v", got)
	}
	if len(f.created) != 0 {
		t.Errorf("nothing is created on release, got %d", len(f.created))
	}
}

func TestAPIClient_ClearReservation_LeavesOtherReservations(t *testing.T) {
	for name, args := range map[string][2]string{
		"another fixed IP": {clearMAC, "10.0.0.9"},
		"unknown client":   {"aa:bb:cc:dd:ee:99", "10.0.0.5"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeController{clients: []unifi.Client{reservedClient()}}
			c := f.start(t)

			if err := c.ClearReservation(context.Background(), args[0], args[1]); err != nil {
				t.Fatalf("ClearReservation() error = %v", err)
			}
			if len(f.updated) != 0 {
				t.Errorf("got %d updates, want none", len(f.updated))
			}
		})
	}
}
