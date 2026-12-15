package usecase

import (
	"encoding/json"
	"errors"
	"os"

	"vrchat-tweaker/internal/domain/vrchatconfig"
)

type configDocumentRepo interface {
	Exists() (bool, error)
	ReadConfigDocument() (map[string]json.RawMessage, error)
	WriteConfigDocument(map[string]json.RawMessage) error
}

// SaveVRChatConfigDocument writes standard config fields and particle limiter keys in one atomic write.
func SaveVRChatConfigDocument(
	repo configDocumentRepo,
	cfg *vrchatconfig.VRChatConfig,
	particle ParticleLimiterSaveDTO,
) error {
	if repo == nil {
		return errors.New("config repository is nil")
	}
	if cfg == nil {
		cfg = &vrchatconfig.VRChatConfig{}
	}
	exists, err := repo.Exists()
	if err != nil {
		return err
	}
	var doc map[string]json.RawMessage
	if exists {
		doc, err = repo.ReadConfigDocument()
		if err != nil {
			return err
		}
	} else {
		doc = map[string]json.RawMessage{}
	}
	if err := mergeStandardConfigIntoDoc(doc, cfg); err != nil {
		return err
	}
	if err := ApplyParticleLimiterSaveToDoc(doc, particle); err != nil {
		return err
	}
	return repo.WriteConfigDocument(doc)
}

func mergeStandardConfigIntoDoc(doc map[string]json.RawMessage, cfg *vrchatconfig.VRChatConfig) error {
	blob, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	var marshalled map[string]json.RawMessage
	if err := json.Unmarshal(blob, &marshalled); err != nil {
		return err
	}
	for _, key := range vrchatconfig.StandardConfigJSONKeys() {
		if raw, ok := marshalled[key]; ok {
			doc[key] = raw
		} else {
			delete(doc, key)
		}
	}
	return nil
}

// ReadVRChatConfigAndParticle loads the standard struct plus particle editor state from config.json.
func ReadVRChatConfigAndParticle(
	repo configDocumentRepo,
	readStruct func() (*vrchatconfig.VRChatConfig, error),
	particleUC *VRChatParticleLimiterUseCase,
) (*vrchatconfig.VRChatConfig, ParticleLimiterSettingsDTO, error) {
	exists, err := repo.Exists()
	if err != nil {
		return nil, ParticleLimiterSettingsDTO{}, err
	}
	if !exists {
		particle, perr := particleUC.Get()
		return &vrchatconfig.VRChatConfig{}, particle, perr
	}
	cfg, err := readStruct()
	if err != nil {
		return nil, ParticleLimiterSettingsDTO{}, err
	}
	particle, err := particleUC.Get()
	if err != nil {
		return nil, ParticleLimiterSettingsDTO{}, err
	}
	return cfg, particle, nil
}

// ErrConfigDocumentMissing matches os.ErrNotExist for new config creation flows.
var ErrConfigDocumentMissing = os.ErrNotExist
