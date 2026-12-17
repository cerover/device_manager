package stories

import "webtyp.com/apptest"

// InactiveDeviceIsNotOffered: un equipo creado sin marcar «Activo» nace inactivo y la app no lo ofrece donde se elige
// un equipo (el mismo filtro que arma la lista blanca del router, NetworkHosts.Hosts); al activarlo, sí.
var InactiveDeviceIsNotOffered = apptest.Story[Given]{
	ID:   "H-DEVICE-01",
	Says: "Un equipo creado sin marcar «Activo» queda inactivo y no se ofrece hasta activarlo",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		AddDevice(admin, "PC control", true)
		AddDevice(admin, "Notebook pasillo", false)
		g.PrepareDeviceChoice(admin)

		field := g.OpenDeviceChoice(admin)
		admin.ExpectOption(field, "PC control") // la lista de equipos ya llegó
		admin.ExpectNoOption(field, "Notebook pasillo")
		g.CloseDeviceChoice(admin)

		ActivateDevice(admin, "Notebook pasillo")
		field = g.OpenDeviceChoice(admin)
		admin.ExpectOption(field, "Notebook pasillo")
		g.CloseDeviceChoice(admin)
	},
}
