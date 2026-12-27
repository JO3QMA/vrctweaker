package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
	"vrchat-tweaker/internal/pkg/pathutil"

	"github.com/google/uuid"
	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
)

const activityLogCheckpointKey = "activity_log_checkpoint"

// activityPurgedBeforeKey stores the cutoff of the last successful retention purge (UTC RFC3339).
// Log events strictly before this instant are not persisted again, so re-reading an old
// output_log does not recreate rows RotateEncounters already removed.
const activityPurgedBeforeKey = "activity_purged_before"

// ActivityLogFileCheckpoint is per-output_log ingest progress.
type ActivityLogFileCheckpoint struct {
	ByteOffset     int64  `json:"byteOffset"`
	VRChatLineTime string `json:"vrChatLineTime,omitempty"`
}

// ActivityLogCheckpoint is persisted JSON in app_settings for incremental log ingest.
type ActivityLogCheckpoint struct {
	WatchPath string `json:"watchPath"`
	// Legacy single-file fields; migrated into Files on read.
	File           string                               `json:"file,omitempty"`
	ByteOffset     int64                                `json:"byteOffset,omitempty"`
	VRChatLineTime string                               `json:"vrChatLineTime,omitempty"`
	Files          map[string]ActivityLogFileCheckpoint `json:"files,omitempty"`
}

// NormalizeFiles migrates legacy single-file checkpoint fields into Files.
func (c *ActivityLogCheckpoint) NormalizeFiles() {
	if c == nil {
		return
	}
	if c.Files == nil {
		c.Files = make(map[string]ActivityLogFileCheckpoint)
	}
	if c.File != "" {
		if _, ok := c.Files[c.File]; !ok {
			c.Files[c.File] = ActivityLogFileCheckpoint{
				ByteOffset:     c.ByteOffset,
				VRChatLineTime: c.VRChatLineTime,
			}
		}
		c.File = ""
		c.ByteOffset = 0
		c.VRChatLineTime = ""
	}
}

// FileCheckpoint returns the checkpoint for a log file path.
func (c *ActivityLogCheckpoint) FileCheckpoint(path string) (ActivityLogFileCheckpoint, bool) {
	if c == nil {
		return ActivityLogFileCheckpoint{}, false
	}
	c.NormalizeFiles()
	if fc, ok := c.Files[path]; ok {
		return fc, true
	}
	if key, ok := activityLogCheckpointKeyForPath(c.Files, path); ok {
		return c.Files[key], true
	}
	return ActivityLogFileCheckpoint{}, false
}

// SetFileCheckpoint updates the checkpoint for one log file.
func (c *ActivityLogCheckpoint) SetFileCheckpoint(path string, fc ActivityLogFileCheckpoint) {
	c.NormalizeFiles()
	if _, ok := c.Files[path]; ok {
		c.Files[path] = fc
		return
	}
	if key, ok := activityLogCheckpointKeyForPath(c.Files, path); ok {
		c.Files[key] = fc
		return
	}
	c.Files[path] = fc
}

func mergeActivityLogFileCheckpoint(a, b ActivityLogFileCheckpoint) ActivityLogFileCheckpoint {
	out := a
	if b.ByteOffset > out.ByteOffset {
		out.ByteOffset = b.ByteOffset
	}
	if b.VRChatLineTime > out.VRChatLineTime {
		out.VRChatLineTime = b.VRChatLineTime
	}
	return out
}

func (c *ActivityLogCheckpoint) dedupeEqualFileKeys() {
	if c == nil || len(c.Files) < 2 {
		return
	}
	keys := make([]string, 0, len(c.Files))
	for k := range c.Files {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys); i++ {
		ki := keys[i]
		fc, ok := c.Files[ki]
		if !ok {
			continue
		}
		for j := i + 1; j < len(keys); j++ {
			kj := keys[j]
			other, ok := c.Files[kj]
			if !ok {
				continue
			}
			if !pathutil.Equal(ki, kj) {
				continue
			}
			fc = mergeActivityLogFileCheckpoint(fc, other)
			delete(c.Files, kj)
		}
		c.Files[ki] = fc
	}
}

func activityLogCheckpointKeyForPath(files map[string]ActivityLogFileCheckpoint, path string) (string, bool) {
	for key := range files {
		if pathutil.Equal(key, path) {
			return key, true
		}
	}
	return "", false
}

