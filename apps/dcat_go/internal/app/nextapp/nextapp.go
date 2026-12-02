package nextapp

import (
	"dcat/internal/storages/mvsv2"
	"fmt"
	"log/slog"
)

type NextApp struct {
	StoragePath string
	mvs         *mvsv2.MVSv2
	log         *slog.Logger
}

func NewNextApp(storagePath string, log *slog.Logger) *NextApp {
	napp := NextApp{
		StoragePath: storagePath,
		log:         log,
	}

	napp.Open(storagePath)

	return &napp
}

func (app *NextApp) Open(filePath string) error {
	app.log.Info("open db: " + filePath)
	mvs, err := mvsv2.NewMVSv2(filePath)
	if err != nil {
		return err
	}

	app.StoragePath = filePath
	app.mvs = mvs
	return nil
}

func (app *NextApp) ReadVolumes() ([]VolumeDescription, error) {

	result := make([]VolumeDescription, 0)

	vls, err := app.mvs.GetVolumes()
	if err != nil {
		return result, err
	}

	for _, vol := range vls {
		appVol := fromDBVolume(vol)
		result = append(result, appVol)
	}

	fmt.Println(result)

	return result, nil
}

func (app *NextApp) GetVolumeFiles(volID int, parentID int64) ([]FileRecord, error) {
	result := make([]FileRecord, 0)
	files, err := app.mvs.GetVolumeFiles(volID, parentID)
	if err != nil {
		return result, err
	}

	for _, f := range files {
		result = append(result, fromDBFile(f))
	}

	return result, nil

}

func (app *NextApp) RemoveVolume(volID int) error {
	// TODO
	return nil
}

// func (app *NextApp) WriteVolume(filePath string, vol Volume) error {
// 	return WriteVolumeFile(filePath, vol)
// }
