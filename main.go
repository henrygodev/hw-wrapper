package main

import (
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/gocolly/colly/v2"
)

func main() {
	// Instanciar
	c := colly.NewCollector(
		colly.AllowedDomains("hwpriceguide.com"),
		colly.UserAgent("Mozilla/5.0"),
	)

	// Metodo de colly - peticion
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Buscando:", r.URL.Query().Get("q"))
		fmt.Println("URL:", r.URL)

	})

	// Metodo de colly - respuesta
	c.OnResponse(func(r *colly.Response) {
		fmt.Println("HTTP:", r.StatusCode)
	})

	// Capturar errores
	c.OnError(func(r *colly.Response, err error) {
		log.Println("Error HTTP code %d: %v", r.StatusCode, err)
	})

	// Buscar cantidad de busquedas faltantes
	c.OnHTML("span.hidden.xl\\:inline-flex", func(h *colly.HTMLElement) {
		text := strings.TrimSpace(h.Text)

		var searchesLeft int
		_, err := fmt.Sscanf(text, "%d searches left", &searchesLeft)

		if err != nil {
			log.Printf("No se pudo interpretar el indicador: %s", text)
			return
		}

		fmt.Println("Busquedas restantes:", searchesLeft)
	})

	// Buscar tabla
	c.OnHTML("#search-gallery-view .search-page-gallery-item", func(h *colly.HTMLElement) {
		name := strings.TrimSpace(h.ChildText("h3"))
		image := h.ChildAttr("img", "src")
		link := h.ChildAttr("h3 a", "href")

		metadata := strings.TrimSpace(h.ChildText("div.mt-3 p"))

		fmt.Println("------------------------------------------------------------------------------------------------------------------")
		fmt.Println("Nombre:", name)
		fmt.Println("Imagen:", image)
		fmt.Println("URL:", link)
		fmt.Println("Detalles:", metadata)

	})

	// Construir la url
	searchURL := "https://example.com/search/"

	params := url.Values{}
	params.Set("q", "road fighter")

	target := searchURL + "?" + params.Encode()

	if err := c.Visit(target); err != nil {
		log.Fatal(err)
	}

	c.Wait()
}
