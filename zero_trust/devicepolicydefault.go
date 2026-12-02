// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

// DevicePolicyDefaultService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDevicePolicyDefaultService] method instead.
type DevicePolicyDefaultService struct {
	Options         []option.RequestOption
	Excludes        *DevicePolicyDefaultExcludeService
	Includes        *DevicePolicyDefaultIncludeService
	FallbackDomains *DevicePolicyDefaultFallbackDomainService
	Certificates    *DevicePolicyDefaultCertificateService
}

// NewDevicePolicyDefaultService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDevicePolicyDefaultService(opts ...option.RequestOption) (r *DevicePolicyDefaultService) {
	r = &DevicePolicyDefaultService{}
	r.Options = opts
	r.Excludes = NewDevicePolicyDefaultExcludeService(opts...)
	r.Includes = NewDevicePolicyDefaultIncludeService(opts...)
	r.FallbackDomains = NewDevicePolicyDefaultFallbackDomainService(opts...)
	r.Certificates = NewDevicePolicyDefaultCertificateService(opts...)
	return
}

// Updates the default device settings profile for an account.
func (r *DevicePolicyDefaultService) Edit(ctx context.Context, params DevicePolicyDefaultEditParams, opts ...option.RequestOption) (res *DevicePolicyDefaultEditResponse, err error) {
	var env DevicePolicyDefaultEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Fetches the default device settings profile for an account.
func (r *DevicePolicyDefaultService) Get(ctx context.Context, query DevicePolicyDefaultGetParams, opts ...option.RequestOption) (res *DevicePolicyDefaultGetResponse, err error) {
	var env DevicePolicyDefaultGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type DevicePolicyDefaultEditResponse struct {
	// Whether to allow the user to switch WARP between modes.
	AllowModeSwitch bool `json:"allow_mode_switch"`
	// Whether to receive update notifications when a new version of the client is
	// available.
	AllowUpdates bool `json:"allow_updates"`
	// Whether to allow devices to leave the organization.
	AllowedToLeave bool `json:"allowed_to_leave"`
	// The amount of time in seconds to reconnect after having been disabled.
	AutoConnect float64 `json:"auto_connect"`
	// Turn on the captive portal after the specified amount of time.
	CaptivePortal float64 `json:"captive_portal"`
	// Whether the policy will be applied to matching devices.
	Default bool `json:"default"`
	// A description of the profile.
	Description string `json:"description"`
	// If the `dns_server` field of a fallback domain is not present, the client will
	// fall back to a best guess of the default/system DNS resolvers unless this policy
	// option is set to `true`.
	DisableAutoFallback bool `json:"disable_auto_fallback"`
	// List of DNS search suffixes to apply to clients. Suffixes are evaluated in
	// order. Use an empty array to clear.
	DNSSearchSuffixes []DevicePolicyDefaultEditResponseDNSSearchSuffix `json:"dns_search_suffixes"`
	// Determines whether the WARP client can silently reauthenticate the user with
	// device credentials (Microsoft Entra) instead of prompting for browser-based
	// reauthentication.
	EnableDeviceCredentialAuthentication bool `json:"enable_device_credential_authentication"`
	// Determines whether NetBIOS over TCP/IP (NetBT) is enabled on the WARP tunnel
	// interface. (Windows only). NetBT is disabled by default for security reasons.
	EnableNetbt bool `json:"enable_netbt"`
	// Whether the policy will be applied to matching devices.
	Enabled bool `json:"enabled"`
	// List of routes excluded in the WARP client's tunnel.
	Exclude []SplitTunnelExclude `json:"exclude"`
	// Whether to add Microsoft IPs to Split Tunnel exclusions.
	ExcludeOfficeIPs bool             `json:"exclude_office_ips"`
	FallbackDomains  []FallbackDomain `json:"fallback_domains"`
	GatewayUniqueID  string           `json:"gateway_unique_id"`
	// Global Acceleration settings for China. When configured, WARP clients connect to
	// the Global Accelerator addresses instead of the default ones. Please contact
	// your account representative to enable this feature on your account. See
	// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
	GlobalAcceleration DevicePolicyDefaultEditResponseGlobalAcceleration `json:"global_acceleration" api:"nullable"`
	// List of routes included in the WARP client's tunnel.
	Include []SplitTunnelInclude `json:"include"`
	// The amount of time in minutes a user is allowed access to their LAN. A value of
	// 0 will allow LAN access until the next WARP reconnection, such as a reboot or a
	// laptop waking from sleep. Note that this field is omitted from the response if
	// null or unset.
	LANAllowMinutes float64 `json:"lan_allow_minutes"`
	// The size of the subnet for the local access network. Note that this field is
	// omitted from the response if null or unset.
	LANAllowSubnetSize float64 `json:"lan_allow_subnet_size"`
	PolicyID           string  `json:"policy_id"`
	// The client type to which the device settings profile applies. This field is set
	// when the profile is created, cannot be changed, and is ignored on updates.
	ProfileType DevicePolicyDefaultEditResponseProfileType `json:"profile_type"`
	// Determines if the operating system will register WARP's local interface IP with
	// your on-premises DNS server.
	RegisterInterfaceIPWithDNS bool `json:"register_interface_ip_with_dns"`
	// Determines whether the WARP client indicates to SCCM that it is inside a VPN
	// boundary. (Windows only).
	SccmVpnBoundarySupport bool                                         `json:"sccm_vpn_boundary_support"`
	ServiceModeV2          DevicePolicyDefaultEditResponseServiceModeV2 `json:"service_mode_v2"`
	// The URL to launch when the Send Feedback button is clicked.
	SupportURL string `json:"support_url"`
	// Whether to allow the user to turn off the WARP switch and disconnect the client.
	SwitchLocked bool `json:"switch_locked"`
	// Determines which tunnel protocol to use.
	TunnelProtocol string `json:"tunnel_protocol"`
	// Determines whether uninstalling the WARP client requires an override code.
	// (Windows only).
	UninstallProtection bool `json:"uninstall_protection"`
	// Virtual network access settings for the device.
	VirtualNetworks DevicePolicyDefaultEditResponseVirtualNetworks `json:"virtual_networks" api:"nullable"`
	JSON            devicePolicyDefaultEditResponseJSON            `json:"-"`
}

// devicePolicyDefaultEditResponseJSON contains the JSON metadata for the struct
// [DevicePolicyDefaultEditResponse]
type devicePolicyDefaultEditResponseJSON struct {
	AllowModeSwitch                      apijson.Field
	AllowUpdates                         apijson.Field
	AllowedToLeave                       apijson.Field
	AutoConnect                          apijson.Field
	CaptivePortal                        apijson.Field
	Default                              apijson.Field
	Description                          apijson.Field
	DisableAutoFallback                  apijson.Field
	DNSSearchSuffixes                    apijson.Field
	EnableDeviceCredentialAuthentication apijson.Field
	EnableNetbt                          apijson.Field
	Enabled                              apijson.Field
	Exclude                              apijson.Field
	ExcludeOfficeIPs                     apijson.Field
	FallbackDomains                      apijson.Field
	GatewayUniqueID                      apijson.Field
	GlobalAcceleration                   apijson.Field
	Include                              apijson.Field
	LANAllowMinutes                      apijson.Field
	LANAllowSubnetSize                   apijson.Field
	PolicyID                             apijson.Field
	ProfileType                          apijson.Field
	RegisterInterfaceIPWithDNS           apijson.Field
	SccmVpnBoundarySupport               apijson.Field
	ServiceModeV2                        apijson.Field
	SupportURL                           apijson.Field
	SwitchLocked                         apijson.Field
	TunnelProtocol                       apijson.Field
	UninstallProtection                  apijson.Field
	VirtualNetworks                      apijson.Field
	raw                                  string
	ExtraFields                          map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseJSON) RawJSON() string {
	return r.raw
}

type DevicePolicyDefaultEditResponseDNSSearchSuffix struct {
	// The DNS search suffix to append when resolving short hostnames.
	Suffix string `json:"suffix" api:"required"`
	// A description of the DNS search suffix.
	Description string                                             `json:"description"`
	JSON        devicePolicyDefaultEditResponseDNSSearchSuffixJSON `json:"-"`
}

// devicePolicyDefaultEditResponseDNSSearchSuffixJSON contains the JSON metadata
// for the struct [DevicePolicyDefaultEditResponseDNSSearchSuffix]
type devicePolicyDefaultEditResponseDNSSearchSuffixJSON struct {
	Suffix      apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponseDNSSearchSuffix) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseDNSSearchSuffixJSON) RawJSON() string {
	return r.raw
}

// Global Acceleration settings for China. When configured, WARP clients connect to
// the Global Accelerator addresses instead of the default ones. Please contact
// your account representative to enable this feature on your account. See
// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
type DevicePolicyDefaultEditResponseGlobalAcceleration struct {
	// IP:port entries for the API endpoints.
	APIEndpoints []string `json:"api_endpoints" api:"required"`
	// Global acceleration settings are used only when "enabled".
	Enabled bool `json:"enabled" api:"required"`
	// IP:port entries for the MASQUE tunnel endpoints. Either wireguard_endpoints or
	// masque_endpoints must be provided.
	MasqueEndpoints []string `json:"masque_endpoints" api:"required"`
	// IP:port entries for the WireGuard tunnel endpoints. Either wireguard_endpoints
	// or masque_endpoints must be provided.
	WireguardEndpoints []string `json:"wireguard_endpoints" api:"required"`
	// Whether WARP users may manually override the automatic Global Acceleration
	// decision. Defaults to true when not provided.
	AllowManualOverride bool `json:"allow_manual_override"`
	// Automatically switch Global Acceleration regions based on device location.
	// Defaults to false when not provided.
	Autoswitch bool                                                  `json:"autoswitch"`
	JSON       devicePolicyDefaultEditResponseGlobalAccelerationJSON `json:"-"`
}

// devicePolicyDefaultEditResponseGlobalAccelerationJSON contains the JSON metadata
// for the struct [DevicePolicyDefaultEditResponseGlobalAcceleration]
type devicePolicyDefaultEditResponseGlobalAccelerationJSON struct {
	APIEndpoints        apijson.Field
	Enabled             apijson.Field
	MasqueEndpoints     apijson.Field
	WireguardEndpoints  apijson.Field
	AllowManualOverride apijson.Field
	Autoswitch          apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponseGlobalAcceleration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseGlobalAccelerationJSON) RawJSON() string {
	return r.raw
}

// The client type to which the device settings profile applies. This field is set
// when the profile is created, cannot be changed, and is ignored on updates.
type DevicePolicyDefaultEditResponseProfileType string

const (
	DevicePolicyDefaultEditResponseProfileTypeWARP             DevicePolicyDefaultEditResponseProfileType = "warp"
	DevicePolicyDefaultEditResponseProfileTypeBrowserExtension DevicePolicyDefaultEditResponseProfileType = "browser_extension"
)

func (r DevicePolicyDefaultEditResponseProfileType) IsKnown() bool {
	switch r {
	case DevicePolicyDefaultEditResponseProfileTypeWARP, DevicePolicyDefaultEditResponseProfileTypeBrowserExtension:
		return true
	}
	return false
}

type DevicePolicyDefaultEditResponseServiceModeV2 struct {
	// The mode to run the WARP client under.
	Mode string `json:"mode"`
	// The port number when used with proxy mode.
	Port float64                                          `json:"port"`
	JSON devicePolicyDefaultEditResponseServiceModeV2JSON `json:"-"`
}

// devicePolicyDefaultEditResponseServiceModeV2JSON contains the JSON metadata for
// the struct [DevicePolicyDefaultEditResponseServiceModeV2]
type devicePolicyDefaultEditResponseServiceModeV2JSON struct {
	Mode        apijson.Field
	Port        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponseServiceModeV2) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseServiceModeV2JSON) RawJSON() string {
	return r.raw
}

