package wailsapp

import (
	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/domain/launcher"
	"vrchat-tweaker/internal/domain/media"
	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/usecase"
)

// LaunchProfileDTO is the frontend-facing launch profile.
type LaunchProfileDTO struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Arguments string  `json:"arguments"`
	IsDefault bool    `json:"isDefault"`
	CreatedAt *string `json:"createdAt,omitempty"`
	UpdatedAt *string `json:"updatedAt,omitempty"`
}

func toLaunchProfileDTOs(list []*launcher.LaunchProfile) []LaunchProfileDTO {
	out := make([]LaunchProfileDTO, len(list))
	for i, p := range list {
		out[i] = LaunchProfileDTO{
			ID:        p.ID,
			Name:      p.Name,
			Arguments: p.Arguments,
			IsDefault: p.IsDefault,
			CreatedAt: formatRFC3339Ptr(p.CreatedAt),
			UpdatedAt: formatRFC3339Ptr(p.UpdatedAt),
		}
	}
	return out
}

func toLaunchProfile(d LaunchProfileDTO) *launcher.LaunchProfile {
	p := &launcher.LaunchProfile{
		ID:        d.ID,
		Name:      d.Name,
		Arguments: d.Arguments,
		IsDefault: d.IsDefault,
		CreatedAt: parseRFC3339Ptr(d.CreatedAt),
		UpdatedAt: parseRFC3339Ptr(d.UpdatedAt),
	}
	return p
}

// DashboardRejoinDTO is the Instance rejoin button state (no instance key in JSON).
type DashboardRejoinDTO struct {
	PlaySessionID    string `json:"playSessionId"`
	WorldDisplayName string `json:"worldDisplayName"`
}

// DashboardLaunchBlockDTO is the Dashboard launch block (shared profile selector + launch buttons).
type DashboardLaunchBlockDTO struct {
	Profiles          []LaunchProfileDTO  `json:"profiles"`
	SelectedProfileID string              `json:"selectedProfileId"`
	Rejoin            *DashboardRejoinDTO `json:"rejoin"`
}

// EnrichmentParticipantDTO is one participant at screenshot time (display name for UI).
type EnrichmentParticipantDTO struct {
	VRCUserID   string `json:"vrcUserId,omitempty"`
	DisplayName string `json:"displayName"`
}

// ScreenshotDTO is the frontend-facing screenshot.
type ScreenshotDTO struct {
	ID                     string                     `json:"id"`
	FilePath               string                     `json:"filePath"`
	WorldID                string                     `json:"worldId"`
	WorldName              string                     `json:"worldName"`
	AuthorVRCUserID        string                     `json:"authorVrcUserId,omitempty"`
	AuthorDisplayName      string                     `json:"authorDisplayName,omitempty"`
	TakenAt                *string                    `json:"takenAt,omitempty"`
	FileSizeBytes          *int64                     `json:"fileSizeBytes,omitempty"`
	EnrichmentStatus       string                     `json:"enrichmentStatus,omitempty"`
	EnrichmentSkipReason   string                     `json:"enrichmentSkipReason,omitempty"`
	EnrichmentInstanceID   string                     `json:"enrichmentInstanceId,omitempty"`
	EnrichmentParticipants []EnrichmentParticipantDTO `json:"enrichmentParticipants,omitempty"`
}

// ScreenshotSearchDTO is the filter for SearchScreenshots.
type ScreenshotSearchDTO struct {
	WorldID   string `json:"worldId,omitempty"`
	WorldName string `json:"worldName,omitempty"`
	DateFrom  string `json:"dateFrom,omitempty"` // ISO date or datetime
	DateTo    string `json:"dateTo,omitempty"`   // ISO date or datetime
}

// ScreenshotImageDimensionsDTO is the source image size in pixels.
type ScreenshotImageDimensionsDTO struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ScreenshotExportCropDTO is a crop rectangle in source pixels.
type ScreenshotExportCropDTO struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ScreenshotExportOptionsDTO configures gallery image export.
type ScreenshotExportOptionsDTO struct {
	Crop           *ScreenshotExportCropDTO `json:"crop,omitempty"`
	MaxLongEdge    int                      `json:"maxLongEdge"`
	Format         string                   `json:"format"`
	JPEGQuality    int                      `json:"jpegQuality"`
	TargetMaxBytes int64                    `json:"targetMaxBytes"`
	OutputDir      string                   `json:"outputDir,omitempty"`
	AutoMode       bool                     `json:"autoMode"`
}

