package addvol

import (
	"dcat/internal/app/nextapp"
	"dcat/internal/ui/nextui/async"
	"dcat/internal/ui/nextui/components/modal"
	"dcat/internal/ui/nextui/components/volume"
	"log/slog"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
)

const (
	ProcessingNone     = 0
	ProcessingStarted  = 1
	ProcessingFinished = 2
	ProcessingError    = 3
)

// TODO: валидация уникального имени
// TODO: валидация отсутствия имени

type AddVolumeModal struct {
	th  *material.Theme
	log *slog.Logger

	// ui components
	form           *volume.EditVolumeForm
	closeBtn       widget.Clickable
	saveBtn        widget.Clickable
	modalComponent *modal.Modal

	currentProcess         string
	currentProcessingState int
	processingError        error

	onResult    func(bool)
	asyncWorker *async.AsyncWorker
	nextApp     *nextapp.NextApp
}

func NewAddVolumeModal(th *material.Theme, nextApp *nextapp.NextApp, ex *explorer.Explorer, onResult func(bool), asyncWorker *async.AsyncWorker, log *slog.Logger) *AddVolumeModal {
	isNew := true
	evm := AddVolumeModal{
		th:          th,
		log:         log,
		form:        volume.NewEditVolumeForm(th, isNew, ex, nextapp.VolumeDescription{}, log),
		onResult:    onResult,
		nextApp:     nextApp,
		asyncWorker: asyncWorker,
	}

	modalComponent := modal.NewModal(th, evm.headerLayout, evm.bodyLayout, evm.footerLayout, evm.onClose)
	evm.modalComponent = modalComponent

	return &evm

}

func (avm *AddVolumeModal) headerLayout(gtx layout.Context) layout.Dimensions {
	return material.H4(avm.th, "Добавление тома").Layout(gtx)
}

func (avm *AddVolumeModal) bodyLayout(gtx layout.Context) layout.Dimensions {
	return avm.form.Layout(gtx)
}

func (avm *AddVolumeModal) footerLayout(gtx layout.Context) layout.Dimensions {
	errMsg := ""
	if avm.processingError != nil {
		errMsg = avm.processingError.Error()
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceStart, Gap: 10}.Layout(gtx,
		layout.Rigid(material.Body1(avm.th, errMsg).Layout),
		layout.Rigid(material.Body1(avm.th, avm.currentProcess).Layout),
		layout.Rigid(material.Button(avm.th, &avm.saveBtn, "Сканировать").Layout),
		layout.Rigid(material.Button(avm.th, &avm.closeBtn, "Закрыть").Layout),
	)
}

func (avm *AddVolumeModal) onClose() {
	avm.onResult(false)
}

func (avm *AddVolumeModal) Layout(gtx layout.Context) layout.Dimensions {

	switch avm.currentProcessingState {
	case ProcessingStarted:
		avm.currentProcess = "start"
	case ProcessingError:
		avm.currentProcess = "error"
	case ProcessingNone:
		avm.currentProcess = ""
	case ProcessingFinished:
		avm.currentProcess = "finished"
		avm.onResult(true)
	}

	if avm.saveBtn.Clicked(gtx) {
		model := avm.form.GetModel()
		avm.startScanningAsync(gtx, model)
	}

	if avm.closeBtn.Clicked(gtx) {
		avm.onClose()
		return layout.Dimensions{}
	}

	return avm.modalComponent.Layout(gtx)

}

func (avm *AddVolumeModal) startScanningAsync(gtx layout.Context, vd nextapp.VolumeDescription) {
	avm.log.Info("AddVolumeModal - start scanning")

	avm.asyncWorker.RunAsync(func() func() {

		avm.processingError = nil
		err := avm.nextApp.CreateVolumeAsync(vd)

		return func() {
			if err != nil {
				avm.currentProcessingState = ProcessingError
				avm.processingError = err
				avm.log.Info("AddVolumeModal - error: " + err.Error())
			} else {
				avm.currentProcessingState = ProcessingFinished
			}
			avm.log.Info("AddVolumeModal - end scanning")
			gtx.Execute(op.InvalidateCmd{})
		}
	})
}
