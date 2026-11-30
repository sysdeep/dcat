package main

import (
	"dcat/internal/app/proapp"
	"dcat/internal/storages/mvs"
	"fmt"
)

func convert(storage *mvs.MVS, volume mvs.DBVolume) (proapp.Volume, error) {

	filter := mvs.FilesFilter{
		WhereVolumeID: volume.UUID,
	}
	volumeFiles, err := storage.GetFiles(filter)
	if err != nil {
		return proapp.Volume{}, err
	}

	fmt.Println(len(volumeFiles))

	return proapp.Volume{}, err
}
