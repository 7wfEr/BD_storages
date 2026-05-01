package ui

import (
	"awesomeProject/internal/models"
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeStoragesTab(repo Fullrepo, onSelect func(models.Storages)) fyne.CanvasObject {
	var storages []models.Storages
	ctx := context.Background()
	var selectedIdx int = -1
	table := widget.NewTable(
		func() (int, int) { return len(storages) + 1, 3 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			if id.Row == 0 {
				titles := []string{"ID", "Название склада", "Менеджер"}
				label.SetText(titles[id.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}
			s := storages[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(fmt.Sprintf("%d", s.StorageID))
			case 1:
				label.SetText(s.StorageName)
			case 2:
				label.SetText(s.ManagerName)
			}
		},
	)
	table.SetColumnWidth(0, 50)
	table.SetColumnWidth(1, 250)
	table.SetColumnWidth(2, 250)
	refresh := func() {
		storages, _ = repo.GetStorages(ctx)
		table.Refresh()
	}
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 {
			selectedIdx = id.Row - 1
		}
	}
	addBtn := widget.NewButton("Добавить", func() {
		name := widget.NewEntry()
		manager := widget.NewEntry()
		items := []*widget.FormItem{
			widget.NewFormItem("Название", name),
			widget.NewFormItem("Менеджер", manager),
		}
		dialog.ShowForm("Новый склад", "Создать", "Отмена", items, func(b bool) {
			if b {
				repo.AddStorage(ctx, &models.Storages{StorageName: name.Text, ManagerName: manager.Text})
				refresh()
			}
		}, fyne.CurrentApp().Driver().AllWindows()[0])
	})
	editBtn := widget.NewButton("Изменить", func() {
		if selectedIdx == -1 {
			return
		}
		s := storages[selectedIdx]
		name := widget.NewEntry()
		name.SetText(s.StorageName)
		manager := widget.NewEntry()
		manager.SetText(s.ManagerName)
		items := []*widget.FormItem{
			widget.NewFormItem("Название", name),
			widget.NewFormItem("Менеджер", manager),
		}
		dialog.ShowForm("Редактировать", "Сохранить", "Отмена", items, func(b bool) {
			if b {
				s.StorageName = name.Text
				s.ManagerName = manager.Text
				repo.UpdateStorage(ctx, &s)
				refresh()
			}
		}, fyne.CurrentApp().Driver().AllWindows()[0])
	})
	delBtn := widget.NewButton("Удалить", func() {
		if selectedIdx == -1 {
			return
		}
		dialog.ShowConfirm("Удаление", "Удалить этот склад?", func(b bool) {
			if b {
				repo.DeleteStorage(ctx, storages[selectedIdx].StorageID)
				selectedIdx = -1
				refresh()
			}
		}, fyne.CurrentApp().Driver().AllWindows()[0])
	})
	enterBtn := widget.NewButtonWithIcon("Выбрать и войти", theme.ConfirmIcon(), func() {
		if selectedIdx != -1 {
			onSelect(storages[selectedIdx])
		}
	})
	enterBtn.Importance = widget.HighImportance
	refresh()
	adminBtns := container.NewHBox(addBtn, editBtn, delBtn)
	return container.NewBorder(
		container.NewVBox(widget.NewLabelWithStyle("Управление складами:", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})),
		container.NewVBox(adminBtns, enterBtn),
		nil, nil, table,
	)
}
