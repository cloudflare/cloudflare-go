// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

// DevicePolicyCustomService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDevicePolicyCustomService] method instead.
type DevicePolicyCustomService struct {
	Options         []option.RequestOption
	Excludes        *DevicePolicyCustomExcludeService
	Includes        *DevicePolicyCustomIncludeService
	FallbackDomains *DevicePolicyCustomFallbackDomainService
}

// NewDevicePolicyCustomService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDevicePolicyCustomService(opts ...option.RequestOption) (r *DevicePolicyCustomService) {
	r = &DevicePolicyCustomService{}
	r.Options = opts
	r.Excludes = NewDevicePolicyCustomExcludeService(opts...)
	r.Includes = NewDevicePolicyCustomIncludeService(opts...)
	r.FallbackDomains = NewDevicePolicyCustomFallbackDomainService(opts...)
	return
}

// Creates a device settings profile to be applied to certain devices matching the
// criteria.
func (r *DevicePolicyCustomService) New(ctx context.Context, params DevicePolicyCustomNewParams, opts ...option.RequestOption) (res *SettingsPolicy, err error) {
	var env DevicePolicyCustomNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Fetches a list of the device settings profiles for an account.
func (r *DevicePolicyCustomService) List(ctx context.Context, params DevicePolicyCustomListParams, opts ...option.RequestOption) (res *pagination.SinglePage[SettingsPolicy], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policies", params.AccountID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Fetches a list of the device settings profiles for an account.
func (r *DevicePolicyCustomService) ListAutoPaging(ctx context.Context, params DevicePolicyCustomListParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[SettingsPolicy] {
	return pagination.NewSinglePageAutoPager(r.List(ctx, params, opts...))
}

// Deletes a device settings profile and fetches a list of the remaining profiles
// for an account.
func (r *DevicePolicyCustomService) Delete(ctx context.Context, policyID string, body DevicePolicyCustomDeleteParams, opts ...option.RequestOption) (res *pagination.SinglePage[SettingsPolicy], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy/%s", body.AccountID, policyID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodDelete, path, nil, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Deletes a device settings profile and fetches a list of the remaining profiles
// for an account.
func (r *DevicePolicyCustomService) DeleteAutoPaging(ctx context.Context, policyID string, body DevicePolicyCustomDeleteParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[SettingsPolicy] {
	return pagination.NewSinglePageAutoPager(r.Delete(ctx, policyID, body, opts...))
}

// Updates a configured device settings profile.
func (r *DevicePolicyCustomService) Edit(ctx context.Context, policyID string, params DevicePolicyCustomEditParams, opts ...option.RequestOption) (res *SettingsPolicy, err error) {
	var env DevicePolicyCustomEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy/%s", params.AccountID, policyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Fetches a device settings profile by ID.
func (r *DevicePolicyCustomService) Get(ctx context.Context, policyID string, query DevicePolicyCustomGetParams, opts ...option.RequestOption) (res *SettingsPolicy, err error) {
	var env DevicePolicyCustomGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/devices/policy/%s", query.AccountID, policyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type DevicePolicyCustomNewParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The name of the device settings profile.
	Name param.Field[string] `json:"name" api:"required"`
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
	// Browser extension proxy settings. Required when profile_type is
	// browser_extension and invalid for WARP profiles.
	BrowserExtensionConfig param.Field[DevicePolicyCustomNewParamsBrowserExtensionConfig] `json:"browser_extension_config"`
	// Turn on the captive portal after the specified amount of time.
	CaptivePortal param.Field[float64] `json:"captive_portal"`
	// Whether the policy is the account default. WARP group profiles cannot set this
	// field.
	Default param.Field[bool] `json:"default"`
	// A description of the policy.
	Description param.Field[string] `json:"description"`
	// If the `dns_server` field of a fallback domain is not present, the client will
	// fall back to a best guess of the default/system DNS resolvers unless this policy
	// option is set to `true`.
	DisableAutoFallback param.Field[bool] `json:"disable_auto_fallback"`
	// List of DNS search suffixes to apply to clients. Suffixes are evaluated in
	// order. Use an empty array to clear.
	DNSSearchSuffixes param.Field[[]DevicePolicyCustomNewParamsDNSSearchSuffix] `json:"dns_search_suffixes"`
	// Determines whether the WARP client can silently reauthenticate the user with
	// device credentials (Microsoft Entra) instead of prompting for browser-based
	// reauthentication.
	EnableDeviceCredentialAuthentication param.Field[bool] `json:"enable_device_credential_authentication"`
	// Determines whether NetBIOS over TCP/IP (NetBT) is enabled on the WARP tunnel
	// interface. (Windows only). NetBT is disabled by default for security reasons.
	EnableNetbt param.Field[bool] `json:"enable_netbt"`
	// Whether the policy will be applied to matching devices.
	Enabled param.Field[bool] `json:"enabled"`
	// List of routes excluded in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Exclude param.Field[[]SplitTunnelExcludeUnionParam] `json:"exclude"`
	// Whether to add Microsoft IPs to Split Tunnel exclusions.
	ExcludeOfficeIPs param.Field[bool]                                        `json:"exclude_office_ips"`
	FallbackDomains  param.Field[[]DevicePolicyCustomNewParamsFallbackDomain] `json:"fallback_domains"`
	// Global Acceleration settings for China. When configured, WARP clients connect to
	// the Global Accelerator addresses instead of the default ones. Please contact
	// your account representative to enable this feature on your account. See
	// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
	GlobalAcceleration param.Field[DevicePolicyCustomNewParamsGlobalAcceleration] `json:"global_acceleration"`
	// List of routes included in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Include param.Field[[]SplitTunnelIncludeUnionParam] `json:"include"`
	// The amount of time in minutes a user is allowed access to their LAN. A value of
	// 0 will allow LAN access until the next WARP reconnection, such as a reboot or a
	// laptop waking from sleep. Set to null to unset.
	LANAllowMinutes param.Field[float64] `json:"lan_allow_minutes"`
	// The size of the subnet for the local access network. Set to null to unset.
	LANAllowSubnetSize param.Field[float64] `json:"lan_allow_subnet_size"`
	// The wirefilter expression to match devices. Available values: "identity.email",
	// "identity.groups.id", "identity.groups.name", "identity.groups.email",
	// "identity.service_token_uuid", "identity.saml_attributes", "network", "os.name",
	// "os.version", "device.tags".
	Match param.Field[string] `json:"match"`
	// The precedence of the policy. Lower values indicate higher precedence. Policies
	// will be evaluated in ascending order of this field.
	Precedence param.Field[float64] `json:"precedence"`
	// The client type to which the device settings profile applies. This field is set
	// when the profile is created, cannot be changed, and is ignored on updates.
	ProfileType param.Field[DevicePolicyCustomNewParamsProfileType] `json:"profile_type"`
	// Determines if the operating system will register WARP's local interface IP with
	// your on-premises DNS server.
	RegisterInterfaceIPWithDNS param.Field[bool] `json:"register_interface_ip_with_dns"`
	// Determines whether the WARP client indicates to SCCM that it is inside a VPN
	// boundary. (Windows only).
	SccmVpnBoundarySupport param.Field[bool]                                     `json:"sccm_vpn_boundary_support"`
	ServiceModeV2          param.Field[DevicePolicyCustomNewParamsServiceModeV2] `json:"service_mode_v2"`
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
	// Virtual network access settings for the device.
	VirtualNetworks param.Field[DevicePolicyCustomNewParamsVirtualNetworks] `json:"virtual_networks"`
}

func (r DevicePolicyCustomNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Browser extension proxy settings. Required when profile_type is
// browser_extension and invalid for WARP profiles.
type DevicePolicyCustomNewParamsBrowserExtensionConfig struct {
	// Whether the user may disable the browser extension proxy.
	ProxyControl param.Field[DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControl] `json:"proxy_control" api:"required"`
	// Whether the browser extension proxy is active.
	ProxyEnabled param.Field[bool] `json:"proxy_enabled" api:"required"`
}

func (r DevicePolicyCustomNewParamsBrowserExtensionConfig) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the user may disable the browser extension proxy.
type DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControl string

const (
	DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControlUnlocked DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControl = "unlocked"
	DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControlLocked   DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControl = "locked"
)

func (r DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControl) IsKnown() bool {
	switch r {
	case DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControlUnlocked, DevicePolicyCustomNewParamsBrowserExtensionConfigProxyControlLocked:
		return true
	}
	return false
}

type DevicePolicyCustomNewParamsDNSSearchSuffix struct {
	// The DNS search suffix to append when resolving short hostnames.
	Suffix param.Field[string] `json:"suffix" api:"required"`
	// A description of the DNS search suffix.
	Description param.Field[string] `json:"description"`
}

func (r DevicePolicyCustomNewParamsDNSSearchSuffix) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyCustomNewParamsFallbackDomain struct {
	// The domain suffix to match when resolving locally.
	Suffix param.Field[string] `json:"suffix" api:"required"`
	// A description of the fallback domain, displayed in the client UI. Null is
	// treated as an empty description.
	Description param.Field[string] `json:"description"`
	// A list of IP addresses to handle domain resolution. Null is treated as an empty
	// list.
	DNSServer param.Field[[]string] `json:"dns_server"`
}

func (r DevicePolicyCustomNewParamsFallbackDomain) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Global Acceleration settings for China. When configured, WARP clients connect to
// the Global Accelerator addresses instead of the default ones. Please contact
// your account representative to enable this feature on your account. See
// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
type DevicePolicyCustomNewParamsGlobalAcceleration struct {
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

func (r DevicePolicyCustomNewParamsGlobalAcceleration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The client type to which the device settings profile applies. This field is set
// when the profile is created, cannot be changed, and is ignored on updates.
type DevicePolicyCustomNewParamsProfileType string

const (
	DevicePolicyCustomNewParamsProfileTypeWARP             DevicePolicyCustomNewParamsProfileType = "warp"
	DevicePolicyCustomNewParamsProfileTypeBrowserExtension DevicePolicyCustomNewParamsProfileType = "browser_extension"
)

func (r DevicePolicyCustomNewParamsProfileType) IsKnown() bool {
	switch r {
	case DevicePolicyCustomNewParamsProfileTypeWARP, DevicePolicyCustomNewParamsProfileTypeBrowserExtension:
		return true
	}
	return false
}

type DevicePolicyCustomNewParamsServiceModeV2 struct {
	// The mode to run the WARP client under.
	Mode param.Field[string] `json:"mode"`
	// The port number when used with proxy mode.
	Port param.Field[float64] `json:"port"`
}

func (r DevicePolicyCustomNewParamsServiceModeV2) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Virtual network access settings for the device.
type DevicePolicyCustomNewParamsVirtualNetworks struct {
	// List of virtual network IDs the device is allowed to access. When
	// virtual_networks is set, at least one entry is required.
	Allowed param.Field[[]string] `json:"allowed" api:"required" format:"uuid"`
	// The default virtual network ID. Must be included in the `allowed` list.
	Default param.Field[string] `json:"default" api:"required" format:"uuid"`
}

func (r DevicePolicyCustomNewParamsVirtualNetworks) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyCustomNewResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   SettingsPolicy        `json:"result" api:"required,nullable"`
	// Whether the API call was successful.
	Success DevicePolicyCustomNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    devicePolicyCustomNewResponseEnvelopeJSON    `json:"-"`
}

// devicePolicyCustomNewResponseEnvelopeJSON contains the JSON metadata for the
// struct [DevicePolicyCustomNewResponseEnvelope]
type devicePolicyCustomNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyCustomNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyCustomNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DevicePolicyCustomNewResponseEnvelopeSuccess bool

const (
	DevicePolicyCustomNewResponseEnvelopeSuccessTrue DevicePolicyCustomNewResponseEnvelopeSuccess = true
)

func (r DevicePolicyCustomNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DevicePolicyCustomNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type DevicePolicyCustomListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Filter profiles by client type. When omitted, only WARP profiles are returned.
	ProfileType param.Field[DevicePolicyCustomListParamsProfileType] `query:"profile_type"`
}

// URLQuery serializes [DevicePolicyCustomListParams]'s query parameters as
// `url.Values`.
func (r DevicePolicyCustomListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Filter profiles by client type. When omitted, only WARP profiles are returned.
type DevicePolicyCustomListParamsProfileType string

const (
	DevicePolicyCustomListParamsProfileTypeWARP             DevicePolicyCustomListParamsProfileType = "warp"
	DevicePolicyCustomListParamsProfileTypeBrowserExtension DevicePolicyCustomListParamsProfileType = "browser_extension"
)

func (r DevicePolicyCustomListParamsProfileType) IsKnown() bool {
	switch r {
	case DevicePolicyCustomListParamsProfileTypeWARP, DevicePolicyCustomListParamsProfileTypeBrowserExtension:
		return true
	}
	return false
}

type DevicePolicyCustomDeleteParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type DevicePolicyCustomEditParams struct {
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
	// Browser extension proxy settings. Required when profile_type is
	// browser_extension and invalid for WARP profiles.
	BrowserExtensionConfig param.Field[DevicePolicyCustomEditParamsBrowserExtensionConfig] `json:"browser_extension_config"`
	// Turn on the captive portal after the specified amount of time.
	CaptivePortal param.Field[float64] `json:"captive_portal"`
	// Whether the policy is the account default. WARP group profiles cannot set this
	// field.
	Default param.Field[bool] `json:"default"`
	// A description of the profile. Set to null to unset.
	Description param.Field[string] `json:"description"`
	// If the `dns_server` field of a fallback domain is not present, the client will
	// fall back to a best guess of the default/system DNS resolvers unless this policy
	// option is set to `true`.
	DisableAutoFallback param.Field[bool] `json:"disable_auto_fallback"`
	// List of DNS search suffixes to apply to clients. Suffixes are evaluated in
	// order. Use an empty array to clear.
	DNSSearchSuffixes param.Field[[]DevicePolicyCustomEditParamsDNSSearchSuffix] `json:"dns_search_suffixes"`
	// Determines whether the WARP client can silently reauthenticate the user with
	// device credentials (Microsoft Entra) instead of prompting for browser-based
	// reauthentication.
	EnableDeviceCredentialAuthentication param.Field[bool] `json:"enable_device_credential_authentication"`
	// Determines whether NetBIOS over TCP/IP (NetBT) is enabled on the WARP tunnel
	// interface. (Windows only). NetBT is disabled by default for security reasons.
	EnableNetbt param.Field[bool] `json:"enable_netbt"`
	// Whether the policy will be applied to matching devices.
	Enabled param.Field[bool] `json:"enabled"`
	// List of routes excluded in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Exclude param.Field[[]SplitTunnelExcludeUnionParam] `json:"exclude"`
	// Whether to add Microsoft IPs to Split Tunnel exclusions.
	ExcludeOfficeIPs param.Field[bool] `json:"exclude_office_ips"`
	// Global Acceleration settings for China. When configured, WARP clients connect to
	// the Global Accelerator addresses instead of the default ones. Please contact
	// your account representative to enable this feature on your account. See
	// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
	GlobalAcceleration param.Field[DevicePolicyCustomEditParamsGlobalAcceleration] `json:"global_acceleration"`
	// List of routes included in the WARP client's tunnel. Both 'exclude' and
	// 'include' cannot be set in the same request.
	Include param.Field[[]SplitTunnelIncludeUnionParam] `json:"include"`
	// The amount of time in minutes a user is allowed access to their LAN. A value of
	// 0 will allow LAN access until the next WARP reconnection, such as a reboot or a
	// laptop waking from sleep. Set to null to unset.
	LANAllowMinutes param.Field[float64] `json:"lan_allow_minutes"`
	// The size of the subnet for the local access network. Set to null to unset.
	LANAllowSubnetSize param.Field[float64] `json:"lan_allow_subnet_size"`
	// The wirefilter expression to match devices. Available values: "identity.email",
	// "identity.groups.id", "identity.groups.name", "identity.groups.email",
	// "identity.service_token_uuid", "identity.saml_attributes", "network", "os.name",
	// "os.version", "device.tags".
	Match param.Field[string] `json:"match"`
	// The name of the device settings profile.
	Name param.Field[string] `json:"name"`
	// The precedence of the policy. Lower values indicate higher precedence. Policies
	// will be evaluated in ascending order of this field.
	Precedence param.Field[float64] `json:"precedence"`
	// The client type to which the device settings profile applies. This field is set
	// when the profile is created, cannot be changed, and is ignored on updates.
	ProfileType param.Field[DevicePolicyCustomEditParamsProfileType] `json:"profile_type"`
	// Determines if the operating system will register WARP's local interface IP with
	// your on-premises DNS server.
	RegisterInterfaceIPWithDNS param.Field[bool] `json:"register_interface_ip_with_dns"`
	// Determines whether the WARP client indicates to SCCM that it is inside a VPN
	// boundary. (Windows only).
	SccmVpnBoundarySupport param.Field[bool]                                      `json:"sccm_vpn_boundary_support"`
	ServiceModeV2          param.Field[DevicePolicyCustomEditParamsServiceModeV2] `json:"service_mode_v2"`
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
	VirtualNetworks param.Field[DevicePolicyCustomEditParamsVirtualNetworks] `json:"virtual_networks"`
}

func (r DevicePolicyCustomEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Browser extension proxy settings. Required when profile_type is
// browser_extension and invalid for WARP profiles.
type DevicePolicyCustomEditParamsBrowserExtensionConfig struct {
	// Whether the user may disable the browser extension proxy.
	ProxyControl param.Field[DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControl] `json:"proxy_control" api:"required"`
	// Whether the browser extension proxy is active.
	ProxyEnabled param.Field[bool] `json:"proxy_enabled" api:"required"`
}

func (r DevicePolicyCustomEditParamsBrowserExtensionConfig) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Whether the user may disable the browser extension proxy.
type DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControl string

const (
	DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControlUnlocked DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControl = "unlocked"
	DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControlLocked   DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControl = "locked"
)

func (r DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControl) IsKnown() bool {
	switch r {
	case DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControlUnlocked, DevicePolicyCustomEditParamsBrowserExtensionConfigProxyControlLocked:
		return true
	}
	return false
}

type DevicePolicyCustomEditParamsDNSSearchSuffix struct {
	// The DNS search suffix to append when resolving short hostnames.
	Suffix param.Field[string] `json:"suffix" api:"required"`
	// A description of the DNS search suffix.
	Description param.Field[string] `json:"description"`
}

func (r DevicePolicyCustomEditParamsDNSSearchSuffix) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Global Acceleration settings for China. When configured, WARP clients connect to
// the Global Accelerator addresses instead of the default ones. Please contact
// your account representative to enable this feature on your account. See
// https://developers.cloudflare.com/china-network/concepts/global-acceleration/.
type DevicePolicyCustomEditParamsGlobalAcceleration struct {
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

func (r DevicePolicyCustomEditParamsGlobalAcceleration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The client type to which the device settings profile applies. This field is set
// when the profile is created, cannot be changed, and is ignored on updates.
type DevicePolicyCustomEditParamsProfileType string

const (
	DevicePolicyCustomEditParamsProfileTypeWARP             DevicePolicyCustomEditParamsProfileType = "warp"
	DevicePolicyCustomEditParamsProfileTypeBrowserExtension DevicePolicyCustomEditParamsProfileType = "browser_extension"
)

func (r DevicePolicyCustomEditParamsProfileType) IsKnown() bool {
	switch r {
	case DevicePolicyCustomEditParamsProfileTypeWARP, DevicePolicyCustomEditParamsProfileTypeBrowserExtension:
		return true
	}
	return false
}

type DevicePolicyCustomEditParamsServiceModeV2 struct {
	// The mode to run the WARP client under.
	Mode param.Field[string] `json:"mode"`
	// The port number when used with proxy mode.
	Port param.Field[float64] `json:"port"`
}

func (r DevicePolicyCustomEditParamsServiceModeV2) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Virtual network access settings for the device. Both `allowed` and `default` are
// required when configuring `virtual_networks` for the first time; either may be
// omitted when updating an existing configuration.
type DevicePolicyCustomEditParamsVirtualNetworks struct {
	// List of virtual network IDs the device is allowed to access. When
	// virtual_networks is set, at least one entry is required.
	Allowed param.Field[[]string] `json:"allowed" format:"uuid"`
	// The default virtual network ID. Must be included in the `allowed` list.
	Default param.Field[string] `json:"default" format:"uuid"`
}

func (r DevicePolicyCustomEditParamsVirtualNetworks) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DevicePolicyCustomEditResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   SettingsPolicy        `json:"result" api:"required,nullable"`
	// Whether the API call was successful.
	Success DevicePolicyCustomEditResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    devicePolicyCustomEditResponseEnvelopeJSON    `json:"-"`
}

// devicePolicyCustomEditResponseEnvelopeJSON contains the JSON metadata for the
// struct [DevicePolicyCustomEditResponseEnvelope]
type devicePolicyCustomEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyCustomEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyCustomEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DevicePolicyCustomEditResponseEnvelopeSuccess bool

const (
	DevicePolicyCustomEditResponseEnvelopeSuccessTrue DevicePolicyCustomEditResponseEnvelopeSuccess = true
)

func (r DevicePolicyCustomEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DevicePolicyCustomEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type DevicePolicyCustomGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type DevicePolicyCustomGetResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   SettingsPolicy        `json:"result" api:"required,nullable"`
	// Whether the API call was successful.
	Success DevicePolicyCustomGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    devicePolicyCustomGetResponseEnvelopeJSON    `json:"-"`
}

// devicePolicyCustomGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [DevicePolicyCustomGetResponseEnvelope]
type devicePolicyCustomGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DevicePolicyCustomGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r devicePolicyCustomGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DevicePolicyCustomGetResponseEnvelopeSuccess bool

const (
	DevicePolicyCustomGetResponseEnvelopeSuccessTrue DevicePolicyCustomGetResponseEnvelopeSuccess = true
)

func (r DevicePolicyCustomGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DevicePolicyCustomGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
