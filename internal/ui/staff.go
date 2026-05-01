package ui

import (
	"awesomeProject/internal/models"
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func makeStaffTab(repo Fullrepo, currentStorageID uint) fyne.CanvasObject {
	var staff []models.Staff
	ctx := context.Background()
	var selectedRow int = -1
	table := widget.NewTable(
		func() (int, int) { return len(staff) + 1, 3 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			if id.Row == 0 {
				titles := []string{"ИНН", "ФИО", "Код должности"}
				label.SetText(titles[id.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}
			s := staff[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(s.Inn)
			case 1:
				label.SetText(s.FullName)
			case 2:
				label.SetText(fmt.Sprintf("%d", s.PositionCode))
			}
		},
	)
	table.SetColumnWidth(0, 160) // ИНН
	table.SetColumnWidth(1, 350) // ФИО
	table.SetColumnWidth(2, 130) // Должность
	refresh := func() {
		all, _ := repo.GetStaffByStorage(ctx, currentStorageID)
		staff = all
		table.Refresh()
	}
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 {
			selectedRow = id.Row - 1
		}
	}
	addBtn := widget.NewButton("Добавить сотрудника", func() {
		inn := widget.NewEntry()
		inn.SetPlaceHolder("12 цифр")
		name := widget.NewEntry()
		name.SetPlaceHolder("Иванов И.И.")
		allPos, _ := repo.GetPositions(ctx)
		var posNames []string
		posMap := make(map[string]uint)
		for _, p := range allPos {
			posNames = append(posNames, p.PositionName)
			posMap[p.PositionName] = p.PositionCode
		}
		posSelect := widget.NewSelect(posNames, nil)
		posSelect.PlaceHolder = "Выберите из списка"

		items := []*widget.FormItem{
			widget.NewFormItem("ИНН", inn),
			widget.NewFormItem("ФИО", name),
			widget.NewFormItem("Должность", posSelect),
		}

		win := fyne.CurrentApp().Driver().AllWindows()[0]
		dialog.ShowForm("Новый сотрудник", "ОК", "Отмена", items, func(b bool) {
			if !b {
				return
			}
			if inn.Text == "" || name.Text == "" || posSelect.Selected == "" {
				dialog.ShowError(fmt.Errorf("Заполните все поля!"), win)
				return
			}
			err := repo.AddStaff(ctx, &models.Staff{
				Inn:          inn.Text,
				FullName:     name.Text,
				StorageID:    currentStorageID,
				PositionCode: posMap[posSelect.Selected],
			})
			if err != nil {
				dialog.ShowError(fmt.Errorf("Ошибка: возможно такой ИНН уже есть в базе"), win)
			}
			refresh()
		}, win)
	})
	delBtn := widget.NewButton("Удалить", func() {
		if selectedRow == -1 {
			return
		}
		dialog.ShowConfirm("Удаление", "Удалить сотрудника?", func(b bool) {
			if b {
				repo.DeleteStaff(ctx, staff[selectedRow].Inn)
				selectedRow = -1
				refresh()
			}
		}, fyne.CurrentApp().Driver().AllWindows()[0])
	})
	refresh()
	return container.NewBorder(container.NewHBox(addBtn, delBtn), nil, nil, nil, table)
}
