package volume

import (
	"dcat/internal/app/nextapp"
	"dcat/internal/ui/nextui/appstate"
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

func (evs VolumeService) MakeVolume(vd nextapp.VolumeDescription, ch chan interface{}) {
	// ch <- ProcessStartMsg{}

	// files, err := nextapp.Scan(vd.ScanPath)

	// if err != nil {
	// 	fmt.Println(err)
	// 	ch <- ProcessErrorMsg{Error: err}
	// 	return
	// }

	// vd.Created = time.Now()

	// TODO: имя может быть невалидным для файловой системы
	// targetFileName := fmt.Sprintf("%s.gz", vd.Name)
	// targetFilePath := path.Join(evs.app.StoragePath, targetFileName)
	// writeModel := nextapp.Volume{
	// 	Description: vd,
	// 	Records:     files,
	// }

	// err = nextapp.WriteVolumeFile(targetFilePath, writeModel)
	// if err != nil {
	// 	fmt.Println(err)
	// 	ch <- ProcessErrorMsg{Error: err}
	// 	return
	// }

	// ch <- ProcessEndMsg{}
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