func parseDateRange(fromISO, toISO string) (from, to time.Time, err error) {
	from, err = activity.ParseLocalDateISO(fromISO)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	toDay, err := activity.ParseLocalDateISO(toISO)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	// Inclusive toISO: range ends at the start of the next local calendar day (exclusive).
	to = activity.StartOfNextLocalCalendarDay(toDay)
	return from, to, nil
}

// ActivityUseCase handles log parsing, play sessions, and user encounters.
type ActivityUseCase struct {
	playRepo         playSessionRepo
	encounterRepo    userEncounterRepo
	settingsRepo     appSettingsRepo
	userCacheRepo    userCacheRepo
	worldRepo        worldInfoRepo
	videoRepo        videoPlaybackRepo
	friendAvatarRepo friendAvatarObservationRepo
	checkpointMu     sync.Mutex

	// purgedMu guards the in-memory copy of activity_purged_before.
	// Settings I/O happens outside this lock.
	purgedMu     sync.Mutex
	purgedLoaded bool
	purgedBefore time.Time
}

// NewActivityUseCase creates a new ActivityUseCase.
func NewActivityUseCase(
	playRepo playSessionRepo,
	encounterRepo userEncounterRepo,
	settingsRepo appSettingsRepo,
	userCacheRepo userCacheRepo,
	worldRepo worldInfoRepo,
) *ActivityUseCase {
	return &ActivityUseCase{
		playRepo:      playRepo,
		encounterRepo: encounterRepo,
		settingsRepo:  settingsRepo,
		userCacheRepo: userCacheRepo,
		worldRepo:     worldRepo,
	}
}

// WithVideoPlaybackRepo attaches the video playback history repository.
func (uc *ActivityUseCase) WithVideoPlaybackRepo(r videoPlaybackRepo) *ActivityUseCase {
	uc.videoRepo = r
	return uc
}

// WithFriendAvatarObservationRepo enables log-derived friend avatar usage persistence.
func (uc *ActivityUseCase) WithFriendAvatarObservationRepo(r friendAvatarObservationRepo) *ActivityUseCase {
	uc.friendAvatarRepo = r
	return uc
}

// ListEncounters returns user encounters with optional filter.
func (uc *ActivityUseCase) ListEncounters(ctx context.Context, filter *activity.EncounterFilter) ([]*activity.UserEncounter, error) {
	return uc.encounterRepo.List(ctx, filter)
}

// ListEncountersWithContext returns encounters joined with user/world cache for the UI.
func (uc *ActivityUseCase) ListEncountersWithContext(ctx context.Context, filter *activity.EncounterFilter) ([]*activity.EncounterWithContext, error) {
	rows, err := uc.encounterRepo.ListWithContext(ctx, filter)
	if err != nil {
		return nil, err
	}
	return uc.enrichEncounterRows(ctx, rows)
}