// Virtual network access settings for the device.
type DevicePolicyDefaultEditResponseVirtualNetworks struct {
	// List of virtual network IDs the device is allowed to access. When
	// virtual_networks is set, at least one entry is required.
	Allowed []string `json:"allowed" api:"required" format:"uuid"`
	// The default virtual network ID. Must be included in the `allowed` list.
	Default string                                             `json:"default" api:"required" format:"uuid"`
	JSON    devicePolicyDefaultEditResponseVirtualNetworksJSON `json:"-"`
}

// devicePolicyDefaultEditResponseVirtualNetworksJSON contains the JSON metadata
// for the struct [DevicePolicyDefaultEditResponseVirtualNetworks]
type devicePolicyDefaultEditResponseVirtualNetworksJSON struct {
	Allowed     apijson.Field
	Default     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponseVirtualNetworks) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseVirtualNetworksJSON) RawJSON() string {
	return r.raw
}

type DevicePolicyDefaultGetResponse struct {
	// Whether to allow the user to switch WARP between modes.
	AllowModeSwitch bool `json:"allow_mode_switch"`
	// Whether to receive update notifications when a new version of the client is
	// available.
	AllowUpdates bool `json:"allow_updates"`
	// Whether to allow devices to leave the organization.
	AllowedToLeave bool `json:"allowed_to_leave"`
	// The amount of time in seconds to reconnect after having been disabled.
	AutoConnect float64 `json:"auto_connect"`
	// Turn on the captive portal after the specified amount of time.
	CaptivePortal float64 `json:"captive_portal"`
	// Whether the policy will be applied to matching devices.
	Default bool `json:"default"`
	// A description of the profile.
	Description string `json:"description"`
	// If the `dns_server` field of a fallback domain is not present, the client will
	// fall back to a best guess of the default/system DNS resolvers unless this policy
	// option is set to `true`.
	DisableAutoFallback bool `json:"disable_auto_fallback"`
	// List of DNS search suffixes to apply to clients. Suffixes are evaluated in
	// order. Use an empty array to clear.
	DNSSearchSuffixes []DevicePolicyDefaultGetResponseDNSSearchSuffix `json:"dns_search_suffixes"`
	// Determines whether the WARP client can silently reauthenticate the user with
	// device credentials (Microsoft Entra) instead of prompting for browser-based
	// reauthentication.
	EnableDeviceCredentialAuthentication bool `json:"enable_device_credential_authentication"`
	// Determines whether NetBIOS over TCP/IP (NetBT) is enabled on the WARP tunnel
	// interface. (Windows only). NetBT is disabled by default for security reasons.
	EnableNetbt bool `json:"enable_netbt"`
	// Whether the policy will be applied to matching devices.
	Enabled bool `json:"enabled"`
	// List of routes excluded in the WARP client's tunnel.
	Exclude []SplitTunnelExclude `json:"exclude"`
	// Whether to add Microsoft IPs to Split Tunnel exclusions.
	ExcludeOfficeIPs bool             `json:"exclude_office_ips"`
	FallbackDomains  []FallbackDomain `json:"fallback_domains"`
	GatewayUniqueID  string           `json:"gateway_unique_id"`
	// Global Acceleration settings for China. When configured, WARP clients connect to
	// the Global Accelerator addresses instead of the default ones. Please contact
	// your account representative to enable this feature on your account. See
	// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
	GlobalAcceleration DevicePolicyDefaultGetResponseGlobalAcceleration `json:"global_acceleration" api:"nullable"`
	// List of routes included in the WARP client's tunnel.
	Include []SplitTunnelInclude `json:"include"`
	// The amount of time in minutes a user is allowed access to their LAN. A value of
	// 0 will allow LAN access until the next WARP reconnection, such as a reboot or a
	// laptop waking from sleep. Note that this field is omitted from the response if
	// null or unset.
	LANAllowMinutes float64 `json:"lan_allow_minutes"`
	// The size of the subnet for the local access network. Note that this field is
	// omitted from the response if null or unset.
	LANAllowSubnetSize float64 `json:"lan_allow_subnet_size"`
	PolicyID           string  `json:"policy_id"`
	// The client type to which the device settings profile applies. This field is set
	// when the profile is created, cannot be changed, and is ignored on updates.
	ProfileType DevicePolicyDefaultGetResponseProfileType `json:"profile_type"`
	// Determines if the operating system will register WARP's local interface IP with
	// your on-premises DNS server.
	RegisterInterfaceIPWithDNS bool `json:"register_interface_ip_with_dns"`
	// Determines whether the WARP client indicates to SCCM that it is inside a VPN
	// boundary. (Windows only).
	SccmVpnBoundarySupport bool                                        `json:"sccm_vpn_boundary_support"`
	ServiceModeV2          DevicePolicyDefaultGetResponseServiceModeV2 `json:"service_mode_v2"`
	// The URL to launch when the Send Feedback button is clicked.
	SupportURL string `json:"support_url"`
	// Whether to allow the user to turn off the WARP switch and disconnect the client.
	SwitchLocked bool `json:"switch_locked"`
	// Determines which tunnel protocol to use.
	TunnelProtocol string `json:"tunnel_protocol"`
	// Determines whether uninstalling the WARP client requires an override code.
	// (Windows only).
	UninstallProtection bool `json:"uninstall_protection"`
	// Virtual network access settings for the device.
	VirtualNetworks DevicePolicyDefaultGetResponseVirtualNetworks `json:"virtual_networks" api:"nullable"`
	JSON            devicePolicyDefaultGetResponseJSON            `json:"-"`
}

