package addvol

import "dcat/internal/app/nextapp"

type AddVolumeState struct {
}

func newAddVolumeState() *AddVolumeState {
	return &AddVolumeState{}
}

func (avs *AddVolumeState) CloseVolumeModal() {
	// evs.closeModalCb()
}

func (avs *AddVolumeState) RefreshAndClose() {
	// evs.appState.ReadVolumes()
	// evs.closeModalCb()
}

func (avs *AddVolumeState) MakeVolumeV2(vd nextapp.VolumeDescription) chan error {
	// return evs.app.CreateVolumeV2(vd)
	return make(chan error)
}
