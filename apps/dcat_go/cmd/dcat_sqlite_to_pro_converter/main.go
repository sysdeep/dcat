package main

import (
	"dcat/internal/app/proapp"
	"dcat/internal/logger"
	"dcat/internal/storages/mvs"
	"flag"
	"fmt"
	"path"
	"time"
)

func main() {
	var sqliteDBPath string
	var targetPath string

	flag.StringVar(&sqliteDBPath, "sqlite-db", "", "")
	flag.StringVar(&targetPath, "target-path", "", "")

	flag.Parse()

	if sqliteDBPath == "" {
		panic(fmt.Errorf("sqlite path: required"))
	}

	if targetPath == "" {
		panic(fmt.Errorf("target path: required"))
	}

	log := logger.New()
	log.Info("start convert: " + sqliteDBPath + " -> " + targetPath)

	// sqlite storage -------------------------------------
	mvsStorage, err := mvs.NewMVS(sqliteDBPath)
	if err != nil {
		panic(err)
	}

	volumes, err := mvsStorage.GetVolumes()
	if err != nil {
		panic(err)
	}

	// write ----------------------------------------------
	var convertStart time.Time
	for _, volume := range volumes {

		log.Info("process: " + volume.Name)
		convertStart = time.Now()
		filePath := path.Join(targetPath, volume.Name)

		// TODO: convert
		vol, err := convert(mvsStorage, volume)
		if err != nil {
			panic(err)
		}
		proapp.WriteVolumeFile(filePath, vol)
		log.Info(fmt.Sprintf("ok - %s: %s", volume.Name, time.Since(convertStart)))
	}
}