// devicePolicyDefaultGetResponseJSON contains the JSON metadata for the struct
// [DevicePolicyDefaultGetResponse]
type devicePolicyDefaultGetResponseJSON struct {
	AllowModeSwitch                      apijson.Field
	AllowUpdates                         apijson.Field
	AllowedToLeave                       apijson.Field
	AutoConnect                          apijson.Field
	CaptivePortal                        apijson.Field
	Default                              apijson.Field
	Description                          apijson.Field
	DisableAutoFallback                  apijson.Field
	DNSSearchSuffixes                    apijson.Field
	EnableDeviceCredentialAuthentication apijson.Field
	EnableNetbt                          apijson.Field
	Enabled                              apijson.Field
	Exclude                              apijson.Field
	ExcludeOfficeIPs                     apijson.Field
	FallbackDomains                      apijson.Field
	GatewayUniqueID                      apijson.Field
	GlobalAcceleration                   apijson.Field
	Include                              apijson.Field
	LANAllowMinutes                      apijson.Field
	LANAllowSubnetSize                   apijson.Field
	PolicyID                             apijson.Field
	ProfileType                          apijson.Field
	RegisterInterfaceIPWithDNS           apijson.Field
	SccmVpnBoundarySupport               apijson.Field
	ServiceModeV2                        apijson.Field
	SupportURL                           apijson.Field
	SwitchLocked                         apijson.Field
	TunnelProtocol                       apijson.Field
	UninstallProtection                  apijson.Field
	VirtualNetworks                      apijson.Field
	raw                                  string
	ExtraFields                          map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseJSON) RawJSON() string {
	return r.raw
}