// ScreenshotExportResultDTO is the outcome of export or estimate.
type ScreenshotExportResultDTO struct {
	OutputPath          string `json:"outputPath,omitempty"`
	Width               int    `json:"width"`
	Height              int    `json:"height"`
	ByteSize            int64  `json:"byteSize"`
	UnadjustedByteSize  int64  `json:"unadjustedByteSize,omitempty"`
	AutoReducedQuality  bool   `json:"autoReducedQuality,omitempty"`
	AutoReducedLongEdge bool   `json:"autoReducedLongEdge,omitempty"`
	JPEGQuality         int    `json:"jpegQuality"`
}

// GalleryAnimationOptionsDTO configures GIF animation encoding.
type GalleryAnimationOptionsDTO struct {
	FrameIntervalMs int  `json:"frameIntervalMs"`
	Loop            bool `json:"loop"`
	MaxLongEdge     int  `json:"maxLongEdge"`
}

// GalleryAnimationResultDTO is the outcome of animation estimate or create.
type GalleryAnimationResultDTO struct {
	OutputPath    string         `json:"outputPath,omitempty"`
	Width         int            `json:"width"`
	Height        int            `json:"height"`
	ByteSize      int64          `json:"byteSize"`
	FrameCount    int            `json:"frameCount"`
	ExceedsXLimit bool           `json:"exceedsXLimit"`
	Screenshot    *ScreenshotDTO `json:"screenshot,omitempty"`
}

func toScreenshotDTOs(list []*media.Screenshot) []ScreenshotDTO {
	out := make([]ScreenshotDTO, len(list))
	for i, s := range list {
		out[i] = *toScreenshotDTO(s)
	}
	return out
}

func toScreenshotDTO(s *media.Screenshot) *ScreenshotDTO {
	if s == nil {
		return nil
	}
	dto := &ScreenshotDTO{
		ID:                   s.ID,
		FilePath:             s.FilePath,
		WorldID:              s.WorldID,
		WorldName:            s.WorldName,
		AuthorVRCUserID:      s.AuthorVRCUserID,
		AuthorDisplayName:    s.AuthorDisplayName,
		EnrichmentStatus:     s.EnrichmentStatus,
		EnrichmentSkipReason: s.EnrichmentSkipReason,
		EnrichmentInstanceID: s.EnrichmentInstanceID,
	}
	if len(s.EnrichmentParticipants) > 0 {
		dto.EnrichmentParticipants = make([]EnrichmentParticipantDTO, len(s.EnrichmentParticipants))
		for i, p := range s.EnrichmentParticipants {
			dto.EnrichmentParticipants[i] = EnrichmentParticipantDTO{
				VRCUserID:   p.VRCUserID,
				DisplayName: p.DisplayName,
			}
		}
	}
	if s.TakenAt != nil {
		dto.TakenAt = formatRFC3339Ptr(s.TakenAt)
	}
	if s.FileSizeBytes != nil {
		v := *s.FileSizeBytes
		dto.FileSizeBytes = &v
	}
	return dto
}

func toScreenshotFilter(d ScreenshotSearchDTO) *media.ScreenshotFilter {
	f := &media.ScreenshotFilter{
		WorldID:   d.WorldID,
		WorldName: d.WorldName,
		FromDate:  parseDateOrRFC3339(d.DateFrom),
		ToDate:    parseDateOrRFC3339(d.DateTo),
	}
	return f
}

// FriendAvatarUsageDTO is aggregated avatar usage for one friend profile tab row.
type FriendAvatarUsageDTO struct {
	AvatarName  string `json:"avatarName"`
	AvatarID    string `json:"avatarId,omitempty"`
	UseCount    int64  `json:"useCount"`
	FirstSeenAt string `json:"firstSeenAt"`
	LastSeenAt  string `json:"lastSeenAt"`
}

func toFriendAvatarUsageDTOs(list []usecase.EnrichedFriendAvatarUsage) []FriendAvatarUsageDTO {
	out := make([]FriendAvatarUsageDTO, len(list))
	for i, row := range list {
		out[i] = FriendAvatarUsageDTO{
			AvatarName:  row.AvatarName,
			AvatarID:    row.AvatarID,
			UseCount:    row.UseCount,
			FirstSeenAt: formatRFC3339(row.FirstSeenAt),
			LastSeenAt:  formatRFC3339(row.LastSeenAt),
		}
	}
	return out
}

// UserEncounterPageDTO is a paginated slice of encounters for the activity log.
type UserEncounterPageDTO struct {
	Items    []UserEncounterDTO `json:"items"`
	Total    int                `json:"total"`
	PageSize int                `json:"pageSize"`
}

