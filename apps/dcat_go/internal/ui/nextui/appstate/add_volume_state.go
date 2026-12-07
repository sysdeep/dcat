package appstate

// TODO: идея в том, чтобы использовать этот стейт для управления добавлением
// добавили стейт -> отобразился модал, который из него читает, закончилась операция - стейт убрали
// AddVolumeState
type AddVolumeState struct{}

func NewAddVolumeState() *AddVolumeState {
	return &AddVolumeState{}
}
