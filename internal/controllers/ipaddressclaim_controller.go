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
	"fmt"
	"strings"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	v1beta2 "github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/api/v1beta2"
	"github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/internal/poolutil"
	"github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/internal/unifi"
	"github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/pkg/ipamutil"
	"github.com/ubiquiti-community/cluster-api-ipam-provider-unifi/pkg/predicates"

	ipamv1beta2 "sigs.k8s.io/cluster-api/api/ipam/v1beta2"
)

// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims/finalizers,verbs=update
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddresses/finalizers,verbs=update
// +kubebuilder:rbac:groups=cluster.x-k8s.io,resources=clusters,verbs=get;list;watch

// UnifiProviderAdapter implements the ipamutil.ProviderAdapter interface.
type UnifiProviderAdapter struct {
	client.Client
}

var (
	_ ipamutil.ProviderAdapter = &UnifiProviderAdapter{}
	_ ipamutil.ClaimFilter     = &UnifiProviderAdapter{}
)

// UnifiClaimHandler implements the ipamutil.ClaimHandler interface.
type UnifiClaimHandler struct {
	client.Client
	claim *ipamv1beta2.IPAddressClaim
	pool  *v1beta2.IPPool
}

var _ ipamutil.ClaimHandler = &UnifiClaimHandler{}

// SetupWithManager sets up the controller with the Manager.
func (a *UnifiProviderAdapter) SetupWithManager(_ context.Context, b *ctrl.Builder) error {
	// Note: Do not call For() here - it's already called in ClaimReconciler.SetupWithManager
	// Only add Watches and Options here
	b.
		WithOptions(controller.Options{
			// To avoid race conditions when allocating IP addresses.
			MaxConcurrentReconciles: 1,
		}).
		Watches(
			&v1beta2.IPPool{},
			handler.EnqueueRequestsFromMapFunc(a.ipPoolToIPClaims),
			builder.WithPredicates(
				predicates.ResourceTransitionedToUnpaused(),
				predicates.PoolNoLongerEmpty(),
			),
		).
		Owns(&ipamv1beta2.IPAddress{})

	return nil
}

func (a *UnifiProviderAdapter) ToAdapter() ipamutil.ProviderAdapter {
	return a
}

// ipPoolToIPClaims maps IPPool events to IPAddressClaim reconcile requests.
func (a *UnifiProviderAdapter) ipPoolToIPClaims(ctx context.Context, obj client.Object) []reconcile.Request {
	pool, ok := obj.(*v1beta2.IPPool)
	if !ok {
		return nil
	}

	// List all claims in the same namespace that reference this pool.
	claimList := &ipamv1beta2.IPAddressClaimList{}
	if err := a.List(ctx, claimList, client.InNamespace(pool.Namespace)); err != nil {
		return nil
	}

	requests := make([]reconcile.Request, 0)
	for _, claim := range claimList.Items {
		if claim.Spec.PoolRef.Name == pool.Name &&
			claim.Spec.PoolRef.Kind == v1beta2.IPPoolKind &&
			claim.Spec.PoolRef.APIGroup == v1beta2.GroupVersion.Group {
			requests = append(requests, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      claim.Name,
					Namespace: claim.Namespace,
				},
			})
		}
	}

	return requests
}

// ServesClaim implements ipamutil.ClaimFilter: the provider allocates for
// claims whose pool is one of its IPPools, and leaves every other claim to the
// provider that serves its pool.
func (a *UnifiProviderAdapter) ServesClaim(claim *ipamv1beta2.IPAddressClaim) bool {
	return claim.Spec.PoolRef.Kind == v1beta2.IPPoolKind &&
		claim.Spec.PoolRef.APIGroup == v1beta2.GroupVersion.Group
}

// ClaimHandlerFor returns a ClaimHandler for the given claim.
func (a *UnifiProviderAdapter) ClaimHandlerFor(_ client.Client, claim *ipamv1beta2.IPAddressClaim) ipamutil.ClaimHandler {
	return &UnifiClaimHandler{
		Client: a.Client,
		claim:  claim,
	}
}

// FetchPool fetches the IPPool referenced by the claim.
func (h *UnifiClaimHandler) FetchPool(ctx context.Context) (client.Object, *ctrl.Result, error) {
	logger := ctrl.LoggerFrom(ctx)

	pool := &v1beta2.IPPool{}
	poolKey := types.NamespacedName{
		Name:      h.claim.Spec.PoolRef.Name,
		Namespace: h.claim.Namespace,
	}

	if err := h.Get(ctx, poolKey, pool); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Error(err, "pool not found", "pool", poolKey)
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("failed to fetch pool: %w", err)
	}

	h.pool = pool
	return pool, nil, nil
}

