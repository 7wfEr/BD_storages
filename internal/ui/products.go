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

func makeProductsTab(repo Fullrepo, currentStorageID uint) fyne.CanvasObject {
	var products []models.Products
	ctx := context.Background()

	table := widget.NewTable(
		func() (int, int) { return len(products) + 1, 3 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			if id.Row == 0 {
				titles := []string{"Код", "Товар", "В наличии на складе"}
				label.SetText(titles[id.Col])
				return
			}
			p := products[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(fmt.Sprintf("%d", p.ProductCode))
			case 1:
				label.SetText(p.ProductName)
			case 2:
				label.SetText(fmt.Sprintf("%d", p.Stock))
			}
		},
	)
	table.SetColumnWidth(0, 100)
	table.SetColumnWidth(1, 400)
	table.SetColumnWidth(2, 200)
	refresh := func() {
		products, _ = repo.GetProductsByStorage(ctx, currentStorageID)
		table.Refresh()
	}
	addBtn := widget.NewButton("Зарегистрировать новый вид товара", func() {
		name := widget.NewEntry()
		dialog.ShowForm("Новый товар в системе", "Добавить", "Отмена",
			[]*widget.FormItem{widget.NewFormItem("Название", name)},
			func(b bool) {
				if b {
					repo.AddProduct(ctx, &models.Products{ProductName: name.Text})
					refresh()
				}
			}, fyne.CurrentApp().Driver().AllWindows()[0])
	})

	refresh()
	return container.NewBorder(addBtn, nil, nil, nil, table)
}
