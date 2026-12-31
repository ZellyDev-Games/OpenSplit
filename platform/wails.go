package platform

import "github.com/wailsapp/wails/v3/pkg/application"

// WailsRuntime connects the application services to the main desktop window.
type WailsRuntime struct {
	app    *application.App
	window *application.WebviewWindow
}

func NewWailsRuntime(app *application.App, window *application.WebviewWindow) *WailsRuntime {
	return &WailsRuntime{app: app, window: window}
}

func (w *WailsRuntime) OpenFileDialog(directory string) (string, error) {
	return w.app.Dialog.OpenFile().AttachToWindow(w.window).
		SetTitle("Load OpenSplit File").SetDirectory(directory).
		AddFilter("OpenSplit Files", "*.osf").PromptForSingleSelection()
}

func (w *WailsRuntime) SaveFileDialog(directory, filename string) (string, error) {
	return w.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     "Save OpenSplit File",
		Directory: directory,
		Filename:  filename,
		Window:    w.window,
		Filters:   []application.FileFilter{{DisplayName: "OpenSplit Files", Pattern: "*.osf"}},
	}).PromptForSingleSelection()
}

func (w *WailsRuntime) Quit() {
	w.app.Quit()
}

func (w *WailsRuntime) Confirm(title, message string) (bool, error) {
	// Wails delivers button clicks asynchronously. Keep the command pending
	// until the user answers or the application shuts down.
	answer := make(chan bool, 1)
	dialog := w.app.Dialog.Question().AttachToWindow(w.window).SetTitle(title).SetMessage(message)
	dialog.AddButton("Yes").SetAsDefault().OnClick(func() { answer <- true })
	dialog.AddButton("No").SetAsCancel().OnClick(func() { answer <- false })
	dialog.Show()
	select {
	case yes := <-answer:
		return yes, nil
	case <-w.app.Context().Done():
		return false, w.app.Context().Err()
	}
}

func (w *WailsRuntime) EventsEmit(message string, payload ...any) {
	w.app.Event.Emit(message, payload...)
}

func (w *WailsRuntime) EventsOn(name string, callback func(any)) func() {
	return w.app.Event.On(name, func(event *application.CustomEvent) {
		callback(event.Data)
	})
}
