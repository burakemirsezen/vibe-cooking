package app

import (
	"html"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	webassets "github.com/burakemirsezen/vibe-cooking/web"
)

type frontendHandler struct {
	files fs.FS
}

type recipeMetadata struct {
	Language, Title, Description, CanonicalURL, ImageURL string
}

func newFrontendHandler() *frontendHandler {
	files, err := fs.Sub(webassets.Files, "dist")
	if err != nil {
		panic(err)
	}
	return &frontendHandler{files: files}
}

func (handler frontendHandler) ServeRecipe(response http.ResponseWriter, request *http.Request, metadata recipeMetadata) {
	index, err := fs.ReadFile(handler.files, "index.html")
	if err != nil {
		http.Error(response, "frontend has not been built; run npm run build", http.StatusServiceUnavailable)
		return
	}
	title := html.EscapeString(metadata.Title)
	description := html.EscapeString(metadata.Description)
	canonical := html.EscapeString(metadata.CanonicalURL)
	page := string(index)
	page = strings.Replace(page, `<html lang="en">`, `<html lang="`+html.EscapeString(metadata.Language)+`">`, 1)
	page = strings.Replace(page, `<title>Vibe Cooking</title>`, `<title>`+title+` | Vibe Cooking</title>`, 1)
	page = strings.Replace(page, `<meta name="description" content="A public collection of recipes in English and Turkish." />`, `<meta name="description" content="`+description+`" />`, 1)
	card := "summary"
	if metadata.ImageURL != "" {
		card = "summary_large_image"
	}
	metadataHTML := `<meta property="og:type" content="article" />` +
		`<meta property="og:title" content="` + title + `" />` +
		`<meta property="og:description" content="` + description + `" />` +
		`<meta name="twitter:card" content="` + card + `" />` +
		`<meta name="twitter:title" content="` + title + `" />` +
		`<meta name="twitter:description" content="` + description + `" />`
	if metadata.CanonicalURL != "" {
		metadataHTML = `<link rel="canonical" href="` + canonical + `" />` +
			`<meta property="og:url" content="` + canonical + `" />` + metadataHTML
	}
	if metadata.ImageURL != "" {
		imageURL := html.EscapeString(metadata.ImageURL)
		metadataHTML += `<meta property="og:image" content="` + imageURL + `" />` +
			`<meta name="twitter:image" content="` + imageURL + `" />`
	}
	page = strings.Replace(page, "</head>", metadataHTML+"</head>", 1)
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "public, max-age=30")
	response.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = response.Write([]byte(page))
	}
}

func (handler frontendHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		http.NotFound(response, request)
		return
	}
	if request.URL.Path == "/favicon.svg" {
		response.Header().Set("Content-Type", "image/svg+xml")
		response.Header().Set("Cache-Control", "public, max-age=86400")
		if request.Method == http.MethodGet {
			_, _ = response.Write(webassets.FaviconSVG)
		}
		return
	}
	requestedPath := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
	if requestedPath != "." && requestedPath != "" {
		if info, err := fs.Stat(handler.files, requestedPath); err == nil && !info.IsDir() {
			if contentType := mime.TypeByExtension(path.Ext(requestedPath)); contentType != "" {
				response.Header().Set("Content-Type", contentType)
			}
			response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			http.FileServer(http.FS(handler.files)).ServeHTTP(response, request)
			return
		}
		if path.Ext(requestedPath) != "" {
			http.NotFound(response, request)
			return
		}
	}
	index, err := fs.ReadFile(handler.files, "index.html")
	if err != nil {
		http.Error(response, "frontend has not been built; run npm run build", http.StatusServiceUnavailable)
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "no-cache")
	_, _ = response.Write(index)
}