type DevicePolicyDefaultGetResponseDNSSearchSuffix struct {
	// The DNS search suffix to append when resolving short hostnames.
	Suffix string `json:"suffix" api:"required"`
	// A description of the DNS search suffix.
	Description string                                            `json:"description"`
	JSON        devicePolicyDefaultGetResponseDNSSearchSuffixJSON `json:"-"`
}

// devicePolicyDefaultGetResponseDNSSearchSuffixJSON contains the JSON metadata for
// the struct [DevicePolicyDefaultGetResponseDNSSearchSuffix]
type devicePolicyDefaultGetResponseDNSSearchSuffixJSON struct {
	Suffix      apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponseDNSSearchSuffix) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseDNSSearchSuffixJSON) RawJSON() string {
	return r.raw
}

// Global Acceleration settings for China. When configured, WARP clients connect to
// the Global Accelerator addresses instead of the default ones. Please contact
// your account representative to enable this feature on your account. See
// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
type DevicePolicyDefaultGetResponseGlobalAcceleration struct {
	// IP:port entries for the API endpoints.
	APIEndpoints []string `json:"api_endpoints" api:"required"`
	// Global acceleration settings are used only when "enabled".
	Enabled bool `json:"enabled" api:"required"`
	// IP:port entries for the MASQUE tunnel endpoints. Either wireguard_endpoints or
	// masque_endpoints must be provided.
	MasqueEndpoints []string `json:"masque_endpoints" api:"required"`
	// IP:port entries for the WireGuard tunnel endpoints. Either wireguard_endpoints
	// or masque_endpoints must be provided.
	WireguardEndpoints []string `json:"wireguard_endpoints" api:"required"`
	// Whether WARP users may manually override the automatic Global Acceleration
	// decision. Defaults to true when not provided.
	AllowManualOverride bool `json:"allow_manual_override"`
	// Automatically switch Global Acceleration regions based on device location.
	// Defaults to false when not provided.
	Autoswitch bool                                                 `json:"autoswitch"`
	JSON       devicePolicyDefaultGetResponseGlobalAccelerationJSON `json:"-"`
}

