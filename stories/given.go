// Package stories trae las historias de usuario del inventario de equipos (H-DEVICE-<NN>) y lo que las historias de
// otros dominios necesitan de él, hecho por su propia pantalla. Corre con webtyp.com/apptest.
package stories

import (
	devicemanager "github.com/veltylabs/device_manager"
	"github.com/veltylabs/device_manager/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/targetlist"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva o cierra la abierta.
const crudToggle = "cv-crudtoggle"

// Textos de las opciones de radio del formulario de equipos (kinds.DeviceType, kinds.DeviceAccess), en inglés.
const (
	typeComputer    = "Computer"
	accessLocalOnly = "Local network only"
)

var (
	clsRow         = targetlist.NameTargetList.Class(targetlist.PartRow)
	clsRadioOption = widget.NameField.Class(widget.PartRadioOption)
)

// Given es lo que las historias de device_manager necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin func(ses *apptest.Session)
	// PrepareDeviceChoice deja lista, desde la sesión del administrador, la pantalla donde la app ofrece los equipos
	// activos para elegir uno (mjosefa-cms: un box con un PC en el mapa, room_layout/stories.PrepareRoomWithThisPC).
	PrepareDeviceChoice func(admin *apptest.Session)
	// OpenDeviceChoice deja a la vista ese selector y devuelve el nombre de su campo (mjosefa-cms: «Equipo de red» del
	// PC, room_layout/stories.OpenPCDeviceChoice).
	OpenDeviceChoice func(admin *apptest.Session) (field string)
	// CloseDeviceChoice deja la pantalla como estaba antes de OpenDeviceChoice (mjosefa-cms: vuelve a «Operación»,
	// room_layout/stories.ClosePCDeviceChoice).
	CloseDeviceChoice func(admin *apptest.Session)
}

// All son las historias de usuario del inventario de equipos.
var All = apptest.Stories[Given]{InactiveDeviceIsNotOffered}

// AddDevice agrega en «Equipos» un computador de red local llamado name; active marca «Activo» (sin marcarla nace
// inactivo, cerrado por defecto).
func AddDevice(admin *apptest.Session, name string, active bool) {
	admin.OpenScreen(ui.DevicesID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.FillField(devicemanager.Device_.Name, name)
	admin.Find(clsRadioOption).WithText(typeComputer).Click()
	admin.Find(clsRadioOption).WithText(accessLocalOnly).Click()
	if active {
		admin.Check(devicemanager.Device_.IsActive)
	}
	admin.Find(clsRow).WithText(name).ExpectVisible()
	admin.FindButton(crudToggle).Click()
}

// ActivateDevice marca «Activo» al equipo llamado name en «Equipos», desde la sesión del administrador.
func ActivateDevice(admin *apptest.Session, name string) {
	admin.OpenScreen(ui.DevicesID)
	admin.Find(clsRow).WithText(name).Click()
	admin.FindField(devicemanager.Device_.Name).ExpectValue(name) // la ficha de ese equipo quedó abierta
	admin.Check(devicemanager.Device_.IsActive)
}
