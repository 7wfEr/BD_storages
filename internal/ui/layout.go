package ui

import (
	"awesomeProject/internal/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type Fullrepo interface {
	models.Productrepo
	models.StaffRepo
	models.StorageRepo
	models.PositionRepo
	models.Shipmentrepo
	models.ReportRepo
}

func ShowMainWindow(a fyne.App, repo Fullrepo) {
	w := a.NewWindow("Система управления складом")
	onSelect := func(s models.Storages) {
		openStorageWorkspace(a, repo, s)
		w.Close()
	}

	w.SetContent(makeStoragesTab(repo, onSelect))
	w.Resize(fyne.NewSize(650, 500))
	w.CenterOnScreen()
	w.ShowAndRun()
}
func openStorageWorkspace(a fyne.App, repo Fullrepo, s models.Storages) {
	w := a.NewWindow("Склад: " + s.StorageName)
	backBtn := widget.NewButtonWithIcon("Сменить склад", theme.LogoutIcon(), func() {
		ShowMainWindow(a, repo)
		w.Close()
	})
	productsTab := makeProductsTab(repo, s.StorageID)
	staffTab := makeStaffTab(repo, s.StorageID)
	shipmentsTab := makeShipmentsTab(repo, s.StorageID)
	positionsTab := makePositionsTab(repo)
	reportsTab := makeReportsTab(repo, s.StorageID)
	tabs := container.NewAppTabs(
		container.NewTabItem("Товары", productsTab),
		container.NewTabItem("Персонал", staffTab),
		container.NewTabItem("Накладные", shipmentsTab),
		container.NewTabItem("Должности", positionsTab),
		container.NewTabItem("Аналитика", reportsTab),
	)
	topPanel := container.NewHBox(backBtn)
	content := container.NewBorder(topPanel, nil, nil, nil, tabs)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1100, 750))
	w.CenterOnScreen()
	w.Show()
}