// UserEncounterDTO is the frontend-facing encounter (one row = one stay in an instance).
type UserEncounterDTO struct {
	ID                string `json:"id"`
	VRCUserID         string `json:"vrcUserId"`
	DisplayName       string `json:"displayName"`
	InstanceID        string `json:"instanceId"`
	WorldID           string `json:"worldId,omitempty"`
	WorldDisplayName  string `json:"worldDisplayName,omitempty"`
	UserFirstSeenAt   string `json:"userFirstSeenAt,omitempty"`
	UserLastContactAt string `json:"userLastContactAt,omitempty"`
	IsFirstEncounter  bool   `json:"isFirstEncounter"`
	IsListableFriend  bool   `json:"isListableFriend"`
	JoinedAt          string `json:"joinedAt"`
	LeftAt            string `json:"leftAt,omitempty"`
}

func toEncounterDTOsFromContext(list []*activity.EncounterWithContext) []UserEncounterDTO {
	out := make([]UserEncounterDTO, len(list))
	for i, row := range list {
		e := row.Encounter
		dto := UserEncounterDTO{
			ID:               e.ID,
			VRCUserID:        e.VRCUserID,
			DisplayName:      e.DisplayName,
			InstanceID:       e.InstanceID,
			WorldID:          e.WorldID,
			WorldDisplayName: row.WorldDisplayName,
			IsFirstEncounter: row.IsFirstEncounter,
			IsListableFriend: row.IsListableFriend,
			JoinedAt:         formatRFC3339(e.JoinedAt),
		}
		if e.LeftAt != nil {
			dto.LeftAt = formatRFC3339(*e.LeftAt)
		}
		if row.UserFirstSeenAt != nil {
			dto.UserFirstSeenAt = formatRFC3339(*row.UserFirstSeenAt)
		}
		if row.UserLastContactAt != nil {
			dto.UserLastContactAt = formatRFC3339(*row.UserLastContactAt)
		}
		out[i] = dto
	}
	return out
}

// VideoPlaybackDTO is the frontend-facing video playback attempt row.
type VideoPlaybackDTO struct {
	ID               string `json:"id"`
	AttemptedAt      string `json:"attemptedAt"`
	URL              string `json:"url"`
	Outcome          string `json:"outcome"` // "" | "success" | "failure"
	FailureReason    string `json:"failureReason,omitempty"`
	ResolvedURL      string `json:"resolvedUrl,omitempty"`
	WorldID          string `json:"worldId,omitempty"`
	WorldDisplayName string `json:"worldDisplayName,omitempty"`
	CompletedAt      string `json:"completedAt,omitempty"`
}

func toVideoPlaybackDTOs(list []*activity.VideoPlaybackWithContext) []VideoPlaybackDTO {
	out := make([]VideoPlaybackDTO, 0, len(list))
	for _, row := range list {
		if row == nil || row.Attempt == nil {
			continue
		}
		a := row.Attempt
		dto := VideoPlaybackDTO{
			ID:               a.ID,
			AttemptedAt:      formatRFC3339(a.AttemptedAt),
			URL:              a.URL,
			Outcome:          a.Outcome,
			FailureReason:    a.FailureReason,
			ResolvedURL:      a.ResolvedURL,
			WorldID:          a.WorldID,
			WorldDisplayName: row.WorldDisplayName,
		}
		if a.CompletedAt != nil {
			dto.CompletedAt = formatRFC3339(*a.CompletedAt)
		}
		out = append(out, dto)
	}
	return out
}

// UserCacheDTO is the frontend-facing users_cache row for the friends list (user_kind=friend).
type UserCacheDTO struct {
	VRCUserID     string `json:"vrcUserId"`
	DisplayName   string `json:"displayName"`
	Status        string `json:"status"`
	IsFavorite    bool   `json:"isFavorite"`
	LastUpdated   string `json:"lastUpdated"`
	FirstSeenAt   string `json:"firstSeenAt,omitempty"`
	LastContactAt string `json:"lastContactAt,omitempty"`
	// Extended List Friends API fields (see VRChat GET /auth/user/friends).
	Username                    string `json:"username,omitempty"`
	StatusDescription           string `json:"statusDescription,omitempty"`
	State                       string `json:"state,omitempty"`
	CurrentAvatarThumbnailImage string `json:"currentAvatarThumbnailImageUrl,omitempty"`
	UserIcon                    string `json:"userIcon,omitempty"`
	ProfilePicOverrideThumbnail string `json:"profilePicOverrideThumbnail,omitempty"`
	Bio                         string `json:"bio,omitempty"`
	BioLinksJSON                string `json:"bioLinksJson,omitempty"`
	Pronouns                    string `json:"pronouns,omitempty"`
	CurrentAvatarID             string `json:"currentAvatarId,omitempty"`
	CurrentAvatarImageURL       string `json:"currentAvatarImageUrl,omitempty"`
	CurrentAvatarTagsJSON       string `json:"currentAvatarTagsJson,omitempty"`
	DeveloperType               string `json:"developerType,omitempty"`
	FriendKey                   string `json:"friendKey,omitempty"`
	ImageURL                    string `json:"imageUrl,omitempty"`
	LastPlatform                string `json:"lastPlatform,omitempty"`
	Location                    string `json:"location,omitempty"`
	LastLogin                   string `json:"lastLogin,omitempty"`
	LastActivity                string `json:"lastActivity,omitempty"`
	LastMobile                  string `json:"lastMobile,omitempty"`
	Platform                    string `json:"platform,omitempty"`
	ProfilePicOverride          string `json:"profilePicOverride,omitempty"`
	TagsJSON                    string `json:"tagsJson,omitempty"`
}

