package appstate

import (
	"context"
	"dcat/internal/app/nextapp"
	"dcat/internal/storages/mvsv2"
	"dcat/internal/ui/nextui/async"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

type UIController interface {
	ShowAddVolumeModal(onResult func(bool)) // result true - refresh, false - cancel
	// ShowAddVolumeModal()
	ShowEditVolumeModal(vd nextapp.VolumeDescription)
}

type AppState struct {
	app         *nextapp.NextApp
	log         *slog.Logger
	asyncWorker *async.AsyncWorker

	// state
	Model *AppStateModel

	// components state
	STAddVolumeState *AddVolumeState

	// add
	uiCtrl UIController
}

func NewAppState(app *nextapp.NextApp, uiCtrl UIController, asyncWorker *async.AsyncWorker, log *slog.Logger) *AppState {
	return &AppState{
		app:         app,
		log:         log,
		asyncWorker: asyncWorker,
		Model:       newAppStateModel(),

		uiCtrl: uiCtrl,
	}
}

func (as *AppState) ReadVolumes() error {

	// NOTE: experiment
	// есть проблема - обновление вызывается, но не отображается до след. цикла
	// подозрение - что вызов происходит не в layout а тут и после сохранения данных система не знает что надо обновиться
	// а в layout - знает
	AsyncQuery(context.Background(), as,
		func(ctx context.Context, ast *AppState) ([]nextapp.VolumeDescription, error) {
			vls, err := ast.app.ReadVolumes()
			// time.Sleep(time.Second * 3)
			return vls, err
		},
		func(volumes []nextapp.VolumeDescription, err error) {
			// fmt.Println("done get async volumes in as")

			as.Model.SetVolumes(volumes)
		},
	)

	// vls, err := as.app.ReadVolumes()
	// if err != nil {
	// 	return err
	// }

	// as.Volumes = vls
	// as.CurrentVolume = nil
	// as.CurrentFiles = make([]nextapp.FileRecord, 0)
	// as.StackFiles = make([]nextapp.FileRecord, 0)

	return nil
}

func (as *AppState) ReadVolume(vd nextapp.VolumeDescription) error {
	as.log.Debug("ReadVolume: " + vd.Name)

	AsyncQuery(context.Background(), as,
		func(ctx context.Context, ast *AppState) ([]nextapp.FileRecord, error) {
			return as.getFilesFull(vd.ID, mvsv2.ROOT_PARENT_ID)
		},
		func(files []nextapp.FileRecord, err error) {
			as.Model.SetCurrentVolume(vd, files)
		},
	)

	// files, err := as.getFilesFull(vd.ID, mvsv2.ROOT_PARENT_ID)
	// if err != nil {
	// 	return err
	// }

	// as.Model.SetCurrentVolume(vd, files)

	return nil
}

func (as *AppState) RemoveVolume(volID int) error {

	AsyncQuery(context.Background(), as,
		func(ctx context.Context, ast *AppState) (any, error) {
			return nil, as.app.RemoveVolume(volID)
		},
		func(_ any, err error) {
			as.ReadVolumes()
		},
	)

	// if err := as.app.RemoveVolume(volID); err != nil {
	// 	return err
	// }
	// if err := as.ReadVolumes(); err != nil {
	// 	return err
	// }
	return nil
}

func (as *AppState) getFiles(parentID int64) ([]nextapp.FileRecord, error) {
	result := make([]nextapp.FileRecord, 0)
	if as.Model.CurrentVolume == nil {
		return result, fmt.Errorf("getFiles - no current volume")
	}

	return as.getFilesFull(as.Model.CurrentVolume.ID, parentID)
}

func (as *AppState) getFilesFull(volID int, parentID int64) ([]nextapp.FileRecord, error) {
	result := make([]nextapp.FileRecord, 0)

	result, err := as.app.GetVolumeFiles(volID, parentID)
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

	innerFiles, err := as.getFiles(fr.ID)
	if err != nil {
		return err
	}

	as.Model.PushFolder(fr, innerFiles)
	return nil
}

func (as *AppState) PopFolder() error {
	if len(as.Model.StackFiles) > 0 {
		newStackFiles := as.Model.StackFiles[0 : len(as.Model.StackFiles)-1]

		var needId int64 = mvsv2.ROOT_PARENT_ID // TODO: constant
		if len(newStackFiles) > 0 {
			needId = newStackFiles[len(newStackFiles)-1].ID
		}

		innerFiles, err := as.getFiles(needId)
		if err != nil {
			return err
		}

		as.Model.PopFolder(innerFiles)
	}

	return nil
}

func (as *AppState) DropStack() error {

	startFiles, err := as.getFiles(mvsv2.ROOT_PARENT_ID)
	if err != nil {
		return err
	}
	as.Model.DropStack(startFiles)

	return nil
}

func (as *AppState) GoToStack(index int) error {
	newStackFiles := as.Model.StackFiles[0 : index+1]

	var needId int64 = 1 // TODO: constant
	if len(newStackFiles) > 0 {
		needId = newStackFiles[len(newStackFiles)-1].ID
	}

	startFiles, err := as.getFiles(needId) // 0 root, 1 - files in root
	if err != nil {
		return err
	}

	as.Model.GoToStack(index, startFiles)
	return nil

}

func (as *AppState) GetStorageInfo() string {
	return as.app.StoragePath
}

func (as *AppState) ShowAddVolumeModal(onResult func(bool)) {

	// TODO: experiment
	as.STAddVolumeState = NewAddVolumeState()

	as.uiCtrl.ShowAddVolumeModal(onResult)
}

func (as *AppState) ShowEditVolumeModal(vd nextapp.VolumeDescription) {
	as.uiCtrl.ShowEditVolumeModal(vd)
}
