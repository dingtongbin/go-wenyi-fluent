// SPDX-License-Identifier: Apache-2.0

package main

import (
	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func (g *gallery) onDialogNameChanged(value string) {
	cur, err := g.store.Get(g.slice, keyDialogName)
	if err != nil || cur.String == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogName, wenyi.StringValue(value))
	})
}

func (g *gallery) onDialogPinChanged(value bool) {
	cur, err := g.store.Get(g.slice, keyDialogPin)
	if err != nil || cur.Bool == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogPin, wenyi.BoolValue(value))
	})
}

func (g *gallery) onDialogNotifyChanged(value bool) {
	cur, err := g.store.Get(g.slice, keyDialogNotify)
	if err != nil || cur.Bool == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogNotify, wenyi.BoolValue(value))
	})
}

// buildDialog creates the single ContentDialog overlay hosted by the shell
// root so its scrim covers the whole window on every section.
func (g *gallery) buildDialog(parent *wenyi.Element) {
	g.noteComponent(fluent.RuntimeDialog)
	inst, err := g.rtc.Dialog(parent, 0, g.loc.dialogTitle(), g.loc.dialogMessage(),
		fluent.ConfirmLabel(g.loc.dialogConfirm()),
		fluent.CancelLabel(g.loc.dialogCancel()),
		fluent.DialogBody(func(body *wenyi.Element) {
			g.field(body, g.loc.dialogItemLabel(), func(slot *wenyi.Element) {
				input := g.textBoxInstance(slot, g.sliceString(keyDialogName),
					fluent.Placeholder(g.loc.dialogItemPlaceholder()),
					fluent.OnTextChange(g.onDialogNameChanged),
				)
				g.view.dialogInput = input
				g.bindSlice(input, wenyi.PropText, keyDialogName)
			})
			row := g.row(body, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			pin := g.checkboxInstance(row, g.loc.dialogPinLabel(), g.sliceBool(keyDialogPin),
				fluent.OnChange(g.onDialogPinChanged))
			g.view.dialogPin = pin
			g.bindSlice(pin, wenyi.PropChecked, keyDialogPin)
			notify := g.switchInstance(row, g.loc.dialogNotifyLabel(), g.sliceBool(keyDialogNotify),
				fluent.SizeSmall,
				fluent.OnChange(g.onDialogNotifyChanged))
			g.view.dialogNotify = notify
			g.bindSlice(notify, wenyi.PropChecked, keyDialogNotify)
		}),
		fluent.OnConfirm(func(*wenyi.Element) { g.confirmCreate() }),
		fluent.OnCancel(func(*wenyi.Element) { g.cancelDialog() }),
	)
	id := g.add(inst, err)
	g.view.dialog = id
	if id == 0 {
		return
	}
	if root, ok := g.rtc.Root(id); ok && root.Valid() {
		_ = root.SetDebugName("gallery.dialog")
	}
	g.bindSlice(id, wenyi.PropOpen, keyDialogOpen)
	if root, ok := g.rtc.Root(id); ok && root.Valid() {
		const (
			eventClosed         = uint32(0x0107)
			eventClassLifecycle = uint32(13)
		)
		_, _ = root.Subscribe(wenyi.EventClassMask(eventClassLifecycle), eventClosed, func(wenyi.Event) {
			g.onDialogNativeClosed()
		})
	}
}