// UserProfileNavigationDTO is returned by ResolveUserProfileNavigation for routing (friends vs profile view).
type UserProfileNavigationDTO struct {
	User              UserCacheDTO `json:"user"`
	OpenInFriendsView bool         `json:"openInFriendsView"`
	OpenInSelfProfile bool         `json:"openInSelfProfile"`
}

func toUserCacheDTO(f *identity.UserCache) UserCacheDTO {
	if f == nil {
		return UserCacheDTO{}
	}
	dto := UserCacheDTO{
		VRCUserID:                   f.VRCUserID,
		DisplayName:                 f.DisplayName,
		Status:                      f.Status,
		IsFavorite:                  f.IsFavorite,
		LastUpdated:                 formatRFC3339(f.LastUpdated),
		Username:                    f.Username,
		StatusDescription:           f.StatusDescription,
		State:                       f.UserState,
		CurrentAvatarThumbnailImage: f.AvatarThumbnailURL,
		UserIcon:                    f.UserIconURL,
		ProfilePicOverrideThumbnail: f.ProfilePicOverrideThumbnail,
		Bio:                         f.Bio,
		BioLinksJSON:                f.BioLinksJSON,
		Pronouns:                    f.Pronouns,
		CurrentAvatarID:             f.CurrentAvatarID,
		CurrentAvatarImageURL:       f.CurrentAvatarImageURL,
		CurrentAvatarTagsJSON:       f.CurrentAvatarTagsJSON,
		DeveloperType:               f.DeveloperType,
		FriendKey:                   f.FriendKey,
		ImageURL:                    f.ImageURL,
		LastPlatform:                f.LastPlatform,
		Location:                    f.Location,
		LastLogin:                   f.LastLogin,
		LastActivity:                f.LastActivity,
		LastMobile:                  f.LastMobile,
		Platform:                    f.Platform,
		ProfilePicOverride:          f.ProfilePicOverride,
		TagsJSON:                    f.TagsJSON,
	}
	if f.FirstSeenAt != nil {
		dto.FirstSeenAt = formatRFC3339(*f.FirstSeenAt)
	}
	if f.LastContactAt != nil {
		dto.LastContactAt = formatRFC3339(*f.LastContactAt)
	}
	return dto
}

func toUserCacheDTOs(list []*identity.UserCache) []UserCacheDTO {
	out := make([]UserCacheDTO, len(list))
	for i, f := range list {
		out[i] = toUserCacheDTO(f)
	}
	return out
}

// LoginResultDTO is the result of a login attempt.
// PlaintextToken is a one-time token the frontend must immediately wrap with Web Crypto
// and persist via PersistWrappedCredential. It must not be stored or logged.
// Over the Wails IPC bridge the field is JSON in cleartext, but that channel is local
// to the app process (not sent over the network).
type LoginResultDTO struct {
	OK             bool   `json:"ok"`
	Error          string `json:"error,omitempty"`
	PlaintextToken string `json:"plaintextToken,omitempty"`
}

// VRChatCurrentUserDTO is non-sensitive profile fields from GET /auth/user for the settings UI.
type VRChatCurrentUserDTO struct {
	ID                             string `json:"id"`
	DisplayName                    string `json:"displayName"`
	Username                       string `json:"username"`
	Status                         string `json:"status"`
	StatusDescription              string `json:"statusDescription"`
	State                          string `json:"state"`
	CurrentAvatarThumbnailImageURL string `json:"currentAvatarThumbnailImageUrl"`
	UserIcon                       string `json:"userIcon"`
	ProfilePicOverrideThumbnail    string `json:"profilePicOverrideThumbnail"`
}

