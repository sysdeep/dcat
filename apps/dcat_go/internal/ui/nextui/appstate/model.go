package appstate

import (
	"dcat/internal/app/nextapp"
	"fmt"
)

// AppStateModel - модель данных состояния приложения
type AppStateModel struct {
	Volumes       []nextapp.VolumeDescription
	CurrentVolume *nextapp.VolumeDescription
	CurrentFiles  []nextapp.FileRecord // тек. отображаемые
	StackFiles    []nextapp.FileRecord // поход в глубину
}

func newAppStateModel() *AppStateModel {
	return &AppStateModel{
		Volumes:      make([]nextapp.VolumeDescription, 0),
		CurrentFiles: make([]nextapp.FileRecord, 0),
		StackFiles:   make([]nextapp.FileRecord, 0),
	}
}

func (asm *AppStateModel) SetVolumes(volumes []nextapp.VolumeDescription) {
	asm.Volumes = volumes
	asm.CurrentVolume = nil
	asm.CurrentFiles = make([]nextapp.FileRecord, 0)
	asm.StackFiles = make([]nextapp.FileRecord, 0)
}

func (asm *AppStateModel) SetCurrentVolume(volume nextapp.VolumeDescription, files []nextapp.FileRecord) {
	fmt.Println(files)
	asm.CurrentVolume = &volume
	asm.CurrentFiles = files
	asm.StackFiles = make([]nextapp.FileRecord, 0)
}

func (asm *AppStateModel) SetCurrentFiles(files []nextapp.FileRecord) {
	asm.CurrentFiles = files
}

func (asm *AppStateModel) PushFolder(folder nextapp.FileRecord, files []nextapp.FileRecord) {
	asm.StackFiles = append(asm.StackFiles, folder)
	asm.CurrentFiles = files
}

func (asm *AppStateModel) PopFolder(files []nextapp.FileRecord) {
	asm.StackFiles = asm.StackFiles[0 : len(asm.StackFiles)-1]
	asm.CurrentFiles = files
}

func (asm *AppStateModel) DropStack(files []nextapp.FileRecord) {
	asm.StackFiles = make([]nextapp.FileRecord, 0)
	asm.CurrentFiles = files
}
