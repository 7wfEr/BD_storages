package ui

import (
	"awesomeProject/internal/models"
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func makePositionsTab(repo Fullrepo) fyne.CanvasObject {
	var positions []models.Positions
	ctx := context.Background()
	var selectedRow int = -1
	table := widget.NewTable(
		func() (int, int) { return len(positions) + 1, 2 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			if id.Row == 0 {
				titles := []string{"Код", "Наименование должности"}
				label.SetText(titles[id.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}
			p := positions[id.Row-1]
			if id.Col == 0 {
				label.SetText(fmt.Sprintf("%d", p.PositionCode))
			} else {
				label.SetText(p.PositionName)
			}
		},
	)
	table.SetColumnWidth(0, 100) // Код
	table.SetColumnWidth(1, 400) // Название должности
	refresh := func() {
		positions, _ = repo.GetPositions(ctx)
		table.Refresh()
	}
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 {
			selectedRow = id.Row - 1
		}
	}
	addBtn := widget.NewButton("Добавить должность", func() {
		nameEntry := widget.NewEntry()
		nameEntry.SetPlaceHolder("Название (напр: Кладовщик)")
		dialog.ShowForm("Новая должность", "ОК", "Отмена",
			[]*widget.FormItem{widget.NewFormItem("Название", nameEntry)},
			func(b bool) {
				if !b || nameEntry.Text == "" {
					return
				}
				cleanName := strings.TrimSpace(nameEntry.Text)
				err := repo.AddPosition(context.Background(), &models.Positions{
					PositionName: cleanName,
				})
				if err != nil {
					dialog.ShowError(fmt.Errorf("Должность '%s' уже существует или введена неверно", cleanName), fyne.CurrentApp().Driver().AllWindows()[0])
				}
				refresh()
			}, fyne.CurrentApp().Driver().AllWindows()[0])
	})

	delBtn := widget.NewButton("Удалить", func() {
		if selectedRow == -1 {
			dialog.ShowInformation("Инфо", "Выберите строку для удаления", fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}
		dialog.ShowConfirm("Удаление", "Удалить выбранную должность?", func(b bool) {
			if b {
				repo.DeletePosition(ctx, positions[selectedRow].PositionCode)
				selectedRow = -1
				refresh()
			}
		}, fyne.CurrentApp().Driver().AllWindows()[0])
	})
	refresh()
	topBar := container.NewHBox(addBtn, delBtn)
	return container.NewBorder(topBar, nil, nil, nil, table)
}