// EnsureAddress ensures that the IPAddress is allocated with a valid address.
func (h *UnifiClaimHandler) EnsureAddress(ctx context.Context, address *ipamv1beta2.IPAddress) (*ctrl.Result, error) {
	logger := ctrl.LoggerFrom(ctx)

	addressesInUse, err := poolutil.ListAddressesInUse(ctx, h.Client, h.pool.Namespace,
		h.pool.Name, v1beta2.IPPoolKind, v1beta2.GroupVersion.Group)
	if err != nil {
		return nil, fmt.Errorf("failed to list addresses in use: %w", err)
	}

	if h.isAddressAllocated(address, addressesInUse) {
		return nil, nil
	}

	unifiClient, err := h.setupAllocation(ctx)
	if err != nil {
		return nil, err
	}

	return h.allocateIP(ctx, address, unifiClient, addressesInUse, logger)
}

func (h *UnifiClaimHandler) isAddressAllocated(address *ipamv1beta2.IPAddress, addressesInUse []ipamv1beta2.IPAddress) bool {
	for _, addr := range addressesInUse {
		if addr.Name == address.Name && addr.Namespace == address.Namespace {
			return true
		}
	}
	return false
}

func (h *UnifiClaimHandler) setupAllocation(ctx context.Context) (*unifi.APIClient, error) {
	unifiClient, err := h.newUnifiClient(ctx)
	if err != nil {
		return nil, err
	}

	if len(h.pool.Spec.Subnets) == 0 {
		return nil, fmt.Errorf("pool has no subnets configured")
	}

	return unifiClient, nil
}

// newUnifiClient returns a client for the UniFi controller of the pool's Instance.
func (h *UnifiClaimHandler) newUnifiClient(ctx context.Context) (*unifi.APIClient, error) {
	instance, err := h.getInstance(ctx)
	if err != nil {
		return nil, err
	}

	secret, err := h.getCredentialsSecret(ctx, instance)
	if err != nil {
		return nil, err
	}

	site := DefaultUnifiSite
	if instance.Spec.Site != nil {
		site = *instance.Spec.Site
	}
	insecure := false
	if instance.Spec.Insecure != nil {
		insecure = *instance.Spec.Insecure
	}

	unifiClient, err := unifi.NewAPIClient(unifi.Config{
		Host:     instance.Spec.Host,
		APIKey:   string(secret.Data["apiKey"]),
		Site:     site,
		Insecure: insecure,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Unifi client: %w", err)
	}

	return unifiClient, nil
}

func (h *UnifiClaimHandler) getInstance(ctx context.Context) (*v1beta2.Instance, error) {
	instance := &v1beta2.Instance{}
	instanceKey := types.NamespacedName{
		Name:      h.pool.Spec.InstanceRef.Name,
		Namespace: h.pool.Spec.InstanceRef.Namespace,
	}
	if instanceKey.Namespace == "" {
		instanceKey.Namespace = h.pool.Namespace
	}

	if err := h.Get(ctx, instanceKey, instance); err != nil {
		return nil, fmt.Errorf("failed to fetch Instance: %w", err)
	}

	return instance, nil
}

func (h *UnifiClaimHandler) getCredentialsSecret(ctx context.Context, instance *v1beta2.Instance) (*corev1.Secret, error) {
	var secret corev1.Secret
	if err := h.Get(ctx, types.NamespacedName{
		Name:      instance.Spec.CredentialsRef.Name,
		Namespace: h.pool.Namespace,
	}, &secret); err != nil {
		return nil, fmt.Errorf("failed to get credentials secret: %w", err)
	}
	return &secret, nil
}

func (h *UnifiClaimHandler) allocateIP(ctx context.Context, address *ipamv1beta2.IPAddress, unifiClient *unifi.APIClient, addressesInUse []ipamv1beta2.IPAddress, logger logr.Logger) (*ctrl.Result, error) {
	macAddress, err := unifi.MACForClaim(h.claim)
	if err != nil {
		return nil, err
	}
	hostname, err := unifi.HostnameForClaim(h.claim)
	if err != nil {
		return nil, err
	}

	// The pool's network, discovered again if the controller no longer knows the
	// one the pool discovered; the pool controller records it on its next sync.
	// Allocating with a network ID the controller has dropped would fail, or
	// write that dead ID onto the client's record.
	network, err := unifiClient.ResolvePoolNetwork(ctx, h.pool)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve the pool's Unifi network: %w", err)
	}

	allocation, err := unifiClient.GetOrAllocateIP(
		ctx,
		h.pool,
		h.claim,
		network.ID,
		macAddress,
		hostname,
		addressesInUse,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate IP: %w", err)
	}

	address.Spec.Address = allocation.IPAddress
	address.Spec.Gateway = allocation.Gateway
	if allocation.Prefix > 0 {
		address.Spec.Prefix = &allocation.Prefix
	}

	// Store MAC address in labels for future cleanup
	if address.Labels == nil {
		address.Labels = make(map[string]string)
	}
	// Replace colons with dashes to comply with Kubernetes label requirements
	address.Labels[MACAddressLabel] = strings.ReplaceAll(macAddress, ":", "-")

	logger.Info("allocated IP address",
		"claim", h.claim.Name,
		"address", allocation.IPAddress,
		"mac", macAddress,
		"hostname", hostname,
		"prefix", allocation.Prefix,
		"gateway", allocation.Gateway)

	return nil, nil
}