// devicePolicyDefaultGetResponseGlobalAccelerationJSON contains the JSON metadata
// for the struct [DevicePolicyDefaultGetResponseGlobalAcceleration]
type devicePolicyDefaultGetResponseGlobalAccelerationJSON struct {
	APIEndpoints        apijson.Field
	Enabled             apijson.Field
	MasqueEndpoints     apijson.Field
	WireguardEndpoints  apijson.Field
	AllowManualOverride apijson.Field
	Autoswitch          apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponseGlobalAcceleration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseGlobalAccelerationJSON) RawJSON() string {
	return r.raw
}

// The client type to which the device settings profile applies. This field is set
// when the profile is created, cannot be changed, and is ignored on updates.
type DevicePolicyDefaultGetResponseProfileType string

const (
	DevicePolicyDefaultGetResponseProfileTypeWARP             DevicePolicyDefaultGetResponseProfileType = "warp"
	DevicePolicyDefaultGetResponseProfileTypeBrowserExtension DevicePolicyDefaultGetResponseProfileType = "browser_extension"
)

func (r DevicePolicyDefaultGetResponseProfileType) IsKnown() bool {
	switch r {
	case DevicePolicyDefaultGetResponseProfileTypeWARP, DevicePolicyDefaultGetResponseProfileTypeBrowserExtension:
		return true
	}
	return false
}