// ListEncountersWithContextPage returns one page of encounters and the total matching count.
func (uc *ActivityUseCase) ListEncountersWithContextPage(ctx context.Context, filter *activity.EncounterFilter) ([]*activity.EncounterWithContext, int, error) {
	countFilter := filter
	if filter != nil {
		cp := *filter
		cp.Limit = 0
		cp.Offset = 0
		countFilter = &cp
	}
	total, err := uc.encounterRepo.CountMatching(ctx, countFilter)
	if err != nil {
		return nil, 0, err
	}
	rows, err := uc.ListEncountersWithContext(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (uc *ActivityUseCase) enrichEncounterRows(ctx context.Context, rows []*activity.EncounterWithContext) ([]*activity.EncounterWithContext, error) {
	if uc.worldRepo == nil {
		return rows, nil
	}
	for _, row := range rows {
		enc := row.Encounter
		if row.WorldDisplayName != "" {
			continue
		}
		wid := enc.WorldID
		if wid == "" {
			wid = activity.WorldIDFromInstanceKey(enc.InstanceID)
		}
		if wid == "" {
			continue
		}
		wi, err := uc.worldRepo.GetByWorldID(ctx, wid)
		if err != nil || wi == nil || wi.DisplayName == "" {
			continue
		}
		row.WorldDisplayName = wi.DisplayName
	}
	return rows, nil
}

// ApplyCommand executes a fine-grained activity ingest command from SessionCorrelator.
func (uc *ActivityUseCase) ApplyCommand(ctx context.Context, logSource string, cmd any) error {
	if cmd == nil {
		return nil
	}
	at, apply, ok := activityCommandApply(uc, cmd)
	if !ok {
		return nil
	}
	purged, err := uc.activityEventPurged(ctx, at)
	if err != nil {
		return err
	}
	if purged {
		return nil
	}
	return apply(ctx, logSource)
}

// activityCommandTime reports the log-line time of cmd.
// ok is false for nil and for values that are not activity ingest commands.
func activityCommandTime(cmd any) (time.Time, bool) {
	at, _, ok := activityCommandApply(nil, cmd)
	return at, ok
}

// activityCommandApply is the only type switch for ingest commands. Timestamp
// extraction and persistence share it, so a new command cannot skip the purge gate.
func activityCommandApply(uc *ActivityUseCase, cmd any) (time.Time, func(context.Context, string) error, bool) {
	switch c := cmd.(type) {
	case activity.EndPlaySessionCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.EndPlaySession(ctx, logSource, c.At)
		}, true
	case activity.StartPlaySessionCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.StartPlaySession(ctx, logSource, c.InstanceID, c.At)
		}, true
	case activity.CloseOpenEncountersAtCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.CloseOpenEncountersAt(ctx, logSource, c.At)
		}, true
	case activity.RecordEncounterJoinCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.RecordEncounterAt(ctx, logSource, c.VRCUserID, c.DisplayName, activity.EncounterActionJoin, c.InstanceID, c.WorldID, c.At)
		}, true
	case activity.RecordEncounterLeaveCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.RecordEncounterAt(ctx, logSource, c.VRCUserID, c.DisplayName, activity.EncounterActionLeave, c.InstanceID, c.WorldID, c.At)
		}, true
	case activity.UpsertWorldVisitCmd:
		return c.At, func(ctx context.Context, _ string) error {
			return uc.UpsertWorldVisit(ctx, c.WorldID, c.At)
		}, true
	case activity.UpsertWorldRoomNameCmd:
		return c.At, func(ctx context.Context, _ string) error {
			return uc.UpsertWorldRoomName(ctx, c.WorldID, c.RoomName, c.At)
		}, true
	case activity.RecordVideoPlaybackAttemptCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.RecordVideoPlaybackAttempt(ctx, logSource, c.URL, c.WorldID, c.At)
		}, true
	case activity.CompleteVideoPlaybackFailureCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.CompleteVideoPlaybackFailure(ctx, logSource, c.URL, c.FailureReason, c.At)
		}, true
	case activity.CompleteVideoPlaybackSuccessCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.CompleteVideoPlaybackSuccess(ctx, logSource, c.URL, c.ResolvedURL, c.At)
		}, true
	case activity.RecordFriendAvatarSwitchCmd:
		return c.At, func(ctx context.Context, logSource string) error {
			return uc.RecordFriendAvatarSwitchAt(ctx, logSource, c.VRCUserID, c.DisplayName, c.AvatarName, c.InstanceID, c.WorldID, c.At)
		}, true
	default:
		return time.Time{}, nil, false
	}
}

// activityEventPurged reports whether at is strictly before the last retention purge cutoff.
// Before the first successful purge the watermark is empty and events are persisted.
// The cutoff is cached after the first successful read. A failed read is not cached.
func (uc *ActivityUseCase) activityEventPurged(ctx context.Context, at time.Time) (bool, error) {
	if at.IsZero() {
		return false, nil
	}
	if cutoff, ok := uc.cachedPurgedBefore(); ok {
		return !cutoff.IsZero() && at.Before(cutoff), nil
	}
	raw, err := uc.settingsRepo.Get(ctx, activityPurgedBeforeKey)
	if err != nil {
		return false, err
	}
	var cutoff time.Time
	if raw != "" {
		cutoff, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return false, fmt.Errorf("parse activity retention watermark: %w", err)
		}
	}
	cutoff = uc.storePurgedBeforeIfUnset(cutoff)
	return !cutoff.IsZero() && at.Before(cutoff), nil
}

func (uc *ActivityUseCase) cachedPurgedBefore() (time.Time, bool) {
	uc.purgedMu.Lock()
	defer uc.purgedMu.Unlock()
	if !uc.purgedLoaded {
		return time.Time{}, false
	}
	return uc.purgedBefore, true
}

// storePurgedBeforeIfUnset keeps a cutoff written by rememberActivityPurgedBefore
// while this read was in flight.
func (uc *ActivityUseCase) storePurgedBeforeIfUnset(cutoff time.Time) time.Time {
	uc.purgedMu.Lock()
	defer uc.purgedMu.Unlock()
	if uc.purgedLoaded {
		return uc.purgedBefore
	}
	uc.purgedBefore = cutoff
	uc.purgedLoaded = true
	return cutoff
}

