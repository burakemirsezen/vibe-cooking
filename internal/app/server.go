package app

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

const maxJSONBody = 100_000

type Server struct {
	store         *FileStore
	actionToken   string
	imageClient   *http.Client
	logger        *slog.Logger
	publicBaseURL string
	imageSlots    chan struct{}
	handler       http.Handler
}

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewServer(store *FileStore, actionToken string, imageClient *http.Client) *Server {
	if imageClient == nil {
		imageClient = newImageHTTPClient()
	}
	server := &Server{
		store:       store,
		actionToken: actionToken,
		imageClient: imageClient,
		logger:      slog.Default(),
		imageSlots:  make(chan struct{}, 2),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("GET /readyz", server.ready)
	mux.HandleFunc("GET /api/recipes", server.webListRecipes)
	mux.HandleFunc("GET /api/recipes/{id}", server.webGetRecipe)
	mux.HandleFunc("POST /api/recipes/{id}/feedback", server.webFeedback)
	mux.HandleFunc("GET /api/recipes/{id}/export.md", server.markdownExport)
	mux.HandleFunc("GET /media/{id}/{filename}", server.media)
	mux.Handle("GET /api/actions/recipes", server.requireActionToken(http.HandlerFunc(server.listRecipes)))
	mux.Handle("POST /api/actions/recipes", server.requireActionToken(http.HandlerFunc(server.createRecipe)))
	mux.Handle("GET /api/actions/recipes/{id}", server.requireActionToken(http.HandlerFunc(server.getRecipe)))
	mux.Handle("POST /api/actions/recipes/{id}/update", server.requireActionToken(http.HandlerFunc(server.updateRecipe)))
	mux.Handle("DELETE /api/actions/recipes/{id}", server.requireActionToken(http.HandlerFunc(server.deleteRecipe)))
	mux.Handle("POST /api/actions/recipes/{id}/feedback", server.requireActionToken(http.HandlerFunc(server.actionFeedback)))
	mux.HandleFunc("GET /api/{rest...}", apiNotFound)
	mux.HandleFunc("POST /api/{rest...}", apiNotFound)
	mux.Handle("GET /", newFrontendHandler())
	server.handler = server.securityHeaders(mux)
	return server
}

func (s *Server) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	s.handler.ServeHTTP(response, request)
}

func (s *Server) SetPublicBaseURL(publicBaseURL string) {
	s.publicBaseURL = publicBaseURL
}

func (s *Server) health(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(response, `{"status":"ok"}`+"\n")
}

func (s *Server) ready(response http.ResponseWriter, _ *http.Request) {
	if err := s.store.Ready(); err != nil {
		writeAPIError(response, http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "recipe storage is not ready")
		return
	}
	writeJSON(response, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) createRecipe(response http.ResponseWriter, request *http.Request) {
	var input CreateRecipeInput
	if !decodeJSON(response, request, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Summary = strings.TrimSpace(input.Summary)
	if err := validateCreateInput(input); err != nil {
		s.handleAPIError(response, err)
		return
	}
	image, err := s.downloadRecipeImage(request, input.OpenAIFileIDRefs, input.ImageAlt, input.ImageSourceType)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	recipe, err := s.store.Create(input, image)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusCreated, map[string]any{
		"recipe": recipe,
		"url":    s.recipeURL(recipe.ID),
	})
}

func (s *Server) downloadRecipeImage(request *http.Request, refs []OpenAIFileRef, alt, sourceType string) (*StoredImage, error) {
	if len(refs) > 1 {
		return nil, &ValidationError{Message: "only one recipe image is supported"}
	}
	if len(refs) == 0 {
		return nil, nil
	}
	if sourceType != "" && sourceType != "generated" && sourceType != "uploaded" {
		return nil, &ValidationError{Message: "image source type must be generated or uploaded"}
	}
	select {
	case s.imageSlots <- struct{}{}:
		defer func() { <-s.imageSlots }()
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
	return downloadOpenAIImage(request.Context(), s.imageClient, refs[0], alt, sourceType)
}

func (s *Server) listRecipes(response http.ResponseWriter, request *http.Request) {
	if len([]rune(request.URL.Query().Get("query"))) > 200 {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "query must be 200 characters or fewer")
		return
	}
	rating := Rating(request.URL.Query().Get("rating"))
	if rating != "" && !validRating(rating) {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "rating must be liked, neutral, or disliked")
		return
	}
	recipes, err := s.store.List(request.URL.Query().Get("query"), rating)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	pageSize := 20
	if raw := request.URL.Query().Get("pageSize"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 50 {
			writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "pageSize must be between 1 and 50")
			return
		}
		pageSize = value
	}
	if len(recipes) > pageSize {
		recipes = recipes[:pageSize]
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipes": recipes, "count": len(recipes)})
}

