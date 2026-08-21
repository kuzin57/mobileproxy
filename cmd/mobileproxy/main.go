package main

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/kuzin57/mobileproxy/engine"
)

const (
	prefLink = "vless_link"
	prefPort = "socks_port"
)

func main() {
	a := app.NewWithID("com.kuzin57.mobileproxy")
	w := a.NewWindow("Mobile Proxy")
	w.Resize(fyne.NewSize(400, 520))

	proxy := engine.New()
	prefs := a.Preferences()

	linkEntry := widget.NewMultiLineEntry()
	linkEntry.SetPlaceHolder("vless://uuid@host:port?...")
	linkEntry.Wrapping = fyne.TextWrapBreak
	linkEntry.SetMinRowsVisible(6)
	if saved := prefs.String(prefLink); saved != "" {
		linkEntry.SetText(saved)
	}

	portEntry := widget.NewEntry()
	portEntry.SetPlaceHolder("10808")
	if savedPort := prefs.Int(prefPort); savedPort > 0 {
		portEntry.SetText(strconv.Itoa(savedPort))
	} else {
		portEntry.SetText(strconv.Itoa(engine.DefaultPort))
	}

	status := widget.NewLabel("Остановлен")
	status.Wrapping = fyne.TextWrapWord

	var startBtn, stopBtn *widget.Button

	setRunning := func(running bool, msg string) {
		startBtn.Disable()
		stopBtn.Disable()
		if running {
			stopBtn.Enable()
			linkEntry.Disable()
			portEntry.Disable()
		} else {
			startBtn.Enable()
			linkEntry.Enable()
			portEntry.Enable()
		}
		status.SetText(msg)
	}

	startBtn = widget.NewButton("Запустить", func() {
		link := linkEntry.Text
		if err := engine.ValidateLink(link); err != nil {
			dialog.ShowError(err, w)
			return
		}
		port, err := strconv.Atoi(portEntry.Text)
		if err != nil || port < 1 || port > 65535 {
			dialog.ShowError(fmt.Errorf("порт должен быть числом 1–65535"), w)
			return
		}
		if err := proxy.Start(link, port); err != nil {
			dialog.ShowError(err, w)
			return
		}
		prefs.SetString(prefLink, link)
		prefs.SetInt(prefPort, port)
		setRunning(true, "SOCKS5: "+proxy.SocksAddress()+"\nУкажите этот адрес в клиенте (Telegram, браузер и т.д.). Приложение лучше не сворачивать.")
	})
	startBtn.Importance = widget.HighImportance

	stopBtn = widget.NewButton("Остановить", func() {
		if err := proxy.Stop(); err != nil {
			dialog.ShowError(err, w)
			return
		}
		setRunning(false, "Остановлен")
	})
	stopBtn.Disable()

	w.SetCloseIntercept(func() {
		_ = proxy.Stop()
		w.Close()
	})

	w.SetContent(container.NewPadded(container.NewVBox(
		widget.NewLabel("VLESS-ссылка"),
		linkEntry,
		widget.NewLabel("Локальный SOCKS-порт"),
		portEntry,
		container.NewGridWithColumns(2, startBtn, stopBtn),
		widget.NewSeparator(),
		widget.NewLabel("Статус"),
		status,
	)))
	w.ShowAndRun()
}
