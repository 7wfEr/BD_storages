package ui

import (
	"awesomeProject/internal/models"
	"context"
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type UnifiedShipment struct {
	ID   uint
	Date time.Time
	Type string
}

func makeShipmentsTab(repo Fullrepo, currentStorageID uint) fyne.CanvasObject {
	var displayList []UnifiedShipment
	ctx := context.Background()
	list := widget.NewList(
		func() int { return len(displayList) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			s := displayList[id]
			o.(*widget.Label).SetText(fmt.Sprintf("[%s] Накладная №%d от %s",
				s.Type, s.ID, s.Date.Format("02.01.2006 15:04")))
		},
	)

	refresh := func() {
		displayList = nil
		in, _ := repo.GetIncomingShipments(ctx)
		for _, s := range in {
			if s.StorageID == currentStorageID {
				displayList = append(displayList, UnifiedShipment{ID: s.InvoiceNumber, Date: s.ShipmentDate, Type: "Приход"})
			}
		}
		out, _ := repo.GetOutgoingShipments(ctx)
		for _, s := range out {
			if s.StorageID == currentStorageID {
				displayList = append(displayList, UnifiedShipment{ID: s.InvoiceNumber, Date: s.OutgoingDate, Type: "Расход"})
			}
		}
		list.Refresh()
	}

	addBtn := widget.NewButton("Создать накладную", func() {
		typeOp := widget.NewSelect([]string{"Приход", "Расход"}, nil)
		typeOp.SetSelected("Приход")
		prodCode := widget.NewEntry()
		qty := widget.NewEntry()
		price := widget.NewEntry()
		typeOp.OnChanged = func(s string) {
			if s == "Расход" {
				price.Disable()
				price.SetText("0")
			} else {
				price.Enable()
			}
		}

		items := []*widget.FormItem{
			widget.NewFormItem("Тип операции", typeOp),
			widget.NewFormItem("Код товара", prodCode),
			widget.NewFormItem("Количество", qty),
			widget.NewFormItem("Цена (только для прихода)", price),
		}

		win := fyne.CurrentApp().Driver().AllWindows()[0]
		d := dialog.NewForm("Новый документ", "Оформить", "Отмена", items, func(b bool) {
			if !b {
				return
			}

			pCode, _ := strconv.ParseUint(prodCode.Text, 10, 32)
			quantity, _ := strconv.Atoi(qty.Text)
			pr, _ := strconv.ParseFloat(price.Text, 64)
			nom := fmt.Sprintf("N-%d", time.Now().Unix()%1000)

			if typeOp.Selected == "Приход" {
				shipment := &models.IncomingShipments{
					StorageID:    currentStorageID,
					ShipmentDate: time.Now(),
					Details: []models.IncomingInvoiceDetails{
						{ProductCode: uint(pCode), Quantity: quantity, Price: pr, NomenclatureNumber: nom},
					},
				}
				repo.CreateIncomingShipment(ctx, shipment)
			} else {
				shipment := &models.OutgoingShipments{
					StorageID:    currentStorageID,
					OutgoingDate: time.Now(),
					Details: []models.OutgoingInvoiceDetails{
						{ProductCode: uint(pCode), Quantity: quantity, Price: 0, NomenclatureNumber: nom},
					},
				}
				repo.CreateOutgoingShipment(ctx, shipment)
			}
			refresh()
			dialog.ShowInformation("Готово", "Документ проведен. Проверьте остатки во вкладке Товары.", win)
		}, win)
		d.Resize(fyne.NewSize(400, 350))
		d.Show()
	})
	refresh()
	return container.NewBorder(
		container.NewVBox(widget.NewLabelWithStyle("Движение товаров по складу", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}), addBtn),
		nil, nil, nil, list,
	)
}
