package app

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burakemirsezen/vibe-cooking/docs"
)

const (
	maxJSONBody              = 100_000
	openAPIServerPlaceholder = "https://recipes-api.your-domain.invalid"
)

var ErrImageBusy = errors.New("image processing is busy")

type Server struct {
	store         *FileStore
	actionToken   string
	imageClient   *http.Client
	logger        *slog.Logger
	publicBaseURL string
	imageSlots    chan struct{}
	handler       http.Handler
	cacheMu       sync.Mutex
	readyAt       time.Time
	readyErr      error
	summariesAt   time.Time
	summaries     []RecipeSummary
}

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type actionNutritionInput struct {
	CaloriesKcal      *float64 `json:"caloriesKcal"`
	ProteinGrams      *float64 `json:"proteinGrams"`
	CarbohydrateGrams *float64 `json:"carbohydrateGrams"`
	FatGrams          *float64 `json:"fatGrams"`
	FiberGrams        *float64 `json:"fiberGrams"`
}

type actionCreateRecipeInput struct {
	Translations        *RecipeTranslations   `json:"translations"`
	NutritionPerServing *actionNutritionInput `json:"nutritionPerServing"`
	Servings            int                   `json:"servings"`
	PrepTimeMinutes     int                   `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes     int                   `json:"cookTimeMinutes,omitempty"`
	ImageSourceType     string                `json:"imageSourceType,omitempty"`
	OpenAIFileIDRefs    []OpenAIFileRef       `json:"openaiFileIdRefs,omitempty"`
}

type actionUpdateRecipeInput struct {
	ExpectedUpdatedAt   time.Time                `json:"expectedUpdatedAt"`
	Translations        *actionTranslationsPatch `json:"translations"`
	NutritionPerServing *actionNutritionInput    `json:"nutritionPerServing"`
	Servings            *int                     `json:"servings"`
	PrepTimeMinutes     *int                     `json:"prepTimeMinutes"`
	CookTimeMinutes     *int                     `json:"cookTimeMinutes"`
	ImageSourceType     *string                  `json:"imageSourceType"`
	OpenAIFileIDRefs    *[]OpenAIFileRef         `json:"openaiFileIdRefs"`
	RemoveImage         *bool                    `json:"removeImage"`
}

type actionTranslationsPatch struct {
	EN *actionRecipeContentPatch `json:"en"`
	TR *actionRecipeContentPatch `json:"tr"`
}

type actionRecipeContentPatch struct {
	Title       *string       `json:"title"`
	Summary     *string       `json:"summary"`
	Ingredients *[]Ingredient `json:"ingredients"`
	Steps       *[]string     `json:"steps"`
	Tags        *[]string     `json:"tags"`
	ImageAlt    *string       `json:"imageAlt"`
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
	frontend := newFrontendHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("GET /readyz", server.ready)
	mux.HandleFunc("GET /api/recipes", server.webListRecipes)
	mux.HandleFunc("GET /api/recipes/{id}", server.webGetRecipe)
	mux.HandleFunc("GET /media/{id}/{filename}", server.media)
	for _, language := range []string{"en", "tr"} {
		mux.HandleFunc("GET /"+language+"/recipes/{id}", func(response http.ResponseWriter, request *http.Request) {
			server.localizedRecipePage(frontend, language, response, request)
		})
	}
	mux.HandleFunc("GET /api/actions/openapi.yaml", server.openAPISchema)
	mux.HandleFunc("HEAD /api/actions/openapi.yaml", server.openAPISchema)
	mux.Handle("GET /api/actions/recipes", server.requireActionToken(http.HandlerFunc(server.listRecipes)))
	mux.Handle("POST /api/actions/recipes", server.requireActionToken(http.HandlerFunc(server.createRecipe)))
	mux.Handle("GET /api/actions/recipes/{id}", server.requireActionToken(http.HandlerFunc(server.getRecipe)))
	mux.Handle("POST /api/actions/recipes/{id}/update", server.requireActionToken(http.HandlerFunc(server.updateRecipe)))
	mux.Handle("DELETE /api/actions/recipes/{id}", server.requireActionToken(http.HandlerFunc(server.deleteRecipe)))
	mux.Handle("POST /api/actions/recipes/{id}/feedback", server.requireActionToken(http.HandlerFunc(server.actionFeedback)))
	mux.HandleFunc("GET /api/{rest...}", apiNotFound)
	mux.HandleFunc("POST /api/{rest...}", apiNotFound)
	mux.Handle("GET /", frontend)
	server.handler = server.securityHeaders(mux)
	return server
}

func (s *Server) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	s.handler.ServeHTTP(response, request)
}

func (s *Server) SetPublicBaseURL(publicBaseURL string) {
	s.publicBaseURL = publicBaseURL
}

func (s *Server) openAPISchema(response http.ResponseWriter, request *http.Request) {
	origin := s.publicBaseURL
	if origin == "" {
		var err error
		origin, err = openAPIRequestOrigin(request)
		if err != nil {
			writeAPIError(response, http.StatusBadRequest, "INVALID_HOST", "request host is invalid")
			return
		}
	}
	schema := strings.Replace(docs.OpenAPIYAML(), openAPIServerPlaceholder, origin, 1)
	response.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	response.Header().Set("Cache-Control", "public, max-age=300")
	response.Header().Set("Content-Length", strconv.Itoa(len(schema)))
	if request.Method == http.MethodHead {
		return
	}
	_, _ = io.WriteString(response, schema)
}

func openAPIRequestOrigin(request *http.Request) (string, error) {
	hostname, err := validRequestHost(request.Host)
	if err != nil {
		return "", err
	}
	protocol := "https"
	ip := net.ParseIP(hostname)
	if strings.EqualFold(strings.TrimSuffix(hostname, "."), "localhost") || ip != nil && ip.IsLoopback() {
		protocol = "http"
	}
	return protocol + "://" + request.Host, nil
}

func validRequestHost(hostport string) (string, error) {
	if hostport == "" || len(hostport) > 261 || strings.TrimSpace(hostport) != hostport {
		return "", errors.New("invalid host")
	}

	hostname := hostport
	if strings.HasPrefix(hostport, "[") {
		closingBracket := strings.IndexByte(hostport, ']')
		if closingBracket < 0 {
			return "", errors.New("invalid host")
		}
		hostname = hostport[1:closingBracket]
		if ip := net.ParseIP(hostname); ip == nil || !strings.Contains(hostname, ":") {
			return "", errors.New("invalid host")
		}
		if !validRequestPort(hostport[closingBracket+1:]) {
			return "", errors.New("invalid host")
		}
		return hostname, nil
	}

	if strings.Count(hostport, ":") > 1 {
		return "", errors.New("invalid host")
	}
	if hostnameWithoutPort, port, found := strings.Cut(hostport, ":"); found {
		if !validRequestPort(":" + port) {
			return "", errors.New("invalid host")
		}
		hostname = hostnameWithoutPort
	}
	if net.ParseIP(hostname) != nil {
		return hostname, nil
	}
	if !validDNSHostname(hostname) {
		return "", errors.New("invalid host")
	}
	return hostname, nil
}

func validRequestPort(port string) bool {
	if port == "" {
		return true
	}
	if !strings.HasPrefix(port, ":") || len(port) == 1 {
		return false
	}
	value, err := strconv.Atoi(port[1:])
	return err == nil && value >= 1 && value <= 65535
}

func validDNSHostname(hostname string) bool {
	if hostname == "" || len(hostname) > 253 {
		return false
	}
	hostname = strings.TrimSuffix(hostname, ".")
	if hostname == "" {
		return false
	}
	for _, label := range strings.Split(hostname, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			if character > 127 || character != '-' && (character < '0' || character > '9') && (character < 'A' || character > 'Z') && (character < 'a' || character > 'z') {
				return false
			}
		}
	}
	return true
}

func (s *Server) health(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(response, `{"status":"ok"}`+"\n")
}

func (s *Server) ready(response http.ResponseWriter, _ *http.Request) {
	s.cacheMu.Lock()
	if time.Since(s.readyAt) >= 5*time.Second {
		s.readyErr = s.store.Ready()
		s.readyAt = time.Now()
	}
	err := s.readyErr
	s.cacheMu.Unlock()
	if err != nil {
		writeAPIError(response, http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "recipe storage is not ready")
		return
	}
	writeJSON(response, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) createRecipe(response http.ResponseWriter, request *http.Request) {
	var actionInput actionCreateRecipeInput
	if !decodeJSON(response, request, &actionInput) {
		return
	}
	input, err := actionInput.recipeInput()
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	input, err = prepareCreateInput(input)
	if err != nil {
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
		if isCommitStatusUnknown(err) {
			s.invalidatePublicCache()
		}
		s.handleAPIError(response, err)
		return
	}
	s.invalidatePublicCache()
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
	default:
		return nil, ErrImageBusy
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
	var actionInput actionUpdateRecipeInput
	if !decodeJSON(response, request, &actionInput) {
		return
	}
	if actionInput.ExpectedUpdatedAt.IsZero() {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "expectedUpdatedAt is required")
		return
	}
	if err := actionInput.validatePatch(); err != nil {
		s.handleAPIError(response, err)
		return
	}
	if actionInput.removeImage() && len(actionInput.openAIFileIDRefs()) > 0 {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "removeImage cannot be used with a replacement image")
		return
	}
	current, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	if !current.UpdatedAt.Equal(actionInput.ExpectedUpdatedAt.UTC()) {
		s.handleAPIError(response, ErrConflict)
		return
	}
	if current.NutritionPerServing != nil && actionInput.affectsNutrition() && actionInput.NutritionPerServing == nil {
		s.handleAPIError(response, &ValidationError{Message: "nutritionPerServing is required when servings or ingredients are supplied for a recipe with nutrition"})
		return
	}
	input, err := actionInput.merge(current)
	if err != nil {
		s.handleAPIError(response, err)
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
	s.invalidatePublicCache()
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe, "url": s.recipeURL(recipe.ID)})
}

func (s *Server) deleteRecipe(response http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")
	if err := s.store.Delete(id); err != nil {
		s.handleAPIError(response, err)
		return
	}
	s.invalidatePublicCache()
	writeJSON(response, http.StatusOK, map[string]string{"deletedId": id})
}

func validateActionRecipeContract(translations *RecipeTranslations, nutrition *Nutrition, servings int) error {
	if translations == nil {
		return &ValidationError{Message: "English and Turkish translations are required"}
	}
	if nutrition == nil {
		return &ValidationError{Message: "estimated nutrition per serving is required"}
	}
	if servings <= 0 {
		return &ValidationError{Message: "servings must be greater than zero"}
	}
	return nil
}

func (input actionCreateRecipeInput) recipeInput() (CreateRecipeInput, error) {
	nutrition, err := input.NutritionPerServing.nutrition()
	if err != nil {
		return CreateRecipeInput{}, err
	}
	if err := validateActionRecipeContract(input.Translations, nutrition, input.Servings); err != nil {
		return CreateRecipeInput{}, err
	}
	return CreateRecipeInput{
		Translations: input.Translations, NutritionPerServing: nutrition,
		Servings: input.Servings, PrepTimeMinutes: input.PrepTimeMinutes, CookTimeMinutes: input.CookTimeMinutes,
		ImageSourceType: input.ImageSourceType, OpenAIFileIDRefs: input.OpenAIFileIDRefs,
	}, nil
}

func (input actionUpdateRecipeInput) validatePatch() error {
	if input.Servings != nil && *input.Servings <= 0 {
		return &ValidationError{Message: "servings must be greater than zero"}
	}
	if input.Translations != nil {
		if input.Translations.EN == nil && input.Translations.TR == nil {
			return &ValidationError{Message: "translations must include a changed English or Turkish field"}
		}
		if input.Translations.EN != nil && !input.Translations.EN.hasChanges() {
			return &ValidationError{Message: "English translation patch must include a changed field"}
		}
		if input.Translations.TR != nil && !input.Translations.TR.hasChanges() {
			return &ValidationError{Message: "Turkish translation patch must include a changed field"}
		}
	}
	if input.ImageSourceType != nil && len(input.openAIFileIDRefs()) == 0 {
		return &ValidationError{Message: "imageSourceType requires a replacement image"}
	}
	if !input.hasChanges() {
		return &ValidationError{Message: "at least one recipe field must be supplied"}
	}
	return nil
}

func (input actionUpdateRecipeInput) hasChanges() bool {
	return input.Translations != nil || input.NutritionPerServing != nil || input.Servings != nil ||
		input.PrepTimeMinutes != nil || input.CookTimeMinutes != nil || len(input.openAIFileIDRefs()) > 0 || input.removeImage()
}

func (input actionUpdateRecipeInput) affectsNutrition() bool {
	if input.Servings != nil {
		return true
	}
	if input.Translations == nil {
		return false
	}
	return input.Translations.EN != nil && input.Translations.EN.Ingredients != nil ||
		input.Translations.TR != nil && input.Translations.TR.Ingredients != nil
}

func (patch actionRecipeContentPatch) hasChanges() bool {
	return patch.Title != nil || patch.Summary != nil || patch.Ingredients != nil || patch.Steps != nil || patch.Tags != nil || patch.ImageAlt != nil
}

func (input actionUpdateRecipeInput) merge(recipe Recipe) (UpdateRecipeInput, error) {
	nutrition := recipe.NutritionPerServing
	if input.NutritionPerServing != nil {
		var err error
		nutrition, err = input.NutritionPerServing.nutrition()
		if err != nil {
			return UpdateRecipeInput{}, err
		}
	}
	translations := recipe.Translations
	if input.Translations != nil {
		base := RecipeContent{
			Title: recipe.Title, Summary: recipe.Summary, Ingredients: recipe.Ingredients,
			Steps: recipe.Steps, Tags: recipe.Tags, ImageAlt: recipeImageAlt(recipe),
		}
		merged := RecipeTranslations{EN: base, TR: base}
		if recipe.Translations != nil {
			merged = *recipe.Translations
		}
		if input.Translations.EN != nil {
			merged.EN = input.Translations.EN.merge(merged.EN)
		}
		if input.Translations.TR != nil {
			merged.TR = input.Translations.TR.merge(merged.TR)
		}
		translations = &merged
	}
	servings := recipe.Servings
	if input.Servings != nil {
		servings = *input.Servings
	}
	prepTimeMinutes := recipe.PrepTimeMinutes
	if input.PrepTimeMinutes != nil {
		prepTimeMinutes = *input.PrepTimeMinutes
	}
	cookTimeMinutes := recipe.CookTimeMinutes
	if input.CookTimeMinutes != nil {
		cookTimeMinutes = *input.CookTimeMinutes
	}
	imageSourceType := ""
	if input.ImageSourceType != nil {
		imageSourceType = *input.ImageSourceType
	}
	imageAlt := recipeImageAlt(recipe)
	if translations != nil {
		imageAlt = translations.EN.ImageAlt
	}
	return UpdateRecipeInput{
		ExpectedUpdatedAt: input.ExpectedUpdatedAt,
		Title:             recipe.Title, Summary: recipe.Summary, Servings: servings,
		PrepTimeMinutes: prepTimeMinutes, CookTimeMinutes: cookTimeMinutes,
		Ingredients: recipe.Ingredients, Steps: recipe.Steps, Tags: recipe.Tags,
		ImageAlt: imageAlt, ImageSourceType: imageSourceType,
		OpenAIFileIDRefs: input.openAIFileIDRefs(), RemoveImage: input.removeImage(),
		Translations: translations, NutritionPerServing: nutrition,
	}, nil
}

func (patch actionRecipeContentPatch) merge(content RecipeContent) RecipeContent {
	if patch.Title != nil {
		content.Title = *patch.Title
	}
	if patch.Summary != nil {
		content.Summary = *patch.Summary
	}
	if patch.Ingredients != nil {
		content.Ingredients = *patch.Ingredients
	}
	if patch.Steps != nil {
		content.Steps = *patch.Steps
	}
	if patch.Tags != nil {
		content.Tags = *patch.Tags
	}
	if patch.ImageAlt != nil {
		content.ImageAlt = *patch.ImageAlt
	}
	return content
}

func (input actionUpdateRecipeInput) openAIFileIDRefs() []OpenAIFileRef {
	if input.OpenAIFileIDRefs == nil {
		return nil
	}
	return *input.OpenAIFileIDRefs
}

func (input actionUpdateRecipeInput) removeImage() bool {
	return input.RemoveImage != nil && *input.RemoveImage
}

func recipeImageAlt(recipe Recipe) string {
	if recipe.Translations != nil {
		return recipe.Translations.EN.ImageAlt
	}
	if recipe.Image != nil {
		return recipe.Image.Alt
	}
	return ""
}

func (input *actionNutritionInput) nutrition() (*Nutrition, error) {
	if input == nil {
		return nil, &ValidationError{Message: "estimated nutrition per serving is required"}
	}
	if input.CaloriesKcal == nil || input.ProteinGrams == nil || input.CarbohydrateGrams == nil || input.FatGrams == nil || input.FiberGrams == nil {
		return nil, &ValidationError{Message: "all nutrition values are required"}
	}
	return &Nutrition{
		CaloriesKcal: *input.CaloriesKcal, ProteinGrams: *input.ProteinGrams,
		CarbohydrateGrams: *input.CarbohydrateGrams, FatGrams: *input.FatGrams, FiberGrams: *input.FiberGrams,
	}, nil
}

func (s *Server) actionFeedback(response http.ResponseWriter, request *http.Request) {
	var input FeedbackInput
	if !decodeJSON(response, request, &input) {
		return
	}
	recipe, err := s.store.AddFeedback(request.PathValue("id"), input)
	if err != nil {
		if isCommitStatusUnknown(err) {
			s.invalidatePublicCache()
		}
		s.handleAPIError(response, err)
		return
	}
	s.invalidatePublicCache()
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
	var commitStatusUnknown *CommitStatusUnknownError
	switch {
	case errors.As(err, &validationError):
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", validationError.Message)
	case errors.As(err, &commitStatusUnknown):
		s.logger.Error("request commit status unknown", "error", err)
		writeAPIError(response, http.StatusInternalServerError, "COMMIT_STATUS_UNKNOWN", "the change may already be saved; fetch current state before retrying")
	case errors.Is(err, ErrImageBusy):
		writeAPIError(response, http.StatusServiceUnavailable, "IMAGE_BUSY", "image processing is busy; retry later")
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

func (s *Server) webListRecipes(response http.ResponseWriter, request *http.Request) {
	query, ok := parseWebRecipeQuery(response, request)
	if !ok {
		return
	}
	s.cacheMu.Lock()
	if time.Since(s.summariesAt) >= 30*time.Second || s.summaries == nil {
		recipes, err := s.store.List("", "")
		if err != nil {
			s.cacheMu.Unlock()
			s.handleAPIError(response, err)
			return
		}
		s.summaries = make([]RecipeSummary, len(recipes))
		for index, recipe := range recipes {
			s.summaries[index] = recipe.SummaryView()
		}
		s.summariesAt = time.Now()
	}
	summaries := append([]RecipeSummary(nil), s.summaries...)
	s.cacheMu.Unlock()

	filtered := summaries[:0]
	for _, recipe := range summaries {
		if !matchesWebRating(recipe, query.rating) || !summaryMatchesQuery(recipe, query.locale, query.query) {
			continue
		}
		filtered = append(filtered, recipe)
	}
	sortRecipeSummaries(filtered, query.sort)
	count := len(filtered)
	totalPages := (count + query.pageSize - 1) / query.pageSize
	if count > 0 && query.page > totalPages {
		query.page = totalPages
	}
	paged := []RecipeSummary{}
	if query.page <= totalPages {
		start := (query.page - 1) * query.pageSize
		end := min(start+query.pageSize, count)
		paged = filtered[start:end]
	}
	response.Header().Set("Cache-Control", "public, max-age=30")
	writeJSON(response, http.StatusOK, map[string]any{
		"recipes": paged, "count": count, "page": query.page, "pageSize": query.pageSize, "totalPages": totalPages,
	})
}

type webRecipeQuery struct {
	locale   string
	query    string
	rating   string
	page     int
	pageSize int
	sort     string
}

func parseWebRecipeQuery(response http.ResponseWriter, request *http.Request) (webRecipeQuery, bool) {
	values := request.URL.Query()
	query := webRecipeQuery{
		locale: values.Get("locale"), query: strings.TrimSpace(values.Get("query")), rating: values.Get("rating"),
		page: 1, pageSize: 12, sort: values.Get("sort"),
	}
	if query.locale == "" {
		query.locale = "en"
	}
	if query.sort == "" {
		query.sort = "updated"
	}
	if query.locale != "en" && query.locale != "tr" {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "locale must be en or tr")
		return webRecipeQuery{}, false
	}
	if len([]rune(query.query)) > 200 {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "query must be 200 characters or fewer")
		return webRecipeQuery{}, false
	}
	if query.rating != "" && query.rating != "liked" && query.rating != "neutral" && query.rating != "disliked" && query.rating != "unrated" {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "rating must be liked, neutral, disliked, or unrated")
		return webRecipeQuery{}, false
	}
	if query.sort != "updated" && query.sort != "latest-cooked" && query.sort != "most-cooked" {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "sort must be updated, latest-cooked, or most-cooked")
		return webRecipeQuery{}, false
	}
	var ok bool
	if query.page, ok = parseBoundedPositiveInt(values.Get("page"), 1, 0); !ok {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "page must be a positive integer")
		return webRecipeQuery{}, false
	}
	if query.pageSize, ok = parseBoundedPositiveInt(values.Get("pageSize"), 12, 50); !ok {
		writeAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "pageSize must be between 1 and 50")
		return webRecipeQuery{}, false
	}
	return query, true
}

func parseBoundedPositiveInt(raw string, fallback, maximum int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	return value, err == nil && value > 0 && (maximum == 0 || value <= maximum)
}

func matchesWebRating(recipe RecipeSummary, rating string) bool {
	switch rating {
	case "":
		return true
	case "unrated":
		return !recipe.HasRating
	case "neutral":
		return recipe.HasRating && recipe.Rating == RatingNeutral
	default:
		return string(recipe.Rating) == rating
	}
}

func summaryMatchesQuery(recipe RecipeSummary, locale, query string) bool {
	if query == "" {
		return true
	}
	content := RecipeSummaryContent{Title: recipe.Title, Summary: recipe.Summary, Ingredients: recipe.Ingredients, Tags: recipe.Tags}
	if recipe.Translations != nil {
		if locale == "tr" {
			content = recipe.Translations.TR
		} else {
			content = recipe.Translations.EN
		}
	}
	parts := []string{content.Title, content.Summary, strings.Join(content.Tags, " ")}
	for _, ingredient := range content.Ingredients {
		parts = append(parts, ingredient.Name, ingredient.Notes)
	}
	return strings.Contains(searchFold(strings.Join(parts, " ")), searchFold(query))
}

func sortRecipeSummaries(recipes []RecipeSummary, order string) {
	sort.Slice(recipes, func(i, j int) bool {
		left, right := recipes[i], recipes[j]
		if order == "most-cooked" && left.TimesCooked != right.TimesCooked {
			return left.TimesCooked > right.TimesCooked
		}
		if order == "most-cooked" || order == "latest-cooked" {
			leftCooked, rightCooked := time.Time{}, time.Time{}
			if left.LastCookedAt != nil {
				leftCooked = *left.LastCookedAt
			}
			if right.LastCookedAt != nil {
				rightCooked = *right.LastCookedAt
			}
			if !leftCooked.Equal(rightCooked) {
				return leftCooked.After(rightCooked)
			}
		}
		if !left.UpdatedAt.Equal(right.UpdatedAt) {
			return left.UpdatedAt.After(right.UpdatedAt)
		}
		return left.ID < right.ID
	})
}

func (s *Server) invalidatePublicCache() {
	s.cacheMu.Lock()
	s.summariesAt = time.Time{}
	s.summaries = nil
	s.cacheMu.Unlock()
}

func (s *Server) webGetRecipe(response http.ResponseWriter, request *http.Request) {
	recipe, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		s.handleAPIError(response, err)
		return
	}
	response.Header().Set("Cache-Control", "public, max-age=30")
	writeJSON(response, http.StatusOK, map[string]any{"recipe": recipe})
}

func (s *Server) media(response http.ResponseWriter, request *http.Request) {
	path, err := s.store.ImagePath(request.PathValue("id"), request.PathValue("filename"))
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(response, request, path)
}

func (s *Server) localizedRecipePage(frontend *frontendHandler, language string, response http.ResponseWriter, request *http.Request) {
	recipe, err := s.store.Get(request.PathValue("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.NotFound(response, request)
			return
		}
		s.logger.Error("render recipe metadata", "recipeID", request.PathValue("id"), "error", err)
		http.Error(response, "internal server error", http.StatusInternalServerError)
		return
	}
	content := RecipeContent{Title: recipe.Title, Summary: recipe.Summary}
	if recipe.Translations != nil {
		if language == "tr" {
			content = recipe.Translations.TR
		} else {
			content = recipe.Translations.EN
		}
	}
	if content.Summary == "" {
		content.Summary = content.Title
	}
	canonical := ""
	if s.publicBaseURL != "" {
		canonical = strings.TrimRight(s.publicBaseURL, "/") + "/" + language + "/recipes/" + recipe.ID
	}
	imageURL := ""
	if recipe.Image != nil && s.publicBaseURL != "" {
		filename := recipe.Image.Filename
		if recipe.Image.ThumbnailFilename != "" {
			filename = recipe.Image.ThumbnailFilename
		}
		imageURL = strings.TrimRight(s.publicBaseURL, "/") + "/media/" + recipe.ID + "/" + filename
	}
	frontend.ServeRecipe(response, request, recipeMetadata{
		Language: language, Title: content.Title, Description: content.Summary, CanonicalURL: canonical, ImageURL: imageURL,
	})
}

func (s *Server) recipeURL(id string) string {
	return strings.TrimRight(s.publicBaseURL, "/") + "/en/recipes/" + id
}
