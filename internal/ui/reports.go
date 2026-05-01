package ui

import (
	"context"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func makeReportsTab(repo Fullrepo, currentStorageID uint) fyne.CanvasObject {
	resultList := container.NewVBox()
	scroll := container.NewVScroll(resultList)
	prepareResult := func(title string) {
		resultList.Objects = nil
		resultList.Add(widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	}
	btnHighValue := widget.NewButton("Отчет: Крупные поставки (>10000)", func() {
		data, err := repo.GetHighValueReport(context.Background(), currentStorageID)
		if err != nil {
			dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}
		prepareResult("КРУПНЫЕ ПОСТАВКИ (из VIEW)")
		if len(data) == 0 {
			resultList.Add(widget.NewLabel("Нет поставок на сумму более 10 000 руб."))
		}
		for _, r := range data {
			resultList.Add(widget.NewLabel(fmt.Sprintf("🏢 %s — %.2f руб.", r.StorageName, r.TotalStorageIncome)))
		}
		resultList.Refresh()
	})
	limitEntry := widget.NewEntry()
	limitEntry.SetPlaceHolder("Лимит остатка...")
	btnDeficit := widget.NewButton("Отчет по дефициту (меньше лимита)", func() {
		limit, _ := strconv.Atoi(limitEntry.Text)
		data, err := repo.GetDeficitReport(context.Background(), currentStorageID, limit)
		if err != nil {
			dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}
		prepareResult(fmt.Sprintf("ДЕФИЦИТНЫЕ ТОВАРЫ (остаток < %d)", limit))
		for _, p := range data {
			resultList.Add(widget.NewLabel(fmt.Sprintf("⚠️ %s | Остаток: %d", p.ProductName, p.Stock)))
		}
		resultList.Refresh()
	})
	btnStock := widget.NewButton("Сводный отчет по складам (Итоги)", func() {
		data, _ := repo.GetStockReport(context.Background(), currentStorageID)
		prepareResult("ЗАГРУЖЕННОСТЬ СКЛАДОВ (всего единиц)")
		for _, r := range data {
			resultList.Add(widget.NewLabel(fmt.Sprintf("📦 %s: %d шт.", r.StorageName, int(r.TotalStorageIncome))))
		}
		resultList.Refresh()
	})
	controls := container.NewVBox(
		widget.NewLabelWithStyle("Аналитика", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		btnHighValue,
		widget.NewSeparator(),
		container.NewBorder(nil, nil, widget.NewLabel("Фильтр:"), nil, limitEntry),
		btnDeficit,
		widget.NewSeparator(),
		btnStock,
	)
	return container.NewBorder(controls, nil, nil, nil, scroll)
}
