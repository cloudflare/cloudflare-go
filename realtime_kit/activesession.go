// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package realtime_kit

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
)

// ActiveSessionService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewActiveSessionService] method instead.
type ActiveSessionService struct {
	Options []option.RequestOption
}

// NewActiveSessionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewActiveSessionService(opts ...option.RequestOption) (r *ActiveSessionService) {
	r = &ActiveSessionService{}
	r.Options = opts
	return
}

// Creates a new poll in an active session for the given meeting ID.
func (r *ActiveSessionService) NewPoll(ctx context.Context, appID string, meetingID string, params ActiveSessionNewPollParams, opts ...option.RequestOption) (res *ActiveSessionNewPollResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session/poll", params.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns details of an ongoing active session for the given meeting ID.
func (r *ActiveSessionService) GetActiveSession(ctx context.Context, appID string, meetingID string, query ActiveSessionGetActiveSessionParams, opts ...option.RequestOption) (res *ActiveSessionGetActiveSessionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session", query.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Kicks all participants from an active session for the given meeting ID and ends
// the session. Participants in connected breakout rooms are kicked as well.
func (r *ActiveSessionService) KickAllParticipants(ctx context.Context, appID string, meetingID string, body ActiveSessionKickAllParticipantsParams, opts ...option.RequestOption) (res *ActiveSessionKickAllParticipantsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session/kick-all", body.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Kicks one or more participants from an active session using their participant
// IDs. Every connection of each participant is removed from the session.
func (r *ActiveSessionService) KickParticipants(ctx context.Context, appID string, meetingID string, params ActiveSessionKickParticipantsParams, opts ...option.RequestOption) (res *ActiveSessionKickParticipantsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session/kick", params.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Mutes the microphone of all participants of an active session for the given
// meeting ID.
func (r *ActiveSessionService) MuteAllParticipants(ctx context.Context, appID string, meetingID string, params ActiveSessionMuteAllParticipantsParams, opts ...option.RequestOption) (res *ActiveSessionMuteAllParticipantsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session/mute-all", params.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Mutes the microphone of one or more participants of an active session using
// their participant IDs.
func (r *ActiveSessionService) MuteParticipants(ctx context.Context, appID string, meetingID string, params ActiveSessionMuteParticipantsParams, opts ...option.RequestOption) (res *ActiveSessionMuteParticipantsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	if meetingID == "" {
		err = errors.New("missing required meeting_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/realtime/kit/%s/meetings/%s/active-session/mute", params.AccountID, appID, meetingID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type ActiveSessionNewPollResponse struct {
	Data    ActiveSessionNewPollResponseData `json:"data"`
	Success bool                             `json:"success"`
	JSON    activeSessionNewPollResponseJSON `json:"-"`
}

// activeSessionNewPollResponseJSON contains the JSON metadata for the struct
// [ActiveSessionNewPollResponse]
type activeSessionNewPollResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionNewPollResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionNewPollResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionNewPollResponseData struct {
	Action string                               `json:"action"`
	Poll   ActiveSessionNewPollResponseDataPoll `json:"poll"`
	JSON   activeSessionNewPollResponseDataJSON `json:"-"`
}

// activeSessionNewPollResponseDataJSON contains the JSON metadata for the struct
// [ActiveSessionNewPollResponseData]
type activeSessionNewPollResponseDataJSON struct {
	Action      apijson.Field
	Poll        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionNewPollResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionNewPollResponseDataJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionNewPollResponseDataPoll struct {
	// ID of the poll
	ID string `json:"id" api:"required"`
	// Answer options
	Options []ActiveSessionNewPollResponseDataPollOption `json:"options" api:"required"`
	// Question asked by the poll
	Question  string                                   `json:"question" api:"required"`
	Anonymous bool                                     `json:"anonymous"`
	CreatedBy string                                   `json:"created_by"`
	HideVotes bool                                     `json:"hide_votes"`
	Voted     []string                                 `json:"voted"`
	JSON      activeSessionNewPollResponseDataPollJSON `json:"-"`
}

// activeSessionNewPollResponseDataPollJSON contains the JSON metadata for the
// struct [ActiveSessionNewPollResponseDataPoll]
type activeSessionNewPollResponseDataPollJSON struct {
	ID          apijson.Field
	Options     apijson.Field
	Question    apijson.Field
	Anonymous   apijson.Field
	CreatedBy   apijson.Field
	HideVotes   apijson.Field
	Voted       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionNewPollResponseDataPoll) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionNewPollResponseDataPollJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionNewPollResponseDataPollOption struct {
	Count float64 `json:"count" api:"required"`
	// Text of the answer option
	Text  string                                            `json:"text" api:"required"`
	Votes []ActiveSessionNewPollResponseDataPollOptionsVote `json:"votes" api:"required"`
	JSON  activeSessionNewPollResponseDataPollOptionJSON    `json:"-"`
}

// activeSessionNewPollResponseDataPollOptionJSON contains the JSON metadata for
// the struct [ActiveSessionNewPollResponseDataPollOption]
type activeSessionNewPollResponseDataPollOptionJSON struct {
	Count       apijson.Field
	Text        apijson.Field
	Votes       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionNewPollResponseDataPollOption) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionNewPollResponseDataPollOptionJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionNewPollResponseDataPollOptionsVote struct {
	ID   string                                              `json:"id" api:"required"`
	Name string                                              `json:"name" api:"required"`
	JSON activeSessionNewPollResponseDataPollOptionsVoteJSON `json:"-"`
}

// activeSessionNewPollResponseDataPollOptionsVoteJSON contains the JSON metadata
// for the struct [ActiveSessionNewPollResponseDataPollOptionsVote]
type activeSessionNewPollResponseDataPollOptionsVoteJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionNewPollResponseDataPollOptionsVote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionNewPollResponseDataPollOptionsVoteJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionGetActiveSessionResponse struct {
	Data    ActiveSessionGetActiveSessionResponseData `json:"data"`
	Success bool                                      `json:"success"`
	JSON    activeSessionGetActiveSessionResponseJSON `json:"-"`
}

// activeSessionGetActiveSessionResponseJSON contains the JSON metadata for the
// struct [ActiveSessionGetActiveSessionResponse]
type activeSessionGetActiveSessionResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionGetActiveSessionResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionGetActiveSessionResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionGetActiveSessionResponseData struct {
	// ID of the session
	ID string `json:"id" api:"required"`
	// ID of the meeting this session is associated with. In the case of V2 meetings,
	// it is always a UUID. In V1 meetings, it is a room name of the form
	// `abcdef-ghijkl`
	AssociatedID string `json:"associated_id" api:"required"`
	// timestamp when session created
	CreatedAt string `json:"created_at" api:"required"`
	// number of participants currently in the session
	LiveParticipants float64 `json:"live_participants" api:"required"`
	// number of maximum participants that were in the session
	MaxConcurrentParticipants float64 `json:"max_concurrent_participants" api:"required"`
	// Title of the meeting this session belongs to
	MeetingDisplayName string `json:"meeting_display_name" api:"required"`
	// number of minutes consumed since the session started
	MinutesConsumed float64 `json:"minutes_consumed" api:"required"`
	// App id that hosted this session
	OrganizationID string `json:"organization_id" api:"required"`
	// timestamp when session started
	StartedAt string `json:"started_at" api:"required"`
	// current status of session
	Status ActiveSessionGetActiveSessionResponseDataStatus `json:"status" api:"required"`
	// type of session
	Type ActiveSessionGetActiveSessionResponseDataType `json:"type" api:"required"`
	// timestamp when session was last updated
	UpdatedAt     string        `json:"updated_at" api:"required"`
	BreakoutRooms []interface{} `json:"breakout_rooms"`
	// timestamp when session ended
	EndedAt string                                        `json:"ended_at" api:"nullable"`
	JSON    activeSessionGetActiveSessionResponseDataJSON `json:"-"`
}

// activeSessionGetActiveSessionResponseDataJSON contains the JSON metadata for the
// struct [ActiveSessionGetActiveSessionResponseData]
type activeSessionGetActiveSessionResponseDataJSON struct {
	ID                        apijson.Field
	AssociatedID              apijson.Field
	CreatedAt                 apijson.Field
	LiveParticipants          apijson.Field
	MaxConcurrentParticipants apijson.Field
	MeetingDisplayName        apijson.Field
	MinutesConsumed           apijson.Field
	OrganizationID            apijson.Field
	StartedAt                 apijson.Field
	Status                    apijson.Field
	Type                      apijson.Field
	UpdatedAt                 apijson.Field
	BreakoutRooms             apijson.Field
	EndedAt                   apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ActiveSessionGetActiveSessionResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionGetActiveSessionResponseDataJSON) RawJSON() string {
	return r.raw
}

// current status of session
type ActiveSessionGetActiveSessionResponseDataStatus string

const (
	ActiveSessionGetActiveSessionResponseDataStatusLive  ActiveSessionGetActiveSessionResponseDataStatus = "LIVE"
	ActiveSessionGetActiveSessionResponseDataStatusEnded ActiveSessionGetActiveSessionResponseDataStatus = "ENDED"
)

func (r ActiveSessionGetActiveSessionResponseDataStatus) IsKnown() bool {
	switch r {
	case ActiveSessionGetActiveSessionResponseDataStatusLive, ActiveSessionGetActiveSessionResponseDataStatusEnded:
		return true
	}
	return false
}

// type of session
type ActiveSessionGetActiveSessionResponseDataType string

const (
	ActiveSessionGetActiveSessionResponseDataTypeMeeting     ActiveSessionGetActiveSessionResponseDataType = "meeting"
	ActiveSessionGetActiveSessionResponseDataTypeLivestream  ActiveSessionGetActiveSessionResponseDataType = "livestream"
	ActiveSessionGetActiveSessionResponseDataTypeParticipant ActiveSessionGetActiveSessionResponseDataType = "participant"
)

func (r ActiveSessionGetActiveSessionResponseDataType) IsKnown() bool {
	switch r {
	case ActiveSessionGetActiveSessionResponseDataTypeMeeting, ActiveSessionGetActiveSessionResponseDataTypeLivestream, ActiveSessionGetActiveSessionResponseDataTypeParticipant:
		return true
	}
	return false
}

type ActiveSessionKickAllParticipantsResponse struct {
	Data    ActiveSessionKickAllParticipantsResponseData `json:"data"`
	Success bool                                         `json:"success"`
	JSON    activeSessionKickAllParticipantsResponseJSON `json:"-"`
}

// activeSessionKickAllParticipantsResponseJSON contains the JSON metadata for the
// struct [ActiveSessionKickAllParticipantsResponse]
type activeSessionKickAllParticipantsResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionKickAllParticipantsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionKickAllParticipantsResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionKickAllParticipantsResponseData struct {
	Action ActiveSessionKickAllParticipantsResponseDataAction `json:"action"`
	// Number of connections (peers) that were in the session when it was ended.
	KickedParticipantsCount float64                                          `json:"kicked_participants_count"`
	JSON                    activeSessionKickAllParticipantsResponseDataJSON `json:"-"`
}

// activeSessionKickAllParticipantsResponseDataJSON contains the JSON metadata for
// the struct [ActiveSessionKickAllParticipantsResponseData]
type activeSessionKickAllParticipantsResponseDataJSON struct {
	Action                  apijson.Field
	KickedParticipantsCount apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *ActiveSessionKickAllParticipantsResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionKickAllParticipantsResponseDataJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionKickAllParticipantsResponseDataAction string

const (
	ActiveSessionKickAllParticipantsResponseDataActionKickAll ActiveSessionKickAllParticipantsResponseDataAction = "kick-all"
)

func (r ActiveSessionKickAllParticipantsResponseDataAction) IsKnown() bool {
	switch r {
	case ActiveSessionKickAllParticipantsResponseDataActionKickAll:
		return true
	}
	return false
}

type ActiveSessionKickParticipantsResponse struct {
	Data    ActiveSessionKickParticipantsResponseData `json:"data"`
	Success bool                                      `json:"success"`
	JSON    activeSessionKickParticipantsResponseJSON `json:"-"`
}

// activeSessionKickParticipantsResponseJSON contains the JSON metadata for the
// struct [ActiveSessionKickParticipantsResponse]
type activeSessionKickParticipantsResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionKickParticipantsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionKickParticipantsResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionKickParticipantsResponseData struct {
	Action ActiveSessionKickParticipantsResponseDataAction `json:"action"`
	// Participants the kick was requested for.
	Participants []ActiveSessionKickParticipantsResponseDataParticipant `json:"participants"`
	JSON         activeSessionKickParticipantsResponseDataJSON          `json:"-"`
}

// activeSessionKickParticipantsResponseDataJSON contains the JSON metadata for the
// struct [ActiveSessionKickParticipantsResponseData]
type activeSessionKickParticipantsResponseDataJSON struct {
	Action       apijson.Field
	Participants apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ActiveSessionKickParticipantsResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionKickParticipantsResponseDataJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionKickParticipantsResponseDataAction string

const (
	ActiveSessionKickParticipantsResponseDataActionKick ActiveSessionKickParticipantsResponseDataAction = "kick"
)

func (r ActiveSessionKickParticipantsResponseDataAction) IsKnown() bool {
	switch r {
	case ActiveSessionKickParticipantsResponseDataActionKick:
		return true
	}
	return false
}

type ActiveSessionKickParticipantsResponseDataParticipant struct {
	// ID of the participant
	ID   string                                                   `json:"id" api:"required"`
	JSON activeSessionKickParticipantsResponseDataParticipantJSON `json:"-"`
}

// activeSessionKickParticipantsResponseDataParticipantJSON contains the JSON
// metadata for the struct [ActiveSessionKickParticipantsResponseDataParticipant]
type activeSessionKickParticipantsResponseDataParticipantJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionKickParticipantsResponseDataParticipant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionKickParticipantsResponseDataParticipantJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionMuteAllParticipantsResponse struct {
	Data    ActiveSessionMuteAllParticipantsResponseData `json:"data"`
	Success bool                                         `json:"success"`
	JSON    activeSessionMuteAllParticipantsResponseJSON `json:"-"`
}

// activeSessionMuteAllParticipantsResponseJSON contains the JSON metadata for the
// struct [ActiveSessionMuteAllParticipantsResponse]
type activeSessionMuteAllParticipantsResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionMuteAllParticipantsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionMuteAllParticipantsResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionMuteAllParticipantsResponseData struct {
	Action ActiveSessionMuteAllParticipantsResponseDataAction `json:"action"`
	// Number of connections (peers) whose microphone was unmuted and has been muted by
	// this request.
	MutedParticipantsCount float64                                          `json:"muted_participants_count"`
	JSON                   activeSessionMuteAllParticipantsResponseDataJSON `json:"-"`
}

// activeSessionMuteAllParticipantsResponseDataJSON contains the JSON metadata for
// the struct [ActiveSessionMuteAllParticipantsResponseData]
type activeSessionMuteAllParticipantsResponseDataJSON struct {
	Action                 apijson.Field
	MutedParticipantsCount apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *ActiveSessionMuteAllParticipantsResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionMuteAllParticipantsResponseDataJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionMuteAllParticipantsResponseDataAction string

const (
	ActiveSessionMuteAllParticipantsResponseDataActionMuteAll ActiveSessionMuteAllParticipantsResponseDataAction = "mute-all"
)

func (r ActiveSessionMuteAllParticipantsResponseDataAction) IsKnown() bool {
	switch r {
	case ActiveSessionMuteAllParticipantsResponseDataActionMuteAll:
		return true
	}
	return false
}

type ActiveSessionMuteParticipantsResponse struct {
	Data    ActiveSessionMuteParticipantsResponseData `json:"data"`
	Success bool                                      `json:"success"`
	JSON    activeSessionMuteParticipantsResponseJSON `json:"-"`
}

// activeSessionMuteParticipantsResponseJSON contains the JSON metadata for the
// struct [ActiveSessionMuteParticipantsResponse]
type activeSessionMuteParticipantsResponseJSON struct {
	Data        apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionMuteParticipantsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionMuteParticipantsResponseJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionMuteParticipantsResponseData struct {
	Action ActiveSessionMuteParticipantsResponseDataAction `json:"action"`
	// Participants the mute was requested for.
	Participants []ActiveSessionMuteParticipantsResponseDataParticipant `json:"participants"`
	JSON         activeSessionMuteParticipantsResponseDataJSON          `json:"-"`
}

// activeSessionMuteParticipantsResponseDataJSON contains the JSON metadata for the
// struct [ActiveSessionMuteParticipantsResponseData]
type activeSessionMuteParticipantsResponseDataJSON struct {
	Action       apijson.Field
	Participants apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ActiveSessionMuteParticipantsResponseData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionMuteParticipantsResponseDataJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionMuteParticipantsResponseDataAction string

const (
	ActiveSessionMuteParticipantsResponseDataActionMute ActiveSessionMuteParticipantsResponseDataAction = "mute"
)

func (r ActiveSessionMuteParticipantsResponseDataAction) IsKnown() bool {
	switch r {
	case ActiveSessionMuteParticipantsResponseDataActionMute:
		return true
	}
	return false
}

type ActiveSessionMuteParticipantsResponseDataParticipant struct {
	// ID of the participant
	ID   string                                                   `json:"id" api:"required"`
	JSON activeSessionMuteParticipantsResponseDataParticipantJSON `json:"-"`
}

// activeSessionMuteParticipantsResponseDataParticipantJSON contains the JSON
// metadata for the struct [ActiveSessionMuteParticipantsResponseDataParticipant]
type activeSessionMuteParticipantsResponseDataParticipantJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveSessionMuteParticipantsResponseDataParticipant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeSessionMuteParticipantsResponseDataParticipantJSON) RawJSON() string {
	return r.raw
}

type ActiveSessionNewPollParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Different options for the question
	Options param.Field[[]string] `json:"options" api:"required"`
	// Question of the poll
	Question param.Field[string] `json:"question" api:"required"`
	// if voters on a poll are anonymous
	Anonymous param.Field[bool] `json:"anonymous"`
	// if votes on an option are visible before a person votes
	HideVotes param.Field[bool] `json:"hide_votes"`
}

func (r ActiveSessionNewPollParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ActiveSessionGetActiveSessionParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ActiveSessionKickAllParticipantsParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ActiveSessionKickParticipantsParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// IDs of the participants to kick, as returned when the participants were added to
	// the meeting.
	ParticipantIDs param.Field[[]string] `json:"participant_ids" api:"required" format:"uuid"`
}

func (r ActiveSessionKickParticipantsParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ActiveSessionMuteAllParticipantsParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// This field is ignored. Muted participants can unmute themselves if their preset
	// allows them to produce audio.
	AllowUnmute param.Field[bool] `json:"allow_unmute"`
}

func (r ActiveSessionMuteAllParticipantsParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ActiveSessionMuteParticipantsParams struct {
	// The account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// IDs of the participants to mute, as returned when the participants were added to
	// the meeting.
	ParticipantIDs param.Field[[]string] `json:"participant_ids" api:"required"`
}

func (r ActiveSessionMuteParticipantsParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
