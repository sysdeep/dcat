package main

import (
	"dcat/internal/storages/mvs"
	"dcat/internal/storages/mvsv2"
	"fmt"
	"log/slog"
	"time"
)

func convert(oldStorage *mvs.MVS, newStorage *mvsv2.MVSv2, log *slog.Logger) error {
	var err error

	volumes, err := oldStorage.GetVolumes()
	if err != nil {
		return err
	}

	for _, vol := range volumes {
		err = convertVolume(oldStorage, newStorage, vol, log)
		if err != nil {
			return err
		}
	}

	err = convertSystem(oldStorage, newStorage, log)

	return err
}

func convertVolume(oldStorage *mvs.MVS, newStorage *mvsv2.MVSv2, vol mvs.DBVolume, log *slog.Logger) error {
	log.Info(fmt.Sprintf("-> transfer volume %s...", vol.Name))

	// make volume ----------------------------------------
	newVolume := oldVolume2New(vol)
	newVolumeID, err := newStorage.CreateVolume(newVolume)
	if err != nil {
		return err
	}
	log.Info(fmt.Sprintf("Volume record created: %d", newVolumeID))

	// make files -----------------------------------------
	filetr := mvs.FilesFilter{
		WhereVolumeID: vol.UUID,
	}
	volumeFiles, err := oldStorage.GetFiles(filetr)
	if err != nil {
		return err
	}
	log.Debug(fmt.Sprintf("files for volume: %d", len(volumeFiles)))

	// map for id
	var idMap = make(map[string]int)

	for i, vfile := range volumeFiles {
		idMap[vfile.UUID] = i + 1
	}

	newFiles := make([]mvsv2.DBFile, 0)
	for _, vfile := range volumeFiles {
		newFiles = append(newFiles, oldFileNew(vfile, newVolumeID, idMap))
	}

	err = newStorage.InsertMany(newFiles)

	return err
}

func oldFileNew(fr mvs.DBFile, volID int64, idMap map[string]int) mvsv2.DBFile {
	recordID := idMap[fr.UUID]
	// NOTE: if not exists - 0
	parentID := idMap[fr.ParentID]

	return mvsv2.DBFile{
		ID:       int64(recordID),
		ParentID: int64(parentID),
		VolumeID: volID,
		Name:     fr.Name,
		FType:    fr.FType,
		CTime:    fr.CTime,
		Size:     int64(fr.Size),
	}
}

func oldVolume2New(vol mvs.DBVolume) mvsv2.DBVolume {
	vType := volumeTypesMap[vol.VType]
	return mvsv2.DBVolume{
		Name:        vol.Name,
		ScanPath:    vol.ScanPath,
		Created:     vol.Created,
		Updated:     vol.Updated,
		VType:       vType,
		Description: vol.Description,
	}
}

func convertSystem(oldStorage *mvs.MVS, newStorage *mvsv2.MVSv2, log *slog.Logger) error {
	log.Info("=> transfer system...")

	sysMap, err := oldStorage.GetSystem()
	if err != nil {
		return err
	}

	payload := mvsv2.DBSystem{
		Version: mvsv2.VERSION,
	}

	if description, ok := sysMap["description"]; ok {
		payload.Description = description
	}

	if created, ok := sysMap["created"]; ok {
		value, err := time.Parse(time.DateTime, created)
		if err != nil {
			log.Warn("unable parse created date, using now")
			payload.Created = time.Now()
		} else {
			payload.Created = value
		}
	}

	return newStorage.SetSystem(payload)

}

var volumeTypesMap map[string]int = map[string]int{
	"cd":       1,
	"audio_cd": 2,
	"dvd":      3,
	"folder":   4,
	"hdd":      5,
	"hdd_usb":  6,
	"flash":    7,
	"sd":       8,
	"floppy":   9,
	"net":      10,
	"tape":     11,
	"crypted":  12,
	"other":    13,
	"bdrom":    14,
}