// RecordFriendAvatarSwitchAt persists one avatar switch observation from output_log.
func (uc *ActivityUseCase) RecordFriendAvatarSwitchAt(ctx context.Context, logSource, vrcUserID, displayName, avatarName, instanceID, worldID string, at time.Time) error {
	if uc.friendAvatarRepo == nil || avatarName == "" || displayName == "" {
		return nil
	}
	uid := strings.TrimSpace(vrcUserID)
	if uid == "" {
		return nil
	}
	return uc.friendAvatarRepo.Save(ctx, &activity.FriendAvatarObservation{
		ID:            uuid.New().String(),
		VRCUserID:     uid,
		DisplayName:   displayName,
		AvatarName:    avatarName,
		InstanceID:    instanceID,
		WorldID:       worldID,
		LogSourcePath: logSource,
		ObservedAt:    at,
	})
}

// ListFriendAvatarUsageByVRCUserID returns aggregated avatar usage for a friend profile tab.
func (uc *ActivityUseCase) ListFriendAvatarUsageByVRCUserID(ctx context.Context, vrcUserID string) ([]*activity.FriendAvatarUsageSummary, error) {
	if uc.friendAvatarRepo == nil {
		return []*activity.FriendAvatarUsageSummary{}, nil
	}
	vrcUserID = strings.TrimSpace(vrcUserID)
	if vrcUserID == "" {
		return []*activity.FriendAvatarUsageSummary{}, nil
	}
	rows, err := uc.friendAvatarRepo.ListUsageSummariesByVRCUserID(ctx, vrcUserID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []*activity.FriendAvatarUsageSummary{}, nil
	}
	return rows, nil
}

// RecordEncounter saves a join/leave event (uses current time).
func (uc *ActivityUseCase) RecordEncounter(ctx context.Context, vrcUserID, displayName, action, instanceID string) error {
	return uc.RecordEncounterAt(ctx, "", vrcUserID, displayName, action, instanceID, "", time.Now().UTC())
}

// RecordEncounterAt records a join as a new open stay or a leave as closing the user's open stay.
func (uc *ActivityUseCase) RecordEncounterAt(ctx context.Context, logSource, vrcUserID, displayName, action, instanceID, worldID string, at time.Time) error {
	wid := worldID
	if wid == "" && instanceID != "" {
		wid = activity.WorldIDFromInstanceKey(instanceID)
	}
	switch action {
	case activity.EncounterActionJoin:
		existing, err := uc.encounterRepo.FindByVRCUserIDAndJoinedAt(ctx, vrcUserID, at)
		if err != nil {
			return err
		}
		if existing != nil {
			patch := &activity.UserEncounter{
				ID:          existing.ID,
				VRCUserID:   existing.VRCUserID,
				DisplayName: displayName,
				InstanceID:  instanceID,
				WorldID:     wid,
				JoinedAt:    existing.JoinedAt,
				LeftAt:      existing.LeftAt,
			}
			if patchErr := uc.encounterRepo.UpdateEncounter(ctx, patch); patchErr != nil {
				return patchErr
			}
		} else {
			e := &activity.UserEncounter{
				ID:            uuid.New().String(),
				VRCUserID:     vrcUserID,
				DisplayName:   displayName,
				InstanceID:    instanceID,
				WorldID:       wid,
				LogSourcePath: logSource,
				JoinedAt:      at,
				LeftAt:        nil,
			}
			if err := uc.encounterRepo.Save(ctx, e); err != nil {
				return err
			}
		}
	case activity.EncounterActionLeave:
		if _, err := uc.encounterRepo.CloseEncounterLeave(ctx, vrcUserID, instanceID, at); err != nil {
			return err
		}
	default:
		return nil
	}
	if uc.userCacheRepo != nil && vrcUserID != "" {
		existing, err := uc.userCacheRepo.GetByVRCUserID(ctx, vrcUserID)
		if err != nil {
			return err
		}
		if existing == nil {
			existing = &identity.UserCache{VRCUserID: vrcUserID, UserKind: identity.UserKindContact}
		}
		existing.MergeFromLog(displayName, at)
		if err := uc.userCacheRepo.Save(ctx, existing); err != nil {
			return err
		}
	}
	return nil
}

// GetActivityLogCheckpoint loads the last processed log position.
func (uc *ActivityUseCase) GetActivityLogCheckpoint(ctx context.Context) (*ActivityLogCheckpoint, error) {
	uc.checkpointMu.Lock()
	defer uc.checkpointMu.Unlock()
	return uc.getActivityLogCheckpointLocked(ctx)
}