// ReleaseAddress releases the IP address allocation. What happens in UniFi depends on the
// pool's releasePolicy: Retain (the default) leaves the reservation, ClearReservation turns it
// and its DNS record off. Releasing a claim whose pool or address is gone does nothing.
func (h *UnifiClaimHandler) ReleaseAddress(ctx context.Context) (*ctrl.Result, error) {
	address, err := h.addressToClear(ctx)
	if err != nil || address == nil {
		return nil, err
	}

	return nil, h.clearReservation(ctx, address)
}

// addressToClear returns the claim's address when its pool clears reservations on release and
// no other claim holds the address, or nil.
func (h *UnifiClaimHandler) addressToClear(ctx context.Context) (*ipamv1beta2.IPAddress, error) {
	if h.pool == nil {
		if _, _, err := h.FetchPool(ctx); err != nil {
			return nil, err
		}
	}

	if h.pool == nil || h.pool.Spec.ReleasePolicy != v1beta2.ReleasePolicyClearReservation {
		return nil, nil
	}

	address := &ipamv1beta2.IPAddress{}
	if err := h.Get(ctx, types.NamespacedName{Namespace: h.claim.Namespace, Name: h.claim.Name}, address); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch the released address: %w", err)
	}

	// A newer claim may already have taken the same address for the same device, as when a
	// machine's Hardware gets a new Machine before the old claim's release ran.
	if held, err := h.addressHeldElsewhere(ctx, address); err != nil || held {
		return nil, err
	}

	return address, nil
}

// clearReservation turns off the UniFi reservation of address. A missing Instance or Secret, as
// when the namespace is torn down, leaves nothing to clear and does not hold the claim up.
func (h *UnifiClaimHandler) clearReservation(ctx context.Context, address *ipamv1beta2.IPAddress) error {
	logger := ctrl.LoggerFrom(ctx)

	macAddress, err := unifi.MACForClaim(h.claim)
	if err != nil {
		return err
	}

	unifiClient, err := h.newUnifiClient(ctx)
	if apierrors.IsNotFound(err) {
		logger.Info("not clearing the UniFi reservation: the Instance or its credentials are gone",
			"claim", h.claim.Name, "address", address.Spec.Address, "error", err.Error())
		return nil
	}
	if err != nil {
		return err
	}

	if err := unifiClient.ClearReservation(ctx, macAddress, address.Spec.Address); err != nil {
		return err
	}

	logger.Info("cleared the UniFi reservation", "claim", h.claim.Name, "address", address.Spec.Address, "mac", macAddress)

	return nil
}

// addressHeldElsewhere reports whether another IPAddress of the same pool, not being deleted,
// holds the address being released.
func (h *UnifiClaimHandler) addressHeldElsewhere(ctx context.Context, released *ipamv1beta2.IPAddress) (bool, error) {
	addresses := &ipamv1beta2.IPAddressList{}
	if err := h.List(ctx, addresses, client.InNamespace(h.claim.Namespace)); err != nil {
		return false, fmt.Errorf("failed to list addresses: %w", err)
	}

	for i := range addresses.Items {
		other := &addresses.Items[i]
		if other.Name != released.Name && other.DeletionTimestamp.IsZero() &&
			other.Spec.PoolRef.Name == released.Spec.PoolRef.Name && other.Spec.Address == released.Spec.Address {
			return true, nil
		}
	}

	return false, nil
}