type DevicePolicyDefaultGetResponseServiceModeV2 struct {
	// The mode to run the WARP client under.
	Mode string `json:"mode"`
	// The port number when used with proxy mode.
	Port float64                                         `json:"port"`
	JSON devicePolicyDefaultGetResponseServiceModeV2JSON `json:"-"`
}

// devicePolicyDefaultGetResponseServiceModeV2JSON contains the JSON metadata for
// the struct [DevicePolicyDefaultGetResponseServiceModeV2]
type devicePolicyDefaultGetResponseServiceModeV2JSON struct {
	Mode        apijson.Field
	Port        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponseServiceModeV2) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseServiceModeV2JSON) RawJSON() string {
	return r.raw
}

// Virtual network access settings for the device.
type DevicePolicyDefaultGetResponseVirtualNetworks struct {
	// List of virtual network IDs the device is allowed to access. When
	// virtual_networks is set, at least one entry is required.
	Allowed []string `json:"allowed" api:"required" format:"uuid"`
	// The default virtual network ID. Must be included in the `allowed` list.
	Default string                                            `json:"default" api:"required" format:"uuid"`
	JSON    devicePolicyDefaultGetResponseVirtualNetworksJSON `json:"-"`
}

// devicePolicyDefaultGetResponseVirtualNetworksJSON contains the JSON metadata for
// the struct [DevicePolicyDefaultGetResponseVirtualNetworks]
type devicePolicyDefaultGetResponseVirtualNetworksJSON struct {
	Allowed     apijson.Field
	Default     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponseVirtualNetworks) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseVirtualNetworksJSON) RawJSON() string {
	return r.raw
}

type DevicePolicyDefaultEditParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Whether to allow the user to switch WARP between modes.
	AllowModeSwitch param.Field[bool] `json:"allow_mode_switch"`
	// Whether to receive update notifications when a new version of the client is
	// available.
	AllowUpdates param.Field[bool] `json:"allow_updates"`
	// Whether to allow devices to leave the organization.
	AllowedToLeave param.Field[bool] `json:"allowed_to_leave"`
	// Deprecated and unused. This field is ignored by the server.
	AlwaysExclude param.Field[[]map[string]interface{}] `json:"always_exclude"`
	// Deprecated and unused. This field is ignored by the server.
	AlwaysInclude param.Field[[]map[string]interface{}] `json:"always_include"`
	// The amount of time in seconds to reconnect after having been disabled.
	AutoConnect param.Field[float64] `json:"auto_connect"`
	// Turn on the captive portal after the specified amount of time.
	CaptivePortal param.Field[float64] `json:"captive_portal"`
	// A description of the profile. Set to null to unset.
	Description param.Field[string] `json:"description"`
	// If the `dns_server` field of a fallback domain is not present, the client will
	// fall back to a best guess of the default/system DNS resolvers unless this policy
	// option is set to `true`.
	DisableAutoFallback param.Field[bool] `json:"disable_auto_fallback"`
	// List of DNS search suffixes to apply to clients. Suffixes are evaluated in
	// order. Use an empty array to clear.
	DNSSearchSuffixes param.Field[[]DevicePolicyDefaultEditParamsDNSSearchSuffix] `json:"dns_search_suffixes"`
	// Determines whether the WARP client can silently reauthenticate the user with
	// device credentials (Microsoft Entra) instead of prompting for browser-based
	// reauthentication.
	EnableDeviceCredentialAuthentication param.Field[bool] `json:"enable_device_credential_authentication"`
	// Determines whether NetBIOS over TCP/IP (NetBT) is enabled on the WARP tunnel
	// interface. (Windows only). NetBT is disabled by default for security reasons.
	EnableNetbt param.Field[bool] `json:"enable_netbt"`
	// List of routes excluded in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Exclude param.Field[[]SplitTunnelExcludeUnionParam] `json:"exclude"`
	// Whether to add Microsoft IPs to Split Tunnel exclusions.
	ExcludeOfficeIPs param.Field[bool] `json:"exclude_office_ips"`
	// Global Acceleration settings for China. When configured, WARP clients connect to
	// the Global Accelerator addresses instead of the default ones. Please contact
	// your account representative to enable this feature on your account. See
	// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
	GlobalAcceleration param.Field[DevicePolicyDefaultEditParamsGlobalAcceleration] `json:"global_acceleration"`
	// List of routes included in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Include param.Field[[]SplitTunnelIncludeUnionParam] `json:"include"`
	// The amount of time in minutes a user is allowed access to their LAN. A value of
	// 0 will allow LAN access until the next WARP reconnection, such as a reboot or a
	// laptop waking from sleep. Set to null to unset.
	LANAllowMinutes param.Field[float64] `json:"lan_allow_minutes"`
	// The size of the subnet for the local access network. Set to null to unset.
	LANAllowSubnetSize param.Field[float64] `json:"lan_allow_subnet_size"`
	// Determines if the operating system will register WARP's local interface IP with
	// your on-premises DNS server.
	RegisterInterfaceIPWithDNS param.Field[bool] `json:"register_interface_ip_with_dns"`
	// Determines whether the WARP client indicates to SCCM that it is inside a VPN
	// boundary. (Windows only).
	SccmVpnBoundarySupport param.Field[bool]                                       `json:"sccm_vpn_boundary_support"`
	ServiceModeV2          param.Field[DevicePolicyDefaultEditParamsServiceModeV2] `json:"service_mode_v2"`
	// Deprecated and unused. This field is ignored by the server.
	SpeedTestSettings param.Field[map[string]interface{}] `json:"speed_test_settings"`
	// The URL to launch when the Send Feedback button is clicked.
	SupportURL param.Field[string] `json:"support_url"`
	// Whether to allow the user to turn off the WARP switch and disconnect the client.
	SwitchLocked param.Field[bool] `json:"switch_locked"`
	// Determines which tunnel protocol to use.
	TunnelProtocol param.Field[string] `json:"tunnel_protocol"`
	// Determines whether uninstalling the WARP client requires an override code.
	// (Windows only).
	UninstallProtection param.Field[bool] `json:"uninstall_protection"`
	// Virtual network access settings for the device. Both `allowed` and `default` are
	// required when configuring `virtual_networks` for the first time; either may be
	// omitted when updating an existing configuration.
	VirtualNetworks param.Field[DevicePolicyDefaultEditParamsVirtualNetworks] `json:"virtual_networks"`
}

