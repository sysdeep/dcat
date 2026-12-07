package volume

import (
	"dcat/internal/app/nextapp"
	"dcat/internal/ui/nextui/appstate"
	"fmt"
	"time"
)

type CloseModalCb func()

type VolumeService struct {
	app          *nextapp.NextApp
	appState     *appstate.AppState
	closeModalCb CloseModalCb
}

func NewVolumeService(app *nextapp.NextApp, appState *appstate.AppState, closeModalCb CloseModalCb) VolumeService {
	return VolumeService{
		app:          app,
		appState:     appState,
		closeModalCb: closeModalCb,
	}
}

func (evs VolumeService) CloseVolumeModal() {
	evs.closeModalCb()
}

func (evs VolumeService) RefreshAndClose() {
	evs.appState.ReadVolumes()
	evs.closeModalCb()
}

// NOTE: не здорово что мы вызываем потроха приложения тут,
// лучше сделать более простой интерфейс который вернёт канал со статусом
// NOTE: run in goroutine
// MakeVolume
func (evs VolumeService) MakeVolume(vd nextapp.VolumeDescription, ch chan interface{}) {
	ch <- ProcessStartMsg{}

	files, err := nextapp.Scan(vd.ScanPath)

	if err != nil {
		fmt.Println(err)
		ch <- ProcessErrorMsg{Error: err}
		return
	}

	vd.Created = time.Now()

	err = evs.app.CreateVolume(vd, files)

	if err != nil {
		fmt.Println(err)
		ch <- ProcessErrorMsg{Error: err}
		return
	}

	ch <- ProcessEndMsg{}
}

func (evs VolumeService) MakeVolumeV2(vd nextapp.VolumeDescription) chan error {
	return evs.app.CreateVolumeV2(vd)
}

func (evs VolumeService) UpdateVolume(vd nextapp.VolumeDescription, ch chan interface{}) {
	// ch <- ProcessStartMsg{}

	// vol, err := nextapp.ReadVolumeFile(vd.FilePath)
	// if err != nil {
	// 	fmt.Println(err)
	// 	ch <- ProcessErrorMsg{Error: err}
	// 	return
	// }

	// vol.Description = vd

	// err = nextapp.WriteVolumeFile(vd.FilePath, vol)
	// if err != nil {
	// 	fmt.Println(err)
	// 	ch <- ProcessErrorMsg{Error: err}
	// 	return
	// }

	// ch <- ProcessEndMsg{}
}

type ProcessStartMsg struct{}
type ProcessEndMsg struct{}
type ProcessErrorMsg struct {
	Error error
}
