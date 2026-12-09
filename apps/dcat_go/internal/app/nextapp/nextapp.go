package nextapp

import (
	"dcat/internal/storages/mvsv2"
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
	return app.mvs.RemoveVolume(volID)
}

// TODO: сканирование должно происходить тут в явном виде, а наверх надо передать канал событий
func (app *NextApp) CreateVolume(vol VolumeDescription, files []FileRecord) error {

	dbVol := toDBVolume(vol)
	volId, err := app.mvs.CreateVolume(dbVol)
	if err != nil {
		return err
	}

	dbFiles := make([]mvsv2.DBFile, 0)
	for _, fr := range files {
		ff := toDBFile(fr)
		ff.VolumeID = volId
		dbFiles = append(dbFiles, ff)
	}

	err = app.mvs.InsertMany(dbFiles)
	return err
}

func (app *NextApp) CreateVolumeV2(vol VolumeDescription) chan error {
	app.log.Debug("CreateVolumeV2: " + vol.ScanPath)

	resultChannel := make(chan error)

	go func() {
		app.log.Debug("run in goroutine: " + vol.ScanPath)

		defer close(resultChannel)

		// scan files
		app.log.Debug("scanning...")
		files, err := Scan(vol.ScanPath)
		if err != nil {
			resultChannel <- err
			return
		}

		// write
		app.log.Debug("writing...")
		dbVol := toDBVolume(vol)
		volId, err := app.mvs.CreateVolume(dbVol)
		if err != nil {
			resultChannel <- err
			return
		}

		dbFiles := make([]mvsv2.DBFile, 0)
		for _, fr := range files {
			ff := toDBFile(fr)
			ff.VolumeID = volId
			dbFiles = append(dbFiles, ff)
		}

		err = app.mvs.InsertMany(dbFiles)
		if err != nil {
			resultChannel <- err
			return
		}
		app.log.Debug("done")
	}()

	return resultChannel
}

func (app *NextApp) CreateVolumeAsync(vol VolumeDescription) error {
	app.log.Debug("CreateVolumeAsync: " + vol.ScanPath)

	// scan files
	app.log.Debug("scanning...")
	files, err := Scan(vol.ScanPath)
	if err != nil {
		return err
	}

	// write
	app.log.Debug("writing...")
	dbVol := toDBVolume(vol)
	volId, err := app.mvs.CreateVolume(dbVol)
	if err != nil {
		return err
	}

	dbFiles := make([]mvsv2.DBFile, 0)
	for _, fr := range files {
		ff := toDBFile(fr)
		ff.VolumeID = volId
		dbFiles = append(dbFiles, ff)
	}

	err = app.mvs.InsertMany(dbFiles)
	if err != nil {
		return err
	}
	app.log.Debug("done")

	return nil
}
