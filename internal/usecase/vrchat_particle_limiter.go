package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"vrchat-tweaker/internal/domain/vrchatconfig"
)

// ParticleLimiterIntFieldDTO is one integer ps_* setting with metadata for the UI.
type ParticleLimiterIntFieldDTO struct {
	Value   int    `json:"value"`
	IsSet   bool   `json:"isSet"`
	Default int    `json:"default"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	JSONKey string `json:"jsonKey"`
}

// ParticleLimiterBoolFieldDTO is the limiter on/off setting via betas.
type ParticleLimiterBoolFieldDTO struct {
	Value   bool `json:"value"`
	IsSet   bool `json:"isSet"`
	Default bool `json:"default"`
}

// ParticleLimiterSettingsDTO is the read model for the particle limiter editor.
type ParticleLimiterSettingsDTO struct {
	ConfigExists   bool                         `json:"configExists"`
	LimiterEnabled ParticleLimiterBoolFieldDTO  `json:"limiterEnabled"`
	Fields         []ParticleLimiterIntFieldDTO `json:"fields"`
}

// ParticleLimiterSaveDTO is sent from the UI when saving.
type ParticleLimiterSaveDTO struct {
	LimiterEnabled bool           `json:"limiterEnabled"`
	IntValues      map[string]int `json:"intValues"`
	ResetKeys      []string       `json:"resetKeys"`
}

// Reset key sent by the UI for the limiter toggle.
const ParticleLimiterResetLimiter = "limiter"

type configDocumentReader interface {
	Exists() (bool, error)
	ReadConfigDocument() (map[string]json.RawMessage, error)
	WriteConfigDocument(map[string]json.RawMessage) error
}

// VRChatParticleLimiterUseCase edits avatar particle limiter keys in config.json.
type VRChatParticleLimiterUseCase struct {
	repo configDocumentReader
}

func NewVRChatParticleLimiterUseCase(repo configDocumentReader) *VRChatParticleLimiterUseCase {
	return &VRChatParticleLimiterUseCase{repo: repo}
}

func (uc *VRChatParticleLimiterUseCase) Get() (ParticleLimiterSettingsDTO, error) {
	exists, err := uc.repo.Exists()
	if err != nil {
		return ParticleLimiterSettingsDTO{}, err
	}
	out := ParticleLimiterSettingsDTO{
		ConfigExists:   exists,
		LimiterEnabled: particleLimiterUnsetDTO(),
		Fields:         make([]ParticleLimiterIntFieldDTO, 0, len(vrchatconfig.DocumentedParticleLimiterFields)),
	}
	if !exists {
		for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
			out.Fields = append(out.Fields, particleFieldDTO(f, f.Default, false))
		}
		return out, nil
	}
	doc, err := uc.repo.ReadConfigDocument()
	if err != nil {
		return ParticleLimiterSettingsDTO{}, err
	}
	betas, betasPresent := decodeBetas(doc["betas"])
	out.LimiterEnabled = limiterFieldDTO(betas, betasPresent)
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		val, isSet := intFromDoc(doc, f.JSONKey, f.Default)
		out.Fields = append(out.Fields, particleFieldDTO(f, val, isSet))
	}
	return out, nil
}

func (uc *VRChatParticleLimiterUseCase) Save(dto ParticleLimiterSaveDTO) error {
	if err := validateParticleSave(dto); err != nil {
		return err
	}
	exists, err := uc.repo.Exists()
	if err != nil {
		return err
	}
	var doc map[string]json.RawMessage
	if exists {
		doc, err = uc.repo.ReadConfigDocument()
		if err != nil {
			return err
		}
	} else {
		doc = map[string]json.RawMessage{}
	}
	if err := ApplyParticleLimiterSaveToDoc(doc, dto); err != nil {
		return err
	}
	return uc.repo.WriteConfigDocument(doc)
}

// ApplyParticleLimiterSaveToDoc applies limiter + ps_* keys to an in-memory document.
func ApplyParticleLimiterSaveToDoc(doc map[string]json.RawMessage, dto ParticleLimiterSaveDTO) error {
	if doc == nil {
		return errors.New("config document is nil")
	}
	if err := validateParticleSave(dto); err != nil {
		return err
	}
	reset := make(map[string]struct{}, len(dto.ResetKeys))
	for _, k := range dto.ResetKeys {
		reset[k] = struct{}{}
	}
	if _, ok := reset[ParticleLimiterResetLimiter]; ok {
		removeLimiterFromDoc(doc)
	} else {
		if err := setLimiterInDoc(doc, dto.LimiterEnabled); err != nil {
			return err
		}
	}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		if _, ok := reset[f.JSONKey]; ok {
			delete(doc, f.JSONKey)
			continue
		}
		val, ok := dto.IntValues[f.JSONKey]
		if !ok {
			continue
		}
		if err := vrchatconfig.ValidateParticleLimiterInt(f.JSONKey, val); err != nil {
			return err
		}
		raw, err := json.Marshal(val)
		if err != nil {
			return fmt.Errorf("marshal %s: %w", f.JSONKey, err)
		}
		doc[f.JSONKey] = raw
	}
	return nil
}

func validateParticleSave(dto ParticleLimiterSaveDTO) error {
	reset := make(map[string]struct{}, len(dto.ResetKeys))
	for _, k := range dto.ResetKeys {
		reset[k] = struct{}{}
	}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		if _, ok := reset[f.JSONKey]; ok {
			continue
		}
		val, ok := dto.IntValues[f.JSONKey]
		if !ok {
			return fmt.Errorf("missing value for %s", f.JSONKey)
		}
		if err := vrchatconfig.ValidateParticleLimiterInt(f.JSONKey, val); err != nil {
			return err
		}
	}
	return nil
}

func particleFieldDTO(f vrchatconfig.ParticleLimiterField, value int, isSet bool) ParticleLimiterIntFieldDTO {
	return ParticleLimiterIntFieldDTO{
		Value:   value,
		IsSet:   isSet,
		Default: f.Default,
		Min:     f.Min,
		Max:     f.Max,
		JSONKey: f.JSONKey,
	}
}

func particleLimiterUnsetDTO() ParticleLimiterBoolFieldDTO {
	return ParticleLimiterBoolFieldDTO{
		Value:   false,
		IsSet:   false,
		Default: false,
	}
}

func limiterFieldDTO(betas []string, betasPresent bool) ParticleLimiterBoolFieldDTO {
	if !betasPresent {
		return particleLimiterUnsetDTO()
	}
	return ParticleLimiterBoolFieldDTO{
		Value:   vrchatconfig.LimiterEnabledFromBetas(betas),
		IsSet:   true,
		Default: false,
	}
}

func decodeBetas(raw json.RawMessage) ([]string, bool) {
	if raw == nil {
		return nil, false
	}
	var betas []string
	if err := json.Unmarshal(raw, &betas); err != nil {
		return nil, true
	}
	return betas, true
}

func intFromDoc(doc map[string]json.RawMessage, key string, def int) (int, bool) {
	raw, ok := doc[key]
	if !ok {
		return def, false
	}
	var v int
	if err := json.Unmarshal(raw, &v); err != nil {
		return def, true
	}
	return v, true
}

func setLimiterInDoc(doc map[string]json.RawMessage, enabled bool) error {
	betas, present := decodeBetas(doc["betas"])
	if !present && !enabled {
		return nil
	}
	next := vrchatconfig.SetLimiterInBetas(betas, enabled)
	if len(next) == 0 {
		delete(doc, "betas")
		return nil
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	doc["betas"] = raw
	return nil
}

func removeLimiterFromDoc(doc map[string]json.RawMessage) {
	betas, present := decodeBetas(doc["betas"])
	if !present {
		return
	}
	next := vrchatconfig.SetLimiterInBetas(betas, false)
	if len(next) == 0 {
		delete(doc, "betas")
		return
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return
	}
	doc["betas"] = raw
}

// ErrParticleLimiterConfigMissing is returned when config does not exist and create was not requested.
var ErrParticleLimiterConfigMissing = errors.New("config.json does not exist")

// CreateEmptyConfig creates an empty config.json document.
func (uc *VRChatParticleLimiterUseCase) CreateEmptyConfig() error {
	if exists, err := uc.repo.Exists(); err != nil {
		return err
	} else if exists {
		return nil
	}
	return uc.repo.WriteConfigDocument(map[string]json.RawMessage{})
}

// MergeParticleLimiterTestHook exposes read for tests in this package.
func MergeParticleRead(repo configDocumentReader) (map[string]json.RawMessage, error) {
	if exists, err := repo.Exists(); err != nil {
		return nil, err
	} else if !exists {
		return nil, os.ErrNotExist
	}
	return repo.ReadConfigDocument()
}

func particleResetAllKeys() []string {
	out := []string{ParticleLimiterResetLimiter}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		out = append(out, f.JSONKey)
	}
	return out
}

func particleAllDefaultsIntMap() map[string]int {
	m := make(map[string]int, len(vrchatconfig.DocumentedParticleLimiterFields))
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		m[f.JSONKey] = f.Default
	}
	return m
}

// ResetAll removes all particle limiter keys from config.json (not the rest of the file).
func (uc *VRChatParticleLimiterUseCase) ResetAll() error {
	dto := ParticleLimiterSaveDTO{
		LimiterEnabled: false,
		IntValues:      particleAllDefaultsIntMap(),
		ResetKeys:      particleResetAllKeys(),
	}
	return uc.Save(dto)
}

// ResetKeys removes specific keys (json keys or "limiter").
func (uc *VRChatParticleLimiterUseCase) ResetKeys(keys []string) error {
	cur, err := uc.Get()
	if err != nil {
		return err
	}
	intVals := make(map[string]int, len(cur.Fields))
	for _, f := range cur.Fields {
		intVals[f.JSONKey] = f.Value
	}
	dto := ParticleLimiterSaveDTO{
		LimiterEnabled: cur.LimiterEnabled.Value,
		IntValues:      intVals,
		ResetKeys:      slices.Clone(keys),
	}
	return uc.Save(dto)
}
