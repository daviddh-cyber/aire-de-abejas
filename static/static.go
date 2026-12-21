// Package static mete los archivos estaticos (estilos, htmx e imagenes) adentro del binario.
// Asi el servidor es un unico archivo que no depende de la carpeta desde donde se lo ejecute.
package static

import "embed"

// FS tiene las carpetas css, js e img; los archivos se piden como /static/css/styles.css
//
//go:embed css js img
var FS embed.FS