func (uc *ActivityUseCase) getActivityLogCheckpointLocked(ctx context.Context) (*ActivityLogCheckpoint, error) {
	raw, err := uc.settingsRepo.Get(ctx, activityLogCheckpointKey)
	if err != nil || raw == "" {
		return nil, nil
	}
	var c ActivityLogCheckpoint
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, err
	}
	c.NormalizeFiles()
	c.dedupeEqualFileKeys()
	return &c, nil
}

// SetActivityLogFileCheckpoint updates one file entry in the checkpoint map.
func (uc *ActivityUseCase) SetActivityLogFileCheckpoint(ctx context.Context, watchPath, filePath string, byteOffset int64, vrChatLineTime string) error {
	uc.checkpointMu.Lock()
	defer uc.checkpointMu.Unlock()
	cp, err := uc.getActivityLogCheckpointLocked(ctx)
	if err != nil {
		return err
	}
	if cp == nil {
		cp = &ActivityLogCheckpoint{WatchPath: watchPath}
	}
	cp.WatchPath = watchPath
	cp.SetFileCheckpoint(filePath, ActivityLogFileCheckpoint{
		ByteOffset:     byteOffset,
		VRChatLineTime: vrChatLineTime,
	})
	return uc.setActivityLogCheckpointLocked(ctx, cp)
}

// SetActivityLogCheckpoint persists the last processed log position.
func (uc *ActivityUseCase) SetActivityLogCheckpoint(ctx context.Context, c *ActivityLogCheckpoint) error {
	uc.checkpointMu.Lock()
	defer uc.checkpointMu.Unlock()
	return uc.setActivityLogCheckpointLocked(ctx, c)
}

func (uc *ActivityUseCase) setActivityLogCheckpointLocked(ctx context.Context, c *ActivityLogCheckpoint) error {
	if c == nil {
		return uc.settingsRepo.Set(ctx, activityLogCheckpointKey, "")
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return uc.settingsRepo.Set(ctx, activityLogCheckpointKey, string(b))
}

// ListPlaySessions returns play sessions in the time range.
func (uc *ActivityUseCase) ListPlaySessions(ctx context.Context, from, to time.Time) ([]*activity.PlaySession, error) {
	return uc.playRepo.List(ctx, from, to)
}

// ListWorldVisits returns local play sessions for the given world, newest first.
func (uc *ActivityUseCase) ListWorldVisits(ctx context.Context, worldID string) ([]*activity.PlaySession, error) {
	if uc.playRepo == nil {
		return []*activity.PlaySession{}, nil
	}
	list, err := uc.playRepo.ListByWorldID(ctx, worldID)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return []*activity.PlaySession{}, nil
	}
	return list, nil
}

// GetRejoinTarget returns the latest play session suitable for Instance rejoin, or nil when none.
func (uc *ActivityUseCase) GetRejoinTarget(ctx context.Context) (*RejoinTarget, error) {
	s, err := uc.playRepo.FindLatestWithInstanceID(ctx)
	if err != nil || s == nil {
		return nil, err
	}
	return uc.rejoinTargetFromPlaySession(ctx, s), nil
}

// ResolveRejoinTarget validates playSessionID is still the current Rejoin target and returns it.
func (uc *ActivityUseCase) ResolveRejoinTarget(ctx context.Context, playSessionID string) (*RejoinTarget, error) {
	playSessionID = strings.TrimSpace(playSessionID)
	if playSessionID == "" {
		return nil, fmt.Errorf("play session id is required")
	}
	s, err := uc.playRepo.GetByID(ctx, playSessionID)
	if err != nil {
		return nil, err
	}
	if s == nil || strings.TrimSpace(s.InstanceID) == "" {
		return nil, fmt.Errorf("rejoin target not found")
	}
	latest, err := uc.playRepo.FindLatestWithInstanceID(ctx)
	if err != nil {
		return nil, err
	}
	if latest == nil || latest.ID != playSessionID {
		return nil, fmt.Errorf("rejoin target changed")
	}
	return uc.rejoinTargetFromPlaySession(ctx, s), nil
}

func (uc *ActivityUseCase) rejoinTargetFromPlaySession(ctx context.Context, s *activity.PlaySession) *RejoinTarget {
	target := &RejoinTarget{
		PlaySessionID: s.ID,
		InstanceID:    s.InstanceID,
	}
	if uc.worldRepo == nil {
		return target
	}
	wid := activity.WorldIDFromInstanceKey(s.InstanceID)
	if wid == "" {
		return target
	}
	wi, err := uc.worldRepo.GetByWorldID(ctx, wid)
	if err != nil {
		log.Printf("activity: get world info for %s: %v", wid, err)
		return target
	}
	if wi == nil {
		return target
	}
	target.WorldDisplayName = wi.DisplayName
	return target
}

