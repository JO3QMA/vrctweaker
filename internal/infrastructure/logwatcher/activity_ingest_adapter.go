package logwatcher

import (
	"context"
	"log"
	"sync/atomic"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/usecase"
)

// ActivityIngestAdapter bridges parsed log events to SessionCorrelator and ActivityUseCase.
type ActivityIngestAdapter struct {
	uc                   *usecase.ActivityUseCase
	ctx                  context.Context
	logger               Logger
	logSourcePath        string
	correlator           activity.SessionCorrelator
	onAfterEncounter     func()
	onAfterVideoPlayback func()
	// suppressNotify skips UI callbacks during historical log bootstrap / replay.
	suppressNotify atomic.Bool
}

// NewActivityIngestAdapter creates an adapter that correlates and persists log-derived activity.
// logSourcePath is the normalized absolute path of the output_log file (empty for legacy single-file tests).
// onAfterEncounter is optional (e.g. Wails EventsEmit after each encounter row).
func NewActivityIngestAdapter(uc *usecase.ActivityUseCase, ctx context.Context, logger Logger, onAfterEncounter func(), logSourcePath string) *ActivityIngestAdapter {
	if logger == nil {
		logger = log.Printf
	}
	return &ActivityIngestAdapter{
		uc:               uc,
		ctx:              ctx,
		logger:           logger,
		logSourcePath:    logSourcePath,
		onAfterEncounter: onAfterEncounter,
	}
}

// SetOnAfterVideoPlayback sets the optional callback for video playback history refresh.
func (a *ActivityIngestAdapter) SetOnAfterVideoPlayback(fn func()) {
	a.onAfterVideoPlayback = fn
}

// LogSourcePath returns the bound output_log absolute path.
func (a *ActivityIngestAdapter) LogSourcePath() string {
	return a.logSourcePath
}

// SetSuppressEncounterNotify when true skips UI callbacks for encounter and video commands (e.g. bulk bootstrap).
func (a *ActivityIngestAdapter) SetSuppressEncounterNotify(suppress bool) {
	a.suppressNotify.Store(suppress)
}

// ResetSessionContextForNewLogFile clears correlator state before reading a new output_log file.
func (a *ActivityIngestAdapter) ResetSessionContextForNewLogFile() {
	a.correlator.Reset()
}

// WarmFromParsedEvent implements SessionCorrelatorWarmer for log replay before checkpoint resume.
func (a *ActivityIngestAdapter) WarmFromParsedEvent(event activity.ParsedEvent) {
	_ = a.correlator.Apply(event)
}

// Handle implements EventHandler.
func (a *ActivityIngestAdapter) Handle(event activity.ParsedEvent) error {
	snap := a.correlator.Snapshot()
	cmds := a.correlator.Apply(event)
	for _, cmd := range cmds {
		if err := a.uc.ApplyCommand(a.ctx, a.logSourcePath, cmd); err != nil {
			a.correlator.Restore(snap)
			a.logger("[activity_ingest] %T: %v", cmd, err)
			return err
		}
		switch cmd.(type) {
		case activity.RecordEncounterJoinCmd, activity.RecordEncounterLeaveCmd:
			if !a.suppressNotify.Load() && a.onAfterEncounter != nil {
				a.onAfterEncounter()
			}
		case activity.RecordVideoPlaybackAttemptCmd,
			activity.CompleteVideoPlaybackFailureCmd,
			activity.CompleteVideoPlaybackSuccessCmd:
			if !a.suppressNotify.Load() && a.onAfterVideoPlayback != nil {
				a.onAfterVideoPlayback()
			}
		}
	}
	return nil
}
