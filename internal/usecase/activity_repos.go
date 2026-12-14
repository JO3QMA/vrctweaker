package usecase

import (
	"context"
	"time"

	"vrchat-tweaker/internal/domain/activity"
)

// ponytail:#129 domain activity repository interfaces removed; boundaries stay usecase-local.

type playSessionRepo interface {
	List(ctx context.Context, from, to time.Time) ([]*activity.PlaySession, error)
	ListByWorldID(ctx context.Context, worldID string) ([]*activity.PlaySession, error)
	ListOverlappingAt(ctx context.Context, at time.Time) ([]*activity.PlaySession, error)
	GetByID(ctx context.Context, id string) (*activity.PlaySession, error)
	Save(ctx context.Context, s *activity.PlaySession) error
	FindLatestWithoutEndTime(ctx context.Context) (*activity.PlaySession, error)
	FindLatestWithInstanceID(ctx context.Context) (*activity.PlaySession, error)
	FindOpenForLogSource(ctx context.Context, logSource string) (*activity.PlaySession, error)
	FindAllWithoutEndTime(ctx context.Context) ([]*activity.PlaySession, error)
	Count(ctx context.Context) (int64, error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

type userEncounterRepo interface {
	List(ctx context.Context, filter *activity.EncounterFilter) ([]*activity.UserEncounter, error)
	ListWithContext(ctx context.Context, filter *activity.EncounterFilter) ([]*activity.EncounterWithContext, error)
	CountMatching(ctx context.Context, filter *activity.EncounterFilter) (int, error)
	Save(ctx context.Context, e *activity.UserEncounter) error
	FindByVRCUserIDAndJoinedAt(ctx context.Context, vrcUserID string, joinedAt time.Time) (*activity.UserEncounter, error)
	UpdateEncounter(ctx context.Context, e *activity.UserEncounter) error
	CloseEncounterLeave(ctx context.Context, vrcUserID, instanceID string, leftAt time.Time) (int64, error)
	CloseOpenEncountersAt(ctx context.Context, at time.Time) (int64, error)
	CloseOpenEncountersAtForLogSource(ctx context.Context, logSource string, at time.Time) (int64, error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
	DeleteAll(ctx context.Context) (int64, error)
	Count(ctx context.Context) (int64, error)
	BackfillMissingWorldContext(ctx context.Context) (int64, error)
	DeduplicateEncounters(ctx context.Context) (int64, error)
}

type worldInfoRepo interface {
	UpsertVisit(ctx context.Context, worldID string, at time.Time) error
	UpsertDisplayName(ctx context.Context, worldID, displayName string, at time.Time) error
	UpsertAPIMetadata(ctx context.Context, worldID, displayName, description, tagsJSON, thumbnailURL string, fetchedAt time.Time) error
	GetByWorldID(ctx context.Context, worldID string) (*activity.WorldInfo, error)
}

type videoPlaybackRepo interface {
	Save(ctx context.Context, a *activity.VideoPlaybackAttempt) error
	CompleteFailure(ctx context.Context, logSource, url, failureReason string, at time.Time) (int64, error)
	CompleteSuccess(ctx context.Context, logSource, url, resolvedURL string, at time.Time) (int64, error)
	ListWithContext(ctx context.Context) ([]*activity.VideoPlaybackWithContext, error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

type friendAvatarObservationRepo interface {
	Save(ctx context.Context, o *activity.FriendAvatarObservation) error
	ListUsageSummariesByVRCUserID(ctx context.Context, vrcUserID string) ([]*activity.FriendAvatarUsageSummary, error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
	DeleteAll(ctx context.Context) (int64, error)
}
