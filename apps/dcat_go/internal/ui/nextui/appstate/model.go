package appstate

import (
	"dcat/internal/app/nextapp"
)

// AppStateModel - модель данных состояния приложения
type AppStateModel struct {
	Volumes       []nextapp.VolumeDescription // список томов
	CurrentVolume *nextapp.VolumeDescription  // тек. выбранный том
	CurrentFiles  []nextapp.FileRecord        // тек. отображаемые файлы
	StackFiles    []nextapp.FileRecord        // поход в глубину
}

func newAppStateModel() *AppStateModel {
	return &AppStateModel{
		Volumes:      make([]nextapp.VolumeDescription, 0),
		CurrentFiles: make([]nextapp.FileRecord, 0),
		StackFiles:   make([]nextapp.FileRecord, 0),
	}
}

// SetVolumes - начальное состояние, сбрасываем всё остальное
func (asm *AppStateModel) SetVolumes(volumes []nextapp.VolumeDescription) {
	asm.Volumes = volumes
	asm.CurrentVolume = nil
	asm.CurrentFiles = make([]nextapp.FileRecord, 0)
	asm.StackFiles = make([]nextapp.FileRecord, 0)
}

// SetCurrentVolume - выбран том
func (asm *AppStateModel) SetCurrentVolume(volume nextapp.VolumeDescription, files []nextapp.FileRecord) {
	asm.CurrentVolume = &volume
	asm.CurrentFiles = files
	asm.StackFiles = make([]nextapp.FileRecord, 0)
}

// PushFolder - идём внутрь
func (asm *AppStateModel) PushFolder(folder nextapp.FileRecord, files []nextapp.FileRecord) {
	asm.StackFiles = append(asm.StackFiles, folder)
	asm.CurrentFiles = files
}

// PopFolder - идём назад
func (asm *AppStateModel) PopFolder(files []nextapp.FileRecord) {
	asm.StackFiles = asm.StackFiles[0 : len(asm.StackFiles)-1]
	asm.CurrentFiles = files
}

// DropStack - начинаем сначала
func (asm *AppStateModel) DropStack(files []nextapp.FileRecord) {
	asm.StackFiles = make([]nextapp.FileRecord, 0)
	asm.CurrentFiles = files
}

// GoToStack - идём в произвольное место стека
func (asm *AppStateModel) GoToStack(index int, files []nextapp.FileRecord) {
	asm.StackFiles = asm.StackFiles[0 : index+1]
	asm.CurrentFiles = files
}