// SavePlaySession persists a play session.
func (uc *ActivityUseCase) SavePlaySession(ctx context.Context, s *activity.PlaySession) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	return uc.playRepo.Save(ctx, s)
}

// StartPlaySession creates a new play session with the given start time.
func (uc *ActivityUseCase) StartPlaySession(ctx context.Context, logSource, instanceID string, startedAt time.Time) error {
	s := &activity.PlaySession{
		ID:            uuid.New().String(),
		StartTime:     startedAt,
		EndTime:       nil,
		InstanceID:    instanceID,
		LogSourcePath: logSource,
	}
	return uc.playRepo.Save(ctx, s)
}

// EndPlaySession closes the open session for the given log source.
func (uc *ActivityUseCase) EndPlaySession(ctx context.Context, logSource string, endedAt time.Time) error {
	open, err := uc.playRepo.FindOpenForLogSource(ctx, logSource)
	if err != nil || open == nil {
		return err
	}
	return uc.closePlaySessionAt(ctx, open, endedAt)
}

// CloseOpenEncountersAt sets left_at on open encounter rows for one log source.
func (uc *ActivityUseCase) CloseOpenEncountersAt(ctx context.Context, logSource string, at time.Time) error {
	if at.IsZero() {
		return nil
	}
	_, err := uc.encounterRepo.CloseOpenEncountersAtForLogSource(ctx, logSource, at)
	return err
}

// FinalizeOpenActivityForLogSource closes open play sessions and encounters for one log source.
func (uc *ActivityUseCase) FinalizeOpenActivityForLogSource(ctx context.Context, logSource string, lastLine time.Time) error {
	if err := uc.CloseOpenPlaySessionAtLastLogLine(ctx, logSource, lastLine); err != nil {
		return err
	}
	return uc.CloseOpenEncountersAt(ctx, logSource, lastLine)
}

// FinalizeAllOpenActivity closes all open play sessions and encounters at lastLine (VRChat exit).
func (uc *ActivityUseCase) FinalizeAllOpenActivity(ctx context.Context, lastLine time.Time) error {
	if lastLine.IsZero() {
		return nil
	}
	opens, err := uc.playRepo.FindAllWithoutEndTime(ctx)
	if err != nil {
		return err
	}
	for _, open := range opens {
		if closeErr := uc.closePlaySessionAt(ctx, open, lastLine); closeErr != nil {
			return closeErr
		}
	}
	_, err = uc.encounterRepo.CloseOpenEncountersAt(ctx, lastLine)
	return err
}

// CloseOpenPlaySessionAtLastLogLine closes the open play session for logSource at lastLine.
func (uc *ActivityUseCase) CloseOpenPlaySessionAtLastLogLine(ctx context.Context, logSource string, lastLine time.Time) error {
	if lastLine.IsZero() {
		return nil
	}
	open, err := uc.playRepo.FindOpenForLogSource(ctx, logSource)
	if err != nil || open == nil {
		return err
	}
	return uc.closePlaySessionAt(ctx, open, lastLine)
}

func (uc *ActivityUseCase) closePlaySessionAt(ctx context.Context, open *activity.PlaySession, lastLine time.Time) error {
	if open == nil || lastLine.IsZero() {
		return nil
	}
	if lastLine.Before(open.StartTime) {
		return nil
	}
	if activity.SameLocalCalendarDay(open.StartTime, lastLine) {
		dur := int(lastLine.Sub(open.StartTime).Seconds())
		open.EndTime = &lastLine
		open.DurationSec = &dur
		return uc.playRepo.Save(ctx, open)
	}
	cur := open.StartTime
	id := open.ID
	logSource := open.LogSourcePath
	instanceID := open.InstanceID
	for {
		if activity.SameLocalCalendarDay(cur, lastLine) {
			dur := int(lastLine.Sub(cur).Seconds())
			s := &activity.PlaySession{
				ID:            id,
				StartTime:     cur,
				EndTime:       &lastLine,
				DurationSec:   &dur,
				InstanceID:    instanceID,
				LogSourcePath: logSource,
			}
			return uc.playRepo.Save(ctx, s)
		}
		segEnd := activity.EndOfLocalCalendarDay(cur)
		next := activity.StartOfNextLocalCalendarDay(cur)
		if !next.After(cur) {
			// Defensive: never persist another segment when the calendar cursor cannot advance.
			dur := int(lastLine.Sub(cur).Seconds())
			s := &activity.PlaySession{
				ID:            id,
				StartTime:     cur,
				EndTime:       &lastLine,
				DurationSec:   &dur,
				InstanceID:    instanceID,
				LogSourcePath: logSource,
			}
			return uc.playRepo.Save(ctx, s)
		}
		dur := int(segEnd.Sub(cur).Seconds())
		s := &activity.PlaySession{
			ID:            id,
			StartTime:     cur,
			EndTime:       &segEnd,
			DurationSec:   &dur,
			InstanceID:    instanceID,
			LogSourcePath: logSource,
		}
		if err := uc.playRepo.Save(ctx, s); err != nil {
			return err
		}
		cur = next
		id = uuid.New().String()
	}
}

