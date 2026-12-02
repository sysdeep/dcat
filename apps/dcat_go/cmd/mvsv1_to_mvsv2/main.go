package main

import (
	"dcat/internal/logger"
	"dcat/internal/storages/mvs"
	"dcat/internal/storages/mvsv2"
	"flag"
	"fmt"
	"os"
	"time"
)

// конвертирование базы mvsv1 в mvsv2
func main() {

	// args -----------------------------------------------
	var mvsv1DBPath string
	var mvsv2DBPath string

	flag.StringVar(&mvsv1DBPath, "mvsv1-path", "", "")
	flag.StringVar(&mvsv2DBPath, "mvsv2-path", "", "")
	flag.Parse()

	if mvsv1DBPath == "" {
		panic(fmt.Errorf("sqlite mvsv1 path: required"))
	}
	if mvsv2DBPath == "" {
		panic(fmt.Errorf("sqlite mvsv2 path: required"))
	}

	// logger ---------------------------------------------
	log := logger.New()
	log.Info("start convert: " + mvsv1DBPath + " -> " + mvsv2DBPath)

	// sqlite storage -------------------------------------
	mvsv1Storage, err := mvs.NewMVS(mvsv1DBPath)
	if err != nil {
		panic(err)
	}

	mvsv2Storage, err := mvsv2.NewMVSv2(mvsv2DBPath)
	if err != nil {
		panic(err)
	}

	var convertStart time.Time = time.Now()
	err = convert(mvsv1Storage, mvsv2Storage, log)
	if err != nil {
		panic(err)
	}

	// info
	m1Stat, _ := os.Stat(mvsv1DBPath)
	m2Stat, _ := os.Stat(mvsv2DBPath)

	log.Info(fmt.Sprintf("size %s = %d", mvsv1DBPath, m1Stat.Size()))
	log.Info(fmt.Sprintf("size %s = %d", mvsv2DBPath, m2Stat.Size()))

	log.Info(fmt.Sprintf("ok - elapsed: %s", time.Since(convertStart).String()))

}