func (s *Server) getRecipe(response http.ResponseWriter, request *http.Request) {
	recipe, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe, "url": s.recipeURL(recipe.ID)})
}

func (s *Server) updateRecipe(response http.ResponseWriter, request *http.Request) {
	var input UpdateRecipeInput
	if !decodeJSON(response, request, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Summary = strings.TrimSpace(input.Summary)
	if err := validateCreateInput(input.recipeInput()); err != nil {
		s.handleAPIError(response, err)
		return
	}
	if input.ExpectedUpdatedAt.IsZero() {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "expectedUpdatedAt is required")
		return
	}
	if input.RemoveImage && len(input.OpenAIFileIDRefs) > 0 {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "removeImage cannot be used with a replacement image")
		return
	}
	image, err := s.downloadRecipeImage(request, input.OpenAIFileIDRefs, input.ImageAlt, input.ImageSourceType)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	recipe, err := s.store.Update(request.PathValue("id"), input, image)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe, "url": s.recipeURL(recipe.ID)})
}

func (s *Server) deleteRecipe(response http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")
	if err := s.store.Delete(id); err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]string{"deletedId": id})
}

func (s *Server) actionFeedback(response http.ResponseWriter, request *http.Request) {
	var input FeedbackInput
	if !decodeJSON(response, request, &input) {
		return
	}
	recipe, err := s.store.AddFeedback(request.PathValue("id"), input)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe, "url": s.recipeURL(recipe.ID)})
}

func (s *Server) requireActionToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		authorization := request.Header.Get("Authorization")
		provided, hasBearer := strings.CutPrefix(authorization, "Bearer ")
		valid := hasBearer && s.actionToken != "" && len(provided) == len(s.actionToken) && subtle.ConstantTimeCompare([]byte(provided), []byte(s.actionToken)) == 1
		if !valid {
			response.Header().Set("WWW-Authenticate", `Bearer realm="vibe-cooking"`)
			writeAPIError(response, http.StatusUnauthorized, "UNAUTHORIZED", "a valid action API token is required")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func apiNotFound(response http.ResponseWriter, _ *http.Request) {
	writeAPIError(response, http.StatusNotFound, "NOT_FOUND", "API endpoint not found")
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		response.Header().Set("Referrer-Policy", "no-referrer")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(response, request)
	})
}

func decodeJSON(response http.ResponseWriter, request *http.Request, target any) bool {
	request.Body = http.MaxBytesReader(response, request.Body, maxJSONBody)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeAPIError(response, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "request body must be smaller than 100,000 bytes")
			return false
		}
		writeAPIError(response, http.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON with known fields")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeAPIError(response, http.StatusBadRequest, "INVALID_JSON", "request body must contain one JSON object")
		return false
	}
	return true
}

func (s *Server) handleAPIError(response http.ResponseWriter, err error) {
	var validationError *ValidationError
	switch {
	case errors.As(err, &validationError):
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", validationError.Message)
	case errors.Is(err, ErrNotFound):
		writeAPIError(response, http.StatusNotFound, "NOT_FOUND", "recipe not found")
	case errors.Is(err, ErrConflict):
		writeAPIError(response, http.StatusConflict, "CONFLICT", "recipe changed since it was read; fetch it again before updating")
	default:
		s.logger.Error("request failed", "error", err)
		writeAPIError(response, http.StatusInternalServerError, "INTERNAL_ERROR", "the request could not be completed")
	}
}

func writeAPIError(response http.ResponseWriter, status int, code, message string) {
	payload := apiError{}
	payload.Error.Code = code
	payload.Error.Message = message
	writeJSON(response, status, payload)
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func (s *Server) webListRecipes(response http.ResponseWriter, _ *http.Request) {
	recipes, err := s.store.List("", "")
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	summaries := make([]RecipeSummary, len(recipes))
	for index, recipe := range recipes {
		summaries[index] = recipe.SummaryView()
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipes": summaries, "count": len(summaries)})
}

func (s *Server) webGetRecipe(response http.ResponseWriter, request *http.Request) {
	recipe, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe})
}

func (s *Server) webFeedback(response http.ResponseWriter, request *http.Request) {
	var input FeedbackInput
	if !decodeJSON(response, request, &input) {
		return
	}
	recipe, err := s.store.AddFeedback(request.PathValue("id"), input)
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe})
}

func (s *Server) media(response http.ResponseWriter, request *http.Request) {
	path, err := s.store.ImagePath(request.PathValue("id"), request.PathValue("filename"))
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(response, request, path)
}

func (s *Server) markdownExport(response http.ResponseWriter, request *http.Request) {
	recipe, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	response.Header().Set("Content-Disposition", `attachment; filename="recipe.md"`)
	_, _ = io.WriteString(response, recipeMarkdown(recipe))
}

func (s *Server) recipeURL(id string) string {
	return strings.TrimRight(s.publicBaseURL, "/") + "/recipes/" + id
}