// GetActivityStats returns aggregated play stats for the date range [fromISO, toISO].
// fromISO, toISO are date strings in YYYY-MM-DD format (local calendar).
func (uc *ActivityUseCase) GetActivityStats(ctx context.Context, fromISO, toISO string) (*activity.ActivityStats, error) {
	from, to, err := parseDateRange(fromISO, toISO)
	if err != nil {
		return nil, err
	}
	// Expand from by 24h to catch sessions starting before range but ending within it
	sessions, err := uc.playRepo.List(ctx, from.Add(-24*time.Hour), to)
	if err != nil {
		return nil, err
	}
	if opens, err := uc.playRepo.FindAllWithoutEndTime(ctx); err != nil {
		return nil, err
	} else {
		openCutoff := from.Add(-24 * time.Hour)
		seen := make(map[string]bool, len(sessions))
		for _, s := range sessions {
			seen[s.ID] = true
		}
		for _, open := range opens {
			if seen[open.ID] || open.StartTime.Before(openCutoff) || open.StartTime.After(to) {
				continue
			}
			sessions = append(sessions, open)
		}
	}
	lastObserved := uc.lastObservedLogTime(ctx)
	daily, topWorlds := activity.AggregatePlaySessions(sessions, from, to, lastObserved)
	return &activity.ActivityStats{
		DailyPlaySeconds: daily,
		TopWorlds:        topWorlds,
	}, nil
}

// LastObservedLogTime returns the latest VRChat line timestamp across all log file checkpoints.
func (uc *ActivityUseCase) LastObservedLogTime(ctx context.Context) time.Time {
	cp, err := uc.GetActivityLogCheckpoint(ctx)
	if err != nil || cp == nil {
		return time.Time{}
	}
	var max time.Time
	for _, fc := range cp.Files {
		if fc.VRChatLineTime == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, fc.VRChatLineTime)
		if err != nil || t.IsZero() {
			continue
		}
		if t.After(max) {
			max = t
		}
	}
	return max
}

func (uc *ActivityUseCase) lastObservedLogTime(ctx context.Context) *time.Time {
	if t := uc.LastObservedLogTime(ctx); !t.IsZero() {
		return &t
	}
	return nil
}

func (uc *ActivityUseCase) activityRetentionCutoff(ctx context.Context) (time.Time, error) {
	daysStr, err := uc.settingsRepo.Get(ctx, keyLogRetentionDays)
	if err != nil {
		return time.Time{}, err
	}
	return time.Now().UTC().AddDate(0, 0, -parseLogRetentionDays(daysStr)), nil
}

// IsActivityDatastoreEmpty reports whether both play sessions and encounters are absent.
func (uc *ActivityUseCase) IsActivityDatastoreEmpty(ctx context.Context) (bool, error) {
	pc, err := uc.playRepo.Count(ctx)
	if err != nil {
		return false, err
	}
	ec, err := uc.encounterRepo.Count(ctx)
	if err != nil {
		return false, err
	}
	return pc == 0 && ec == 0, nil
}

// UpsertWorldVisit records a world visit from log lines (Destination set).
func (uc *ActivityUseCase) UpsertWorldVisit(ctx context.Context, worldID string, at time.Time) error {
	if uc.worldRepo == nil || worldID == "" {
		return nil
	}
	return uc.worldRepo.UpsertVisit(ctx, worldID, at)
}

// UpsertWorldRoomName sets display name from Entering Room lines.
func (uc *ActivityUseCase) UpsertWorldRoomName(ctx context.Context, worldID, roomName string, at time.Time) error {
	if uc.worldRepo == nil || worldID == "" || roomName == "" {
		return nil
	}
	return uc.worldRepo.UpsertDisplayName(ctx, worldID, roomName, at)
}

