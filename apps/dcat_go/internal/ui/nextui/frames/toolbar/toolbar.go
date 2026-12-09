package toolbar

import (
	"dcat/internal/ui/nextui/appstate"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

type C = layout.Context
type D = layout.Dimensions

type Toolbar struct {
	th       *material.Theme
	appState *appstate.AppState

	btnReadVolumes widget.Clickable
	btnAddVolume   widget.Clickable
}

func NewToolbar(th *material.Theme, appState *appstate.AppState) *Toolbar {
	return &Toolbar{
		th:       th,
		appState: appState,
	}
}

func (tb *Toolbar) Layout(gtx C) D {

	// NOTE: experiment
	// работает) но надо структуру продумать
	// if tb.btnReadVolumes.Clicked(gtx) {
	// 	appstate.AsyncQuery(context.Background(), tb.appState,
	// 		func(ctx context.Context, ast *appstate.AppState) ([]nextapp.VolumeDescription, error) {
	// 			ast.ReadVolumes()
	// 			time.Sleep(time.Second * 3)
	// 			return []nextapp.VolumeDescription{}, nil
	// 		},
	// 		func(volumes []nextapp.VolumeDescription, err error) {
	// 			fmt.Println("done get async volumes")
	// 		},
	// 	)
	// }

	// NOTE: wrk version
	if tb.btnReadVolumes.Clicked(gtx) {
		// TODO: error
		tb.appState.ReadVolumes()
	}

	if tb.btnAddVolume.Clicked(gtx) {
		tb.appState.ShowAddVolumeModal(func(res bool) {
			if res {
				tb.appState.ReadVolumes()
			}
		})
	}

	// ic.Layout(gtx, tb.th.ContrastBg)

	return layout.Flex{Axis: layout.Horizontal, Gap: 8}.Layout(gtx,
		layout.Rigid(material.Body1(tb.th, "Toolbar frame").Layout),
		layout.Rigid(material.Button(tb.th, &tb.btnReadVolumes, "Read Volumes").Layout),
		layout.Rigid(material.Button(tb.th, &tb.btnAddVolume, "Add Volume").Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			// size := 16
			// gtx.Constraints = layout.Exact(image.Pt(size, size))
			ic, _ := widget.NewIcon(icons.AVAVTimer)
			return material.IconButton(tb.th, &tb.btnAddVolume, ic, "lalal").Layout(gtx)
		}),
	)
}
