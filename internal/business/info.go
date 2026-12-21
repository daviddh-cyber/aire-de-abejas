// Package business tiene los datos del emprendimiento que se muestran en la pagina.
// Todo lo que diga "COMPLETAR" falta que lo defina el dueño del emprendimiento.
package business

import "net/url"

// Info son los datos de contacto y de atencion del emprendimiento
type Info struct {
	Name        string
	Tagline     string
	Description string // para buscadores y para la vista previa al compartir el link

	Address  string
	Schedule string // horario de atencion en texto, tal como se muestra
	// SessionMinutes y PeoplePerSlot por ahora solo se muestran;
	// en el paso 2 los turnos los van a leer de la base de datos
	SessionMinutes int
	PeoplePerSlot  int

	// WhatsAppNumber va en formato internacional sin "+" ni espacios (ej.: 5492211234567); vacio oculta el boton
	WhatsAppNumber string
	Email          string
	Instagram      string // link completo; vacio lo oculta
	Facebook       string // link completo; vacio lo oculta

	// MapsQuery es lo que se busca en Google Maps: idealmente las coordenadas del pin ("-35.123,-58.456")
	MapsQuery string

	// BookingURL es a donde llevan los botones de "Reservar": el link de cal.com o "/turnos"
	BookingURL string
}

// Default devuelve los datos actuales del emprendimiento
func Default(bookingURL string) Info {
	return Info{
		Name:        "Aire de Abejas",
		Tagline:     "COMPLETAR: frase corta de presentación",
		Description: "COMPLETAR: una o dos oraciones sobre qué es Aire de Abejas.",

		Address:        "Ruta 3 km 191",
		Schedule:       "Lunes a viernes de 16 a 19 h",
		SessionMinutes: 30,
		PeoplePerSlot:  2,

		WhatsAppNumber: "",
		Email:          "",
		Instagram:      "",
		Facebook:       "",

		// COMPLETAR: cambiar por las coordenadas del pin exacto
		MapsQuery: "Ruta 3 km 191",

		BookingURL: bookingURL,
	}
}

// WhatsAppURL arma el link que abre un chat de WhatsApp con el numero del emprendimiento
func (i Info) WhatsAppURL() string {
	return "https://wa.me/" + i.WhatsAppNumber
}

// MapsURL arma el link "Cómo llegar": en el celular abre la app de mapas
func (i Info) MapsURL() string {
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(i.MapsQuery)
}

// EmailURL arma el link que abre el programa de correo
func (i Info) EmailURL() string {
	return "mailto:" + i.Email
}
