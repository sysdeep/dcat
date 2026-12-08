package appstate

import (
	"fmt"

	"gioui.org/app"
)

// 1. Актор-воркер для БД с диспетчером в UI
type AsyncWorker struct {
	tasks    chan func()
	uiEvents chan func()
	win      *app.Window
}

func NewAsyncWorker(win *app.Window) *AsyncWorker {
	w := &AsyncWorker{
		tasks:    make(chan func(), 64),
		uiEvents: make(chan func(), 64),
		win:      win,
	}
	go w.loop()
	return w
}

func (w *AsyncWorker) loop() {
	for task := range w.tasks {
		task()
	}
}

// RunAsync запускает работу в акторе БД, а результат безопасно применяет в потоке UI
func (w *AsyncWorker) RunAsync(work func() func()) {
	w.tasks <- func() {
		applyToUI := work() // выполняется в фоне (в акторе БД)
		if applyToUI != nil {
			w.uiEvents <- applyToUI // возвращается в поток Gio
			fmt.Println("call invalidate")
			w.win.Invalidate()
		}
	}
}

// DrainUI вызывается в главном цикле Gio перед отрисовкой кадра
func (w *AsyncWorker) DrainUI() {
	fmt.Println("call Drain")
	var needRefresh bool
	var inProcess bool
	for {
		select {
		case fn := <-w.uiEvents:
			fn() // безопасно меняем состояние любых вложенных виджетов
			needRefresh = true
			inProcess = true
		default:
			inProcess = false
		}

		if !inProcess {
			break
		}

	}

	if needRefresh {
		w.win.Invalidate()
	}
}