func (r DevicePolicyDefaultEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyDefaultEditParamsDNSSearchSuffix struct {
	// The DNS search suffix to append when resolving short hostnames.
	Suffix param.Field[string] `json:"suffix" api:"required"`
	// A description of the DNS search suffix.
	Description param.Field[string] `json:"description"`
}

func (r DevicePolicyDefaultEditParamsDNSSearchSuffix) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Global Acceleration settings for China. When configured, WARP clients connect to
// the Global Accelerator addresses instead of the default ones. Please contact
// your account representative to enable this feature on your account. See
// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
type DevicePolicyDefaultEditParamsGlobalAcceleration struct {
	// IP:port entries for the API endpoints.
	APIEndpoints param.Field[[]string] `json:"api_endpoints" api:"required"`
	// Global acceleration settings are used only when "enabled".
	Enabled param.Field[bool] `json:"enabled" api:"required"`
	// IP:port entries for the MASQUE tunnel endpoints. Either wireguard_endpoints or
	// masque_endpoints must be provided.
	MasqueEndpoints param.Field[[]string] `json:"masque_endpoints" api:"required"`
	// IP:port entries for the WireGuard tunnel endpoints. Either wireguard_endpoints
	// or masque_endpoints must be provided.
	WireguardEndpoints param.Field[[]string] `json:"wireguard_endpoints" api:"required"`
	// Whether WARP users may manually override the automatic Global Acceleration
	// decision. Defaults to true when not provided.
	AllowManualOverride param.Field[bool] `json:"allow_manual_override"`
	// Automatically switch Global Acceleration regions based on device location.
	// Defaults to false when not provided.
	Autoswitch param.Field[bool] `json:"autoswitch"`
}

func (r DevicePolicyDefaultEditParamsGlobalAcceleration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyDefaultEditParamsServiceModeV2 struct {
	// The mode to run the WARP client under.
	Mode param.Field[string] `json:"mode"`
	// The port number when used with proxy mode.
	Port param.Field[float64] `json:"port"`
}

func (r DevicePolicyDefaultEditParamsServiceModeV2) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Virtual network access settings for the device. Both `allowed` and `default` are
// required when configuring `virtual_networks` for the first time; either may be
// omitted when updating an existing configuration.
type DevicePolicyDefaultEditParamsVirtualNetworks struct {
	// List of virtual network IDs the device is allowed to access. When
	// virtual_networks is set, at least one entry is required.
	Allowed param.Field[[]string] `json:"allowed" format:"uuid"`
	// The default virtual network ID. Must be included in the `allowed` list.
	Default param.Field[string] `json:"default" format:"uuid"`
}

func (r DevicePolicyDefaultEditParamsVirtualNetworks) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyDefaultEditResponseEnvelope struct {
	Errors   []shared.ResponseInfo           `json:"errors" api:"required"`
	Messages []shared.ResponseInfo           `json:"messages" api:"required"`
	Result   DevicePolicyDefaultEditResponse `json:"result" api:"required,nullable"`
	// Whether the API call was successful.
	Success DevicePolicyDefaultEditResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    devicePolicyDefaultEditResponseEnvelopeJSON    `json:"-"`
}

// devicePolicyDefaultEditResponseEnvelopeJSON contains the JSON metadata for the
// struct [DevicePolicyDefaultEditResponseEnvelope]
type devicePolicyDefaultEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DevicePolicyDefaultEditResponseEnvelopeSuccess bool

const (
	DevicePolicyDefaultEditResponseEnvelopeSuccessTrue DevicePolicyDefaultEditResponseEnvelopeSuccess = true
)

func (r DevicePolicyDefaultEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DevicePolicyDefaultEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type DevicePolicyDefaultGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type DevicePolicyDefaultGetResponseEnvelope struct {
	Errors   []shared.ResponseInfo          `json:"errors" api:"required"`
	Messages []shared.ResponseInfo          `json:"messages" api:"required"`
	Result   DevicePolicyDefaultGetResponse `json:"result" api:"required,nullable"`
	// Whether the API call was successful.
	Success DevicePolicyDefaultGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    devicePolicyDefaultGetResponseEnvelopeJSON    `json:"-"`
}

// devicePolicyDefaultGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [DevicePolicyDefaultGetResponseEnvelope]
type devicePolicyDefaultGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyDefaultGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyDefaultGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DevicePolicyDefaultGetResponseEnvelopeSuccess bool

const (
	DevicePolicyDefaultGetResponseEnvelopeSuccessTrue DevicePolicyDefaultGetResponseEnvelopeSuccess = true
)

func (r DevicePolicyDefaultGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DevicePolicyDefaultGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