// BackfillEncounterWorldContext fills missing world_id (and instance_id when empty) on stored
// encounters by propagating the previous row's context in time order.
func (uc *ActivityUseCase) BackfillEncounterWorldContext(ctx context.Context) (int64, error) {
	return uc.encounterRepo.BackfillMissingWorldContext(ctx)
}

// DeduplicateEncounters merges duplicate encounter rows and fixes invalid leave times.
func (uc *ActivityUseCase) DeduplicateEncounters(ctx context.Context) (int64, error) {
	return uc.encounterRepo.DeduplicateEncounters(ctx)
}

// RotateEncounters deletes encounters, play sessions, video playback attempts, and
// friend avatar observations older than Activity retention days. The event time is
// the log-line timestamp (joined_at, start_time, attempted_at, observed_at), not
// the time the row was imported. On success it records the cutoff so a later
// re-read of the same output_log does not insert those rows again.
func (uc *ActivityUseCase) RotateEncounters(ctx context.Context) (int64, error) {
	before, err := uc.activityRetentionCutoff(ctx)
	if err != nil {
		return 0, err
	}
	encDeleted, err := uc.encounterRepo.DeleteOlderThan(ctx, before)
	if err != nil {
		return 0, err
	}
	playDeleted, err := uc.playRepo.DeleteOlderThan(ctx, before)
	if err != nil {
		return 0, err
	}
	var videoDeleted int64
	if uc.videoRepo != nil {
		videoDeleted, err = uc.videoRepo.DeleteOlderThan(ctx, before)
		if err != nil {
			return 0, err
		}
	}
	var avatarDeleted int64
	if uc.friendAvatarRepo != nil {
		avatarDeleted, err = uc.friendAvatarRepo.DeleteOlderThan(ctx, before)
		if err != nil {
			return 0, err
		}
	}
	deleted := encDeleted + playDeleted + videoDeleted + avatarDeleted
	if err = uc.rememberActivityPurgedBefore(ctx, before); err != nil {
		return deleted, err
	}
	return deleted, nil
}

func (uc *ActivityUseCase) rememberActivityPurgedBefore(ctx context.Context, before time.Time) error {
	// Match the second precision of the RFC3339 value SQLite stores and later parses.
	stored := before.UTC().Truncate(time.Second)
	if err := uc.settingsRepo.Set(ctx, activityPurgedBeforeKey, stored.Format(time.RFC3339)); err != nil {
		return err
	}
	uc.purgedMu.Lock()
	uc.purgedBefore = stored
	uc.purgedLoaded = true
	uc.purgedMu.Unlock()
	return nil
}

// ListVideoPlaybackHistory returns video playback attempts with world display names (newest first).
func (uc *ActivityUseCase) ListVideoPlaybackHistory(ctx context.Context) ([]*activity.VideoPlaybackWithContext, error) {
	if uc.videoRepo == nil {
		return []*activity.VideoPlaybackWithContext{}, nil
	}
	rows, err := uc.videoRepo.ListWithContext(ctx)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []*activity.VideoPlaybackWithContext{}, nil
	}
	return rows, nil
}

// RecordVideoPlaybackAttempt inserts an Open video playback attempt.
func (uc *ActivityUseCase) RecordVideoPlaybackAttempt(ctx context.Context, logSource, url, worldID string, at time.Time) error {
	if uc.videoRepo == nil || url == "" {
		return nil
	}
	return uc.videoRepo.Save(ctx, &activity.VideoPlaybackAttempt{
		ID:            uuid.New().String(),
		AttemptedAt:   at,
		URL:           url,
		WorldID:       worldID,
		LogSourcePath: logSource,
	})
}

// CompleteVideoPlaybackFailure marks the matching Open attempt as failure.
func (uc *ActivityUseCase) CompleteVideoPlaybackFailure(ctx context.Context, logSource, url, reason string, at time.Time) error {
	if uc.videoRepo == nil {
		return nil
	}
	_, err := uc.videoRepo.CompleteFailure(ctx, logSource, url, reason, at)
	return err
}

// CompleteVideoPlaybackSuccess marks the matching Open attempt as success if still open.
func (uc *ActivityUseCase) CompleteVideoPlaybackSuccess(ctx context.Context, logSource, url, resolvedURL string, at time.Time) error {
	if uc.videoRepo == nil {
		return nil
	}
	_, err := uc.videoRepo.CompleteSuccess(ctx, logSource, url, resolvedURL, at)
	return err
}