// VRChatConfigDTO is the frontend-facing VRChat config.json.
type VRChatConfigDTO struct {
	CameraResWidth           int                                `json:"cameraResWidth"`
	CameraResHeight          int                                `json:"cameraResHeight"`
	ScreenshotResWidth       int                                `json:"screenshotResWidth"`
	ScreenshotResHeight      int                                `json:"screenshotResHeight"`
	PictureOutputFolder      string                             `json:"pictureOutputFolder"`
	PictureOutputSplitByDate *bool                              `json:"pictureOutputSplitByDate"`
	FPVSteadycamFOV          int                                `json:"fpvSteadycamFov"`
	CacheDirectory           string                             `json:"cacheDirectory"`
	CacheSize                int                                `json:"cacheSize"`
	CacheExpiryDelay         int                                `json:"cacheExpiryDelay"`
	DisableRichPresence      *bool                              `json:"disableRichPresence"`
	ParticleLimiter          usecase.ParticleLimiterSettingsDTO `json:"particleLimiter"`
	ParticleSave             usecase.ParticleLimiterSaveDTO     `json:"particleSave"`
}

func toVRChatConfigDTO(cfg *vrchatconfig.VRChatConfig) VRChatConfigDTO {
	if cfg == nil {
		return VRChatConfigDTO{}
	}
	return VRChatConfigDTO{
		CameraResWidth:           cfg.CameraResWidth,
		CameraResHeight:          cfg.CameraResHeight,
		ScreenshotResWidth:       cfg.ScreenshotResWidth,
		ScreenshotResHeight:      cfg.ScreenshotResHeight,
		PictureOutputFolder:      cfg.PictureOutputFolder,
		PictureOutputSplitByDate: cfg.PictureOutputSplitByDate,
		FPVSteadycamFOV:          cfg.FPVSteadycamFOV,
		CacheDirectory:           cfg.CacheDirectory,
		CacheSize:                cfg.CacheSize,
		CacheExpiryDelay:         cfg.CacheExpiryDelay,
		DisableRichPresence:      cfg.DisableRichPresence,
		// ParticleLimiter filled by GetVRChatConfig
	}
}

// WorldVisitDTO is one local play session visit to a world.
type WorldVisitDTO struct {
	PlaySessionID string `json:"playSessionId"`
	StartedAt     string `json:"startedAt"`
	EndedAt       string `json:"endedAt,omitempty"`
	DurationSec   *int   `json:"durationSec,omitempty"`
	InstanceID    string `json:"instanceId"`
}

// WorldDetailDTO is the frontend-facing world detail payload.
type WorldDetailDTO struct {
	WorldID        string          `json:"worldId"`
	DisplayName    string          `json:"displayName"`
	Description    string          `json:"description"`
	Tags           []string        `json:"tags"`
	ThumbnailURL   string          `json:"thumbnailUrl,omitempty"`
	LastVisitedAt  string          `json:"lastVisitedAt,omitempty"`
	Visits         []WorldVisitDTO `json:"visits"`
	MetadataStatus string          `json:"metadataStatus"`
}

func toWorldVisitDTOs(sessions []*activity.PlaySession) []WorldVisitDTO {
	out := make([]WorldVisitDTO, 0, len(sessions))
	for _, s := range sessions {
		if s == nil {
			continue
		}
		dto := WorldVisitDTO{
			PlaySessionID: s.ID,
			StartedAt:     formatRFC3339(s.StartTime),
			InstanceID:    s.InstanceID,
			DurationSec:   s.DurationSec,
		}
		if s.EndTime != nil {
			dto.EndedAt = formatRFC3339(*s.EndTime)
		}
		out = append(out, dto)
	}
	return out
}

func fromVRChatConfigDTO(d VRChatConfigDTO) *vrchatconfig.VRChatConfig {
	return &vrchatconfig.VRChatConfig{
		CameraResWidth:           d.CameraResWidth,
		CameraResHeight:          d.CameraResHeight,
		ScreenshotResWidth:       d.ScreenshotResWidth,
		ScreenshotResHeight:      d.ScreenshotResHeight,
		PictureOutputFolder:      d.PictureOutputFolder,
		PictureOutputSplitByDate: d.PictureOutputSplitByDate,
		FPVSteadycamFOV:          d.FPVSteadycamFOV,
		CacheDirectory:           d.CacheDirectory,
		CacheSize:                d.CacheSize,
		CacheExpiryDelay:         d.CacheExpiryDelay,
		DisableRichPresence:      d.DisableRichPresence,
	}
}
