package appstate

import (
	"dcat/internal/app/nextapp"
	"dcat/internal/storages/mvsv2"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

type UIController interface {
	ShowAddVolumeModal()
	ShowEditVolumeModal(vd nextapp.VolumeDescription)
}

type AppState struct {
	app *nextapp.NextApp
	log *slog.Logger

	// state
	Volumes       []nextapp.VolumeDescription
	CurrentVolume *nextapp.VolumeDescription
	CurrentFiles  []nextapp.FileRecord // тек. отображаемые
	StackFiles    []nextapp.FileRecord // поход в глубину

	// components state
	STAddVolumeState *AddVolumeState

	// add
	uiCtrl UIController
}

func NewAppState(app *nextapp.NextApp, uiCtrl UIController, log *slog.Logger) *AppState {
	return &AppState{
		app:          app,
		log:          log,
		Volumes:      make([]nextapp.VolumeDescription, 0),
		CurrentFiles: make([]nextapp.FileRecord, 0),
		StackFiles:   make([]nextapp.FileRecord, 0),

		uiCtrl: uiCtrl,
	}
}

func (as *AppState) ReadVolumes() error {
	vls, err := as.app.ReadVolumes()
	if err != nil {
		return err
	}

	as.Volumes = vls
	as.CurrentVolume = nil
	as.CurrentFiles = make([]nextapp.FileRecord, 0)
	as.StackFiles = make([]nextapp.FileRecord, 0)

	return nil
}

func (as *AppState) ReadVolume(vd nextapp.VolumeDescription) error {

	as.CurrentVolume = &vd

	files, err := as.getFiles(mvsv2.ROOT_PARENT_ID)
	if err != nil {
		return err
	}

	as.CurrentFiles = files
	as.StackFiles = make([]nextapp.FileRecord, 0)

	// as.log.Debug(fmt.Sprintf("Read volume %s - %s s elapsed", vd.FilePath, time.Since(t1)))
	return nil

}

// TODO
func (as *AppState) RemoveVolume(volID int) error {
	if err := as.app.RemoveVolume(volID); err != nil {
		return err
	}
	if err := as.ReadVolumes(); err != nil {
		return err
	}
	return nil
}

func (as *AppState) getFiles(parentID int64) ([]nextapp.FileRecord, error) {
	result := make([]nextapp.FileRecord, 0)
	if as.CurrentVolume == nil {
		return result, fmt.Errorf("getFiles - no current volume")
	}

	result, err := as.app.GetVolumeFiles(as.CurrentVolume.ID, parentID)
	if err != nil {
		return result, err
	}

	slices.SortFunc(result, func(a, b nextapp.FileRecord) int {
		return strings.Compare(a.Name, b.Name)
	})

	dirs := make([]nextapp.FileRecord, 0)
	files := make([]nextapp.FileRecord, 0)
	other := make([]nextapp.FileRecord, 0)
	for _, fr := range result {
		if fr.FType == nextapp.FTYPE_DIR {
			dirs = append(dirs, fr)
			continue
		}

		if fr.FType == nextapp.FTYPE_FILE {
			files = append(files, fr)
			continue
		}

		other = append(other, fr)
	}

	result_final := make([]nextapp.FileRecord, 0)
	result_final = append(result_final, dirs...)
	result_final = append(result_final, files...)
	result_final = append(result_final, other...)

	return result_final, nil
}

func (as *AppState) PushFolder(fr nextapp.FileRecord) error {
	as.StackFiles = append(as.StackFiles, fr)

	innerFiles, err := as.getFiles(fr.ID)
	if err != nil {
		return err
	}

	as.CurrentFiles = innerFiles
	return nil
}

func (as *AppState) PopFolder() error {
	if len(as.StackFiles) > 0 {
		as.StackFiles = as.StackFiles[0 : len(as.StackFiles)-1]

		var needId int64 = mvsv2.ROOT_PARENT_ID // TODO: constant
		if len(as.StackFiles) > 0 {
			needId = as.StackFiles[len(as.StackFiles)-1].ID
		}

		innerFiles, err := as.getFiles(needId)
		if err != nil {
			return err
		}

		as.CurrentFiles = innerFiles
	}

	return nil
}

func (as *AppState) DropStack() error {

	startFiles, err := as.getFiles(mvsv2.ROOT_PARENT_ID)
	if err != nil {
		return err
	}
	as.CurrentFiles = startFiles
	as.StackFiles = make([]nextapp.FileRecord, 0)

	return nil
}

func (as *AppState) GoToStack(index int) error {
	as.StackFiles = as.StackFiles[0 : index+1]

	var needId int64 = 1 // TODO: constant
	if len(as.StackFiles) > 0 {
		needId = as.StackFiles[len(as.StackFiles)-1].ID
	}

	startFiles, err := as.getFiles(needId) // 0 root, 1 - files in root
	if err != nil {
		return err
	}

	as.CurrentFiles = startFiles
	return nil

}

func (as *AppState) GetStorageInfo() string {
	return as.app.StoragePath
}

func (as *AppState) ShowAddVolumeModal() {

	// TODO: experiment
	as.STAddVolumeState = NewAddVolumeState()

	as.uiCtrl.ShowAddVolumeModal()
}

func (as *AppState) ShowEditVolumeModal(vd nextapp.VolumeDescription) {
	as.uiCtrl.ShowEditVolumeModal(vd)
}
