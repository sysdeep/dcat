package nextui

import "gioui.org/layout"

type Modal interface {
	Layout(gtx layout.Context) layout.Dimensions
}

// Navigator — сервис, который главный модуль прокидывает в дочерние
type Navigator interface {
	ShowAddVolumeModal(func(bool)) // result true - refresh, false - cancel
}
