package addvol

import (
	"log/slog"

	"gioui.org/layout"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
)

type AddVolume struct {
	state *AddVolumeState
	Modal *AddVolumeModal
}

func NewAddVolume(th *material.Theme, ex *explorer.Explorer, log *slog.Logger) *AddVolume {
	state := newAddVolumeState()
	return &AddVolume{
		state: state,
		Modal: newAddVolumeModal(th, state, ex, log),
	}
}

func (av *AddVolume) Layout(gtx layout.Context) layout.Dimensions {
	return av.Modal.Layout(gtx)
}
