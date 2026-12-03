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

package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/ubiquiti-community/go-unifi/unifi"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1beta2 "github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/api/v1beta2"

	ipamv1beta2 "sigs.k8s.io/cluster-api/api/ipam/v1beta2"
)

// releaseUnifi is a UniFi controller holding one client with a fixed-IP reservation, recording
// the updates it receives.
type releaseUnifi struct {
	mu      sync.Mutex
	client  unifi.Client
	updates []unifi.Client
}

func (u *releaseUnifi) serve(t *testing.T) string {
	t.Helper()

	reply := func(w http.ResponseWriter, data []unifi.Client) {
		w.Header().Set("Content-Type", "application/json")
		body := struct {
			Meta map[string]string `json:"meta"`
			Data []unifi.Client    `json:"data"`
		}{Meta: map[string]string{"rc": "ok"}, Data: data}
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("encoding the fake UniFi reply: %v", err)
		}
	}

	const base = "/proxy/network/api/s/default/rest/user"
	mux := http.NewServeMux()
	mux.HandleFunc(base, func(w http.ResponseWriter, _ *http.Request) {
		u.mu.Lock()
		defer u.mu.Unlock()
		reply(w, []unifi.Client{u.client})
	})
	mux.HandleFunc(base+"/", func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		defer u.mu.Unlock()
		if r.Method != http.MethodPut {
			reply(w, []unifi.Client{u.client})
			return
		}
		var updated unifi.Client
		_ = json.NewDecoder(r.Body).Decode(&updated)
		updated.ID = strings.TrimPrefix(r.URL.Path, base+"/")
		u.updates = append(u.updates, updated)
		reply(w, []unifi.Client{updated})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv.URL
}

// releaseExtra changes what the release fixture holds.
type releaseExtra struct {
	withoutInstance bool
	// otherHolder is another claim's IPAddress holding the same address.
	otherHolder bool
}

func releaseHandler(t *testing.T, policy v1beta2.ReleasePolicy, host string, extra ...releaseExtra) *UnifiClaimHandler {
	t.Helper()

	var x releaseExtra
	if len(extra) > 0 {
		x = extra[0]
	}

	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{v1beta2.AddToScheme, ipamv1beta2.AddToScheme, corev1.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}

	claim := &ipamv1beta2.IPAddressClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name: "hw-1-pool", Namespace: "ns",
			Annotations: map[string]string{v1beta2.IPAMMACAddressAnnotation: "aa:bb:cc:dd:ee:01"},
		},
		Spec: ipamv1beta2.IPAddressClaimSpec{PoolRef: ipamv1beta2.IPPoolReference{Name: "pool", Kind: "IPPool", APIGroup: v1beta2.GroupVersion.Group}},
	}

	objects := []runtime.Object{
		claim,
		&v1beta2.IPPool{
			ObjectMeta: metav1.ObjectMeta{Name: "pool", Namespace: "ns"},
			Spec: v1beta2.IPPoolSpec{
				InstanceRef:   corev1.ObjectReference{Name: "unifi"},
				Subnets:       []v1beta2.SubnetSpec{{CIDR: "10.0.0.0/24"}},
				ReleasePolicy: policy,
			},
		},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "unifi-creds", Namespace: "ns"}, Data: map[string][]byte{"apiKey": []byte("k")}},
		&ipamv1beta2.IPAddress{
			ObjectMeta: metav1.ObjectMeta{Name: "hw-1-pool", Namespace: "ns"},
			Spec:       ipamv1beta2.IPAddressSpec{Address: "10.0.0.5", PoolRef: ipamv1beta2.IPPoolReference{Name: "pool", Kind: "IPPool", APIGroup: v1beta2.GroupVersion.Group}},
		},
	}

	if !x.withoutInstance {
		objects = append(objects, &v1beta2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: "unifi", Namespace: "ns"},
			Spec:       v1beta2.InstanceSpec{Host: host, CredentialsRef: corev1.LocalObjectReference{Name: "unifi-creds"}},
		})
	}

	if x.otherHolder {
		objects = append(objects, &ipamv1beta2.IPAddress{
			ObjectMeta: metav1.ObjectMeta{Name: "hw-1-pool-new", Namespace: "ns"},
			Spec:       ipamv1beta2.IPAddressSpec{Address: "10.0.0.5", PoolRef: ipamv1beta2.IPPoolReference{Name: "pool", Kind: "IPPool", APIGroup: v1beta2.GroupVersion.Group}},
		})
	}

	return &UnifiClaimHandler{Client: fake.NewClientBuilder().WithScheme(s).WithRuntimeObjects(objects...).Build(), claim: claim}
}

func reservedUnifi() *releaseUnifi {
	return &releaseUnifi{client: unifi.Client{
		ID: "c1", MAC: "aa:bb:cc:dd:ee:01", Name: "hw-1",
		UseFixedIP: true, FixedIP: "10.0.0.5", LocalDNSRecordEnabled: true, LocalDNSRecord: "hw-1.lan",
	}}
}

func TestReleaseAddressRetainsByDefault(t *testing.T) {
	u := reservedUnifi()
	h := releaseHandler(t, "", u.serve(t))

	if _, err := h.ReleaseAddress(context.Background()); err != nil {
		t.Fatalf("ReleaseAddress() error = %v", err)
	}
	if len(u.updates) != 0 {
		t.Errorf("Retain must not touch UniFi, got %d updates", len(u.updates))
	}
}

func TestReleaseAddressClearsTheReservation(t *testing.T) {
	u := reservedUnifi()
	h := releaseHandler(t, v1beta2.ReleasePolicyClearReservation, u.serve(t))

	if _, err := h.ReleaseAddress(context.Background()); err != nil {
		t.Fatalf("ReleaseAddress() error = %v", err)
	}
	if len(u.updates) != 1 {
		t.Fatalf("got %d updates, want 1", len(u.updates))
	}
	if got := u.updates[0]; got.UseFixedIP || got.LocalDNSRecordEnabled || got.Name != "hw-1" {
		t.Errorf("update = %+v, want the reservation off and the record kept", got)
	}
}

func TestReleaseAddressWithoutTheInstanceDoesNotBlock(t *testing.T) {
	u := reservedUnifi()
	h := releaseHandler(t, v1beta2.ReleasePolicyClearReservation, u.serve(t), releaseExtra{withoutInstance: true})

	// Torn down with its namespace: the claim must still go.
	if _, err := h.ReleaseAddress(context.Background()); err != nil {
		t.Fatalf("ReleaseAddress() error = %v, want the release to complete", err)
	}
	if len(u.updates) != 0 {
		t.Errorf("got %d updates, want none", len(u.updates))
	}
}

func TestReleaseAddressKeepsAReservationAnotherClaimUses(t *testing.T) {
	u := reservedUnifi()
	h := releaseHandler(t, v1beta2.ReleasePolicyClearReservation, u.serve(t), releaseExtra{otherHolder: true})

	if _, err := h.ReleaseAddress(context.Background()); err != nil {
		t.Fatalf("ReleaseAddress() error = %v", err)
	}
	if len(u.updates) != 0 {
		t.Errorf("a reservation a newer claim reuses must stay, got %d updates", len(u.updates))
	}
}
