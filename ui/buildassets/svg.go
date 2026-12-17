package buildassets

import (
	laptop "webtyp.com/icons/laptop/buildassets"
	location "webtyp.com/icons/location/buildassets"
	network "webtyp.com/icons/network/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg entrega al build los dibujos de las tres pantallas, tomados del
// conjunto compartido webtyp/icons: Equipos (laptop), Zonas (location) e
// Interfaces de red (network).
//
// Ejemplo: sprite := buildassets.IconSvg()
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(laptop.Def(), location.Def(), network.Def())
}
