package views

// photo es una foto de la galeria; las imagenes van en static/img
type photo struct {
	Src string
	Alt string // descripcion para quien no puede ver la imagen y para los buscadores
}

// galleryPhotos son las fotos de la galeria, en el orden en que se muestran.
// COMPLETAR: reemplazar por las fotos reales (en WebP y de no mas de ~1600 px de ancho)
var galleryPhotos = []photo{
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: la cabina"},
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: las colmenas"},
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: una sesión"},
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: el lugar"},
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: detalle de las abejas"},
	{Src: "/static/img/placeholder.svg", Alt: "Foto pendiente: el entorno"},
}

// question es una pregunta frecuente con su respuesta
type question struct {
	Question string
	Answer   string
}

// faqs son las preguntas frecuentes.
// COMPLETAR: las respuestas salen de lo que defina el dueño y de lo que pregunten los clientes en cal.com
var faqs = []question{
	{"¿Hay contacto con las abejas?", "COMPLETAR"},
	{"¿Qué tengo que llevar?", "COMPLETAR"},
	{"¿Pueden ir chicos?", "COMPLETAR"},
	{"¿Puedo cancelar o cambiar el turno?", "COMPLETAR"},
	{"¿Cómo se paga?", "COMPLETAR"},
}
