package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const testActionToken = "0123456789abcdef0123456789abcdef"

const testOpenAPIServerPlaceholder = "https://recipes-api.your-domain.invalid"

func TestOpenAPISchemaIsPublicAndUsesConfiguredOriginExactly(t *testing.T) {
	schema, err := os.ReadFile(filepath.Join("..", "..", "docs", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	server.SetPublicBaseURL("https://recipes.bsezen.com")
	req := httptest.NewRequest(http.MethodGet, "https://legacy-api.example.com/api/actions/openapi.yaml", nil)
	req.Header.Set("X-Forwarded-Proto", "http")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	want := strings.Replace(string(schema), testOpenAPIServerPlaceholder, "https://recipes.bsezen.com", 1)
	if res.Body.String() != want {
		t.Fatalf("body does not equal checked-in schema with rewritten origin")
	}
	if strings.Contains(res.Body.String(), testOpenAPIServerPlaceholder) {
		t.Fatal("body still contains placeholder server origin")
	}
	if got := res.Header().Get("Content-Type"); got != "application/yaml; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := res.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := res.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
}

func TestOpenAPISchemaHEADReturnsHeadersWithoutBody(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodHead, "http://localhost:8080/api/actions/openapi.yaml", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if res.Body.Len() != 0 {
		t.Fatalf("body length = %d, want 0", res.Body.Len())
	}
	if got := res.Header().Get("Content-Type"); got != "application/yaml; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if res.Header().Get("Content-Length") == "" {
		t.Fatal("Content-Length is empty")
	}
}

func TestOpenAPISchemaFallbackOrigin(t *testing.T) {
	tests := map[string]struct {
		requestURL string
		wantOrigin string
	}{
		"public host":   {requestURL: "http://recipes.example.com/api/actions/openapi.yaml", wantOrigin: "https://recipes.example.com"},
		"localhost":     {requestURL: "https://localhost:8080/api/actions/openapi.yaml", wantOrigin: "http://localhost:8080"},
		"IPv4 loopback": {requestURL: "https://127.0.0.1:8080/api/actions/openapi.yaml", wantOrigin: "http://127.0.0.1:8080"},
		"IPv6 loopback": {requestURL: "https://[::1]:8080/api/actions/openapi.yaml", wantOrigin: "http://[::1]:8080"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
			req := httptest.NewRequest(http.MethodGet, test.requestURL, nil)
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
			}
			if !strings.Contains(res.Body.String(), "  - url: "+test.wantOrigin+"\n") {
				t.Fatalf("schema does not contain server origin %q", test.wantOrigin)
			}
		})
	}
}

func TestOpenAPISchemaRejectsInvalidHost(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/actions/openapi.yaml", nil)
	req.Host = "recipes.example.com/unsafe"
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), req.Host) {
		t.Fatal("response reflects invalid host")
	}
}

func TestActionAPIRequiresBearerToken(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/actions/recipes", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestActionAPIRejectsTokenWithoutBearerScheme(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/actions/recipes", nil)
	req.Header.Set("Authorization", testActionToken)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestActionAPICreatesRecipe(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	server.SetPublicBaseURL("https://recipes.example.com")
	body, _ := json.Marshal(map[string]any{
		"servings": 4,
		"translations": &RecipeTranslations{
			EN: RecipeContent{Title: "Mushroom risotto", Ingredients: []Ingredient{{Name: "rice"}, {Name: "mushrooms"}}, Steps: []string{"Toast rice", "Add stock"}},
			TR: RecipeContent{Title: "Mantarlı risotto", Ingredients: []Ingredient{{Name: "pirinç"}, {Name: "mantar"}}, Steps: []string{"Pirinci kavurun", "Suyu ekleyin"}},
		},
		"nutritionPerServing": &Nutrition{CaloriesKcal: 480, ProteinGrams: 12, CarbohydrateGrams: 68, FatGrams: 16, FiberGrams: 4},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testActionToken)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	var response struct {
		Recipe Recipe `json:"recipe"`
		URL    string `json:"url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Recipe.Title != "Mushroom risotto" || response.Recipe.Translations == nil || response.Recipe.Translations.TR.Title != "Mantarlı risotto" || response.Recipe.NutritionPerServing == nil || response.URL != "https://recipes.example.com/en/recipes/"+response.Recipe.ID {
		t.Fatalf("response = %#v", response)
	}
}

func TestActionAPIRequiresBilingualNutrition(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	translations := &RecipeTranslations{
		EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}},
		TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Kaynatın"}},
	}
	nutrition := &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2}
	tests := map[string]map[string]any{
		"translations": {"servings": 2, "nutritionPerServing": nutrition},
		"nutrition":    {"servings": 2, "translations": translations},
		"servings":     {"translations": translations, "nutritionPerServing": nutrition},
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			body, _ := json.Marshal(input)
			req := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+testActionToken)
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
			}
		})
	}

	for name, test := range map[string]struct {
		payload map[string]any
		status  int
	}{
		"nutrition members": {
			payload: map[string]any{"servings": 2, "translations": translations, "nutritionPerServing": map[string]any{}},
			status:  http.StatusUnprocessableEntity,
		},
		"undocumented legacy field": {
			payload: map[string]any{"servings": 2, "translations": translations, "nutritionPerServing": nutrition, "title": "Soup"},
			status:  http.StatusBadRequest,
		},
	} {
		t.Run(name, func(t *testing.T) {
			body, _ := json.Marshal(test.payload)
			req := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+testActionToken)
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != test.status {
				t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
			}
		})
	}
}

func TestActionAPIUpdatesAndDeletesRecipe(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Title:       "Mushroom risotto",
		Ingredients: []Ingredient{{Name: "rice"}, {Name: "mushrooms"}},
		Steps:       []string{"Cook"},
	}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	imageData := encodedPNG(t, 2, 2)
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(imageData))}, nil
	})}
	server := NewServer(store, testActionToken, client)
	body, _ := json.Marshal(map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"servings":          2,
		"translations": &RecipeTranslations{
			EN: RecipeContent{Title: "Porcini risotto", Ingredients: []Ingredient{{Name: "rice"}, {Name: "porcini"}}, Steps: []string{"Toast rice", "Add stock"}, ImageAlt: "A bowl of porcini risotto"},
			TR: RecipeContent{Title: "Porçini mantarlı risotto", Ingredients: []Ingredient{{Name: "pirinç"}, {Name: "porçini mantarı"}}, Steps: []string{"Pirinci kavurun", "Suyu ekleyin"}},
		},
		"nutritionPerServing": &Nutrition{CaloriesKcal: 510, ProteinGrams: 14, CarbohydrateGrams: 72, FatGrams: 18, FiberGrams: 5},
		"imageSourceType":     "generated",
		"openaiFileIdRefs": []OpenAIFileRef{{
			MIMEType:     "image/webp",
			DownloadLink: "https://files.oaiusercontent.com/file-456",
		}},
	})
	updateRequest := httptest.NewRequest(http.MethodPost, "/api/actions/recipes/"+recipe.ID+"/update", bytes.NewReader(body))
	updateRequest.Header.Set("Authorization", "Bearer "+testActionToken)
	updateResponse := httptest.NewRecorder()

	server.ServeHTTP(updateResponse, updateRequest)

	if updateResponse.Code != http.StatusOK || !bytes.Contains(updateResponse.Body.Bytes(), []byte(`"title":"Porcini risotto"`)) {
		t.Fatalf("update status = %d, body = %s", updateResponse.Code, updateResponse.Body.String())
	}
	updated, err := store.Get(recipe.ID)
	if err != nil || updated.Title != "Porcini risotto" || updated.Translations == nil || updated.Translations.TR.Title != "Porçini mantarlı risotto" || updated.NutritionPerServing == nil || updated.NutritionPerServing.CaloriesKcal != 510 || updated.Image == nil || updated.Image.SourceType != "generated" {
		t.Fatalf("updated recipe = %#v, error = %v", updated, err)
	}
	deleteRequest := httptest.NewRequest(http.MethodDelete, "/api/actions/recipes/"+recipe.ID, nil)
	deleteRequest.Header.Set("Authorization", "Bearer "+testActionToken)
	deleteResponse := httptest.NewRecorder()

	server.ServeHTTP(deleteResponse, deleteRequest)

	if deleteResponse.Code != http.StatusOK || !bytes.Contains(deleteResponse.Body.Bytes(), []byte(`"deletedId":"`+recipe.ID+`"`)) {
		t.Fatalf("delete status = %d, body = %s", deleteResponse.Code, deleteResponse.Body.String())
	}
}

func TestActionAPIPartialUpdatePreservesOmittedFields(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Servings: 4, PrepTimeMinutes: 20, CookTimeMinutes: 35,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Tomato soup", Summary: "Bright and rich", Ingredients: []Ingredient{{Amount: "6", Name: "tomatoes"}}, Steps: []string{"Roast", "Blend"}, Tags: []string{"soup", "dinner"}, ImageAlt: "A red bowl of soup"},
			TR: RecipeContent{Title: "Domates çorbası", Summary: "Canlı ve yoğun", Ingredients: []Ingredient{{Amount: "6", Name: "domates"}}, Steps: []string{"Közleyin", "Çekin"}, Tags: []string{"çorba", "akşam"}, ImageAlt: "Kırmızı bir kase çorba"},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 180, ProteinGrams: 5, CarbohydrateGrams: 24, FatGrams: 8, FiberGrams: 6},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "A red bowl of soup", SourceType: "generated"})
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"prepTimeMinutes":   0,
	})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatal(err)
	}
	expected := recipe
	expected.PrepTimeMinutes = 0
	expected.UpdatedAt = updated.UpdatedAt
	if !reflect.DeepEqual(updated, expected) {
		t.Fatalf("updated recipe = %#v, want %#v", updated, expected)
	}
}

func TestActionAPIPartialTranslationUpdatePreservesOtherContent(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 2, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Rice pudding", Summary: "Creamy", Ingredients: []Ingredient{{Name: "rice"}}, Steps: []string{"Simmer"}, Tags: []string{"dessert"}, ImageAlt: "Rice pudding"},
		TR: RecipeContent{Title: "Sütlaç", Summary: "Fırınlanmış", Ingredients: []Ingredient{{Name: "pirinç"}}, Steps: []string{"Pişirin"}, Tags: []string{"tatlı"}, ImageAlt: "Bir kase sütlaç"},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"translations": map[string]any{
			"tr": map[string]any{"title": "Fırın sütlaç"},
		},
	})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, _ := store.Get(recipe.ID)
	if !reflect.DeepEqual(updated.Translations.EN, recipe.Translations.EN) {
		t.Fatalf("English translation = %#v, want %#v", updated.Translations.EN, recipe.Translations.EN)
	}
	expectedTurkish := recipe.Translations.TR
	expectedTurkish.Title = "Fırın sütlaç"
	if !reflect.DeepEqual(updated.Translations.TR, expectedTurkish) {
		t.Fatalf("Turkish translation = %#v, want %#v", updated.Translations.TR, expectedTurkish)
	}
}

func TestActionAPILegacyTranslationPatchPreservesImageAlt(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "A steaming bowl of soup", SourceType: "generated"})
	if err != nil {
		t.Fatal(err)
	}

	response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"translations": map[string]any{
			"tr": map[string]any{"title": "Çorba"},
		},
	})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Image == nil || updated.Image.Alt != "A steaming bowl of soup" || updated.Translations == nil || updated.Translations.EN.ImageAlt != "A steaming bowl of soup" {
		t.Fatalf("updated recipe = %#v, want preserved image alt", updated)
	}
}

func TestActionAPIRequiresNutritionWithNutritionAffectingPatch(t *testing.T) {
	createRecipe := func(t *testing.T) (*FileStore, Recipe) {
		t.Helper()
		store := NewFileStore(t.TempDir())
		recipe, err := store.Create(CreateRecipeInput{Servings: 2, Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}},
			TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Pişirin"}},
		}, NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return store, recipe
	}
	tests := map[string]map[string]any{
		"servings":            {"servings": 4},
		"English ingredients": {"translations": map[string]any{"en": map[string]any{"ingredients": []Ingredient{{Name: "stock"}, {Name: "cream"}}}}},
		"Turkish ingredients": {"translations": map[string]any{"tr": map[string]any{"ingredients": []Ingredient{{Name: "et suyu"}, {Name: "krema"}}}}},
	}

	for name, patch := range tests {
		t.Run(name, func(t *testing.T) {
			store, recipe := createRecipe(t)
			patch["expectedUpdatedAt"] = recipe.UpdatedAt
			response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, patch)
			if response.Code != http.StatusUnprocessableEntity || !bytes.Contains(response.Body.Bytes(), []byte("nutritionPerServing is required")) {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestActionAPIAcceptsNutritionWithNutritionAffectingPatch(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 2, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}},
		TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Pişirin"}},
	}, NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"servings":          4,
		"nutritionPerServing": Nutrition{
			CaloriesKcal: 50, ProteinGrams: 2, CarbohydrateGrams: 6, FatGrams: 2, FiberGrams: 1,
		},
	})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, _ := store.Get(recipe.ID)
	if updated.Servings != 4 || updated.NutritionPerServing == nil || updated.NutritionPerServing.CaloriesKcal != 50 {
		t.Fatalf("updated recipe = %#v", updated)
	}
}

func TestActionAPIPartialTranslationAllowsExplicitClearing(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 2, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Salad", Summary: "Crisp", Ingredients: []Ingredient{{Name: "lettuce"}}, Steps: []string{"Toss"}, Tags: []string{"quick"}, ImageAlt: "Green salad"},
		TR: RecipeContent{Title: "Salata", Summary: "Çıtır", Ingredients: []Ingredient{{Name: "marul"}}, Steps: []string{"Karıştırın"}, Tags: []string{"hızlı"}, ImageAlt: "Yeşil salata"},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"translations": map[string]any{
			"en": map[string]any{"summary": "", "tags": []string{}, "imageAlt": ""},
		},
	})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, _ := store.Get(recipe.ID)
	if updated.Translations.EN.Summary != "" || len(updated.Translations.EN.Tags) != 0 || updated.Translations.EN.ImageAlt != "" {
		t.Fatalf("English clearable fields = %#v, want empty", updated.Translations.EN)
	}
	if !reflect.DeepEqual(updated.Translations.TR, recipe.Translations.TR) {
		t.Fatalf("Turkish translation = %#v, want %#v", updated.Translations.TR, recipe.Translations.TR)
	}
}

func TestActionAPIRejectsNoOpUpdate(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)
	tests := map[string]map[string]any{
		"timestamp only":     {"expectedUpdatedAt": recipe.UpdatedAt},
		"empty translations": {"expectedUpdatedAt": recipe.UpdatedAt, "translations": map[string]any{}},
		"empty English":      {"expectedUpdatedAt": recipe.UpdatedAt, "translations": map[string]any{"en": map[string]any{}}},
		"empty Turkish":      {"expectedUpdatedAt": recipe.UpdatedAt, "translations": map[string]any{"tr": map[string]any{}}},
		"remove false":       {"expectedUpdatedAt": recipe.UpdatedAt, "removeImage": false},
		"empty image refs":   {"expectedUpdatedAt": recipe.UpdatedAt, "openaiFileIdRefs": []OpenAIFileRef{}},
		"no-op controls":     {"expectedUpdatedAt": recipe.UpdatedAt, "removeImage": false, "openaiFileIdRefs": []OpenAIFileRef{}},
	}

	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			response := actionUpdateRequest(t, server, recipe.ID, payload)
			if response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestActionAPIPartialUpdateConflictsWhenStale(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddFeedback(recipe.ID, FeedbackInput{Note: "More pepper"}); err != nil {
		t.Fatal(err)
	}
	downloads := 0
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		downloads++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(encodedPNG(t, 2, 2)))}, nil
	})}
	server := NewServer(store, testActionToken, client)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"openaiFileIdRefs": []OpenAIFileRef{{
			MIMEType: "image/png", DownloadLink: "https://files.oaiusercontent.com/replacement.png",
		}},
	})

	if response.Code != http.StatusConflict || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"CONFLICT"`)) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if downloads != 0 {
		t.Fatalf("image downloads = %d, want 0 for stale update", downloads)
	}
}

func TestActionAPIValidatesImageControls(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "Soup", SourceType: "generated"})
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"imageSourceType":   "generated",
		"openaiFileIdRefs":  []OpenAIFileRef{},
	})
	if response.Code != http.StatusUnprocessableEntity || !bytes.Contains(response.Body.Bytes(), []byte("imageSourceType requires a replacement image")) {
		t.Fatalf("source-only status = %d, body = %s", response.Code, response.Body.String())
	}

	response = actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"prepTimeMinutes":   5,
		"removeImage":       false,
		"openaiFileIdRefs":  []OpenAIFileRef{},
	})
	if response.Code != http.StatusOK {
		t.Fatalf("no-op controls with patch status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, err := store.Get(recipe.ID)
	if err != nil || updated.Image == nil || updated.PrepTimeMinutes != 5 {
		t.Fatalf("updated recipe = %#v, error = %v", updated, err)
	}

	response = actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": updated.UpdatedAt,
		"removeImage":       true,
		"openaiFileIdRefs":  []OpenAIFileRef{},
	})
	if response.Code != http.StatusOK {
		t.Fatalf("remove status = %d, body = %s", response.Code, response.Body.String())
	}
	updated, err = store.Get(recipe.ID)
	if err != nil || updated.Image != nil {
		t.Fatalf("removed image recipe = %#v, error = %v", updated, err)
	}
}

func TestActionAPIPartialUpdateConflictsAfterFetch(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	downloadStarted := make(chan struct{})
	releaseDownload := make(chan struct{})
	imageData := encodedPNG(t, 2, 2)
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		close(downloadStarted)
		<-releaseDownload
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(imageData))}, nil
	})}
	server := NewServer(store, testActionToken, client)
	responseChannel := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		responseChannel <- actionUpdateRequest(t, server, recipe.ID, map[string]any{
			"expectedUpdatedAt": recipe.UpdatedAt,
			"openaiFileIdRefs": []OpenAIFileRef{{
				MIMEType: "image/png", DownloadLink: "https://files.oaiusercontent.com/replacement.png",
			}},
		})
	}()
	<-downloadStarted
	if _, err := store.AddFeedback(recipe.ID, FeedbackInput{Note: "Changed after handler fetch"}); err != nil {
		t.Fatal(err)
	}
	close(releaseDownload)
	response := <-responseChannel

	if response.Code != http.StatusConflict || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"CONFLICT"`)) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestActionAPIPartialUpdateSupportsLegacyRecipes(t *testing.T) {
	t.Run("unrelated field preserves absent details", func(t *testing.T) {
		store := NewFileStore(t.TempDir())
		recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, map[string]any{
			"expectedUpdatedAt": recipe.UpdatedAt,
			"servings":          2,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
		}
		updated, _ := store.Get(recipe.ID)
		if updated.Translations != nil || updated.NutritionPerServing != nil || updated.Title != recipe.Title || !reflect.DeepEqual(updated.Ingredients, recipe.Ingredients) {
			t.Fatalf("updated legacy recipe = %#v", updated)
		}
	})

	t.Run("translated field creates valid explicit translations", func(t *testing.T) {
		store := NewFileStore(t.TempDir())
		recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, map[string]any{
			"expectedUpdatedAt": recipe.UpdatedAt,
			"translations": map[string]any{
				"tr": map[string]any{"title": "Çorba"},
			},
		})
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
		}
		updated, _ := store.Get(recipe.ID)
		if updated.Translations == nil || updated.Translations.EN.Title != "Soup" || updated.Translations.TR.Title != "Çorba" || len(updated.Translations.TR.Ingredients) == 0 || len(updated.Translations.TR.Steps) == 0 {
			t.Fatalf("updated legacy translations = %#v", updated.Translations)
		}
	})
}

func TestActionAPIPartialUpdateValidatesSuppliedArrays(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 2, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}},
		TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Pişirin"}},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	response := actionUpdateRequest(t, NewServer(store, testActionToken, nil), recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"translations": map[string]any{
			"en": map[string]any{"ingredients": []Ingredient{}},
		},
	})
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestActionAPIPartialUpdateRejectsUnknownFields(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)

	response := actionUpdateRequest(t, server, recipe.ID, map[string]any{
		"expectedUpdatedAt": recipe.UpdatedAt,
		"title":             "Legacy top-level title",
	})

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func actionUpdateRequest(t *testing.T, server *Server, id string, payload map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/actions/recipes/"+id+"/update", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+testActionToken)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

func TestPublicAPIReturnsRatingMarkerAndDerivedCookingFields(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, _ := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil)
	cookedAt := time.Date(2026, 7, 24, 18, 0, 0, 0, time.UTC)
	_, _ = store.AddFeedback(recipe.ID, FeedbackInput{Rating: RatingNeutral, Note: "Good", CookedAt: cookedAt})
	server := NewServer(store, testActionToken, nil)

	for _, path := range []string{"/api/recipes", "/api/recipes/" + recipe.ID} {
		res := httptest.NewRecorder()
		server.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte(`"hasRating":true`)) {
			t.Fatalf("GET %s status=%d body=%s", path, res.Code, res.Body.String())
		}
		if path == "/api/recipes" && (!bytes.Contains(res.Body.Bytes(), []byte(`"timesCooked":1`)) || !bytes.Contains(res.Body.Bytes(), []byte(`"lastCookedAt":"2026-07-24T18:00:00Z"`))) {
			t.Fatalf("summary body missing cooking fields: %s", res.Body.String())
		}
	}
}

func TestLocalizedRecipeHTMLMetadataAndTruthfulNotFound(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 1, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: `Fish & Chips <best>`, Summary: `Fast & crisp`, Ingredients: []Ingredient{{Name: "fish"}}, Steps: []string{"Cook"}},
		TR: RecipeContent{Title: "Balık ve patates", Summary: "Çıtır tarif", Ingredients: []Ingredient{{Name: "balık"}}, Steps: []string{"Pişir"}},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, testActionToken, nil)
	server.SetPublicBaseURL("https://recipes.example.com")

	res := httptest.NewRecorder()
	server.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/tr/recipes/"+recipe.ID, nil))
	body := res.Body.String()
	for _, expected := range []string{
		`<html lang="tr">`, `<title>Balık ve patates | Vibe Cooking</title>`,
		`rel="canonical" href="https://recipes.example.com/tr/recipes/` + recipe.ID + `"`,
		`property="og:title" content="Balık ve patates"`, `name="twitter:card" content="summary"`,
	} {
		if res.Code != http.StatusOK || !strings.Contains(body, expected) {
			t.Fatalf("localized HTML status=%d missing %q: %s", res.Code, expected, body)
		}
	}

	escaped := httptest.NewRecorder()
	server.ServeHTTP(escaped, httptest.NewRequest(http.MethodGet, "/en/recipes/"+recipe.ID, nil))
	if strings.Contains(escaped.Body.String(), `<best>`) || !strings.Contains(escaped.Body.String(), `Fish &amp; Chips &lt;best&gt;`) {
		t.Fatalf("metadata was not escaped: %s", escaped.Body.String())
	}

	missing := httptest.NewRecorder()
	server.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/en/recipes/00000000-0000-4000-8000-000000000099", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing recipe status=%d, want 404", missing.Code)
	}
}

func TestLocalizedRecipeHTMLReturnsInternalErrorForCorruptRecipe(t *testing.T) {
	root := t.TempDir()
	id := "00000000-0000-4000-8000-000000000001"
	if err := os.Mkdir(filepath.Join(root, id), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, id, "recipe.json"), []byte("{"), 0o640); err != nil {
		t.Fatal(err)
	}
	server := NewServer(NewFileStore(root), testActionToken, nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/en/recipes/"+id, nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body = %s; want 500", response.Code, response.Body.String())
	}
}

func TestDownloadRecipeImageReturnsBusyWithoutWaiting(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	server.imageSlots <- struct{}{}
	server.imageSlots <- struct{}{}
	request := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", nil)

	_, err := server.downloadRecipeImage(request, []OpenAIFileRef{{DownloadLink: "https://files.oaiusercontent.com/image.png"}}, "", "uploaded")
	if !errors.Is(err, ErrImageBusy) {
		t.Fatalf("downloadRecipeImage() error = %v, want ErrImageBusy", err)
	}
	response := httptest.NewRecorder()
	server.handleAPIError(response, err)
	if response.Code != http.StatusServiceUnavailable || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"IMAGE_BUSY"`)) {
		t.Fatalf("busy status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestActionAPIValidatesRecipeBeforeDownloadingImage(t *testing.T) {
	requests := 0
	client := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("image request should not run")
	})}
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, client)
	body, _ := json.Marshal(map[string]any{
		"servings": 2,
		"translations": &RecipeTranslations{
			EN: RecipeContent{Ingredients: []Ingredient{{Name: "rice"}}, Steps: []string{"Cook"}},
			TR: RecipeContent{Title: "Pilav", Ingredients: []Ingredient{{Name: "pirinç"}}, Steps: []string{"Pişirin"}},
		},
		"nutritionPerServing": &Nutrition{CaloriesKcal: 200, ProteinGrams: 4, CarbohydrateGrams: 42, FatGrams: 1, FiberGrams: 1},
		"openaiFileIdRefs": []OpenAIFileRef{{
			MIMEType:     "image/webp",
			DownloadLink: "https://files.oaiusercontent.com/file-123",
		}},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testActionToken)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnprocessableEntity)
	}
	if requests != 0 {
		t.Fatalf("image requests = %d, want 0", requests)
	}
}

func TestActionAPIRejectsOversizedBody(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	body := append([]byte(`{"title":"`), bytes.Repeat([]byte("a"), maxJSONBody)...)
	body = append(body, []byte(`"}`)...)
	req := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testActionToken)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestActionAPIClassifiesUnknownCommitStatus(t *testing.T) {
	store := NewFileStore(t.TempDir())
	realSync := store.syncDirectory
	store.syncDirectory = func(path string) error {
		if path == store.root {
			return errors.New("injected root sync failure")
		}
		return realSync(path)
	}
	server := NewServer(store, testActionToken, nil)
	body, _ := json.Marshal(map[string]any{
		"servings": 1,
		"translations": &RecipeTranslations{
			EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}},
			TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Pişir"}},
		},
		"nutritionPerServing": &Nutrition{},
	})
	request := httptest.NewRequest(http.MethodPost, "/api/actions/recipes", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+testActionToken)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"COMMIT_STATUS_UNKNOWN"`)) || !bytes.Contains(response.Body.Bytes(), []byte("fetch current state before retrying")) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	recipes, err := store.List("", "")
	if err != nil || len(recipes) != 1 || recipes[0].Title != "Soup" {
		t.Fatalf("List() = %#v, %v; want visibly committed recipe", recipes, err)
	}
}

func TestSecurityHeadersArePresent(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if got := res.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := res.Header().Get("Content-Security-Policy"); got == "" {
		t.Fatal("Content-Security-Policy is missing")
	}
}

func TestEmbeddedFrontendServesFavicon(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "image/svg+xml" || response.Header().Get("Cache-Control") != "public, max-age=86400" || !bytes.Contains(response.Body.Bytes(), []byte(`<svg`)) {
		t.Fatalf("status=%d content-type=%q body=%s", response.Code, response.Header().Get("Content-Type"), response.Body.String())
	}
	headResponse := httptest.NewRecorder()
	server.ServeHTTP(headResponse, httptest.NewRequest(http.MethodHead, "/favicon.svg", nil))
	if headResponse.Code != http.StatusOK || headResponse.Body.Len() != 0 {
		t.Fatalf("HEAD status=%d body=%q", headResponse.Code, headResponse.Body.String())
	}
}

func TestUnknownAPIRouteReturnsJSONNotSPA(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusNotFound)
	}
	if got := res.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}

func TestReadinessChecksStorage(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
}

func TestWebAPIListsStoredRecipe(t *testing.T) {
	store := NewFileStore(t.TempDir())
	_, _ = store.Create(CreateRecipeInput{
		Servings: 2,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Charred tomato pasta", Ingredients: []Ingredient{{Name: "tomatoes"}}, Steps: []string{"Char the tomatoes"}},
			TR: RecipeContent{Title: "Köz domatesli makarna", Ingredients: []Ingredient{{Name: "domates"}}, Steps: []string{"Domatesleri közleyin"}},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 450, ProteinGrams: 14, CarbohydrateGrams: 70, FatGrams: 12, FiberGrams: 8},
	}, nil)
	server := NewServer(store, testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/recipes", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if !bytes.Contains(res.Body.Bytes(), []byte(`"title":"Charred tomato pasta"`)) {
		t.Fatalf("body does not contain recipe: %s", res.Body.String())
	}
	if !bytes.Contains(res.Body.Bytes(), []byte(`"title":"Köz domatesli makarna"`)) || !bytes.Contains(res.Body.Bytes(), []byte(`"caloriesKcal":450`)) {
		t.Fatalf("body does not contain localized nutrition summary: %s", res.Body.String())
	}
	if bytes.Contains(res.Body.Bytes(), []byte(`"steps"`)) || bytes.Contains(res.Body.Bytes(), []byte(`"notes"`)) {
		t.Fatalf("shelf response contains full recipe fields: %s", res.Body.String())
	}
}

func TestWebAPIQueriesLocalizedSummariesWithPagination(t *testing.T) {
	store := NewFileStore(t.TempDir())
	createdAt := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return createdAt }
	first, err := store.Create(CreateRecipeInput{Servings: 1, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Wet burger", Summary: "An Istanbul classic", Ingredients: []Ingredient{{Name: "beef"}}, Steps: []string{"Cook"}},
		TR: RecipeContent{Title: "Islak hamburger", Summary: "İstanbul klasiği", Ingredients: []Ingredient{{Name: "kıyma"}}, Steps: []string{"Pişir"}},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.now = func() time.Time { return createdAt.Add(time.Hour) }
	second, err := store.Create(CreateRecipeInput{Servings: 1, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Stuffed pepper", Summary: "Rice filling", Ingredients: []Ingredient{{Name: "pepper"}}, Steps: []string{"Bake"}},
		TR: RecipeContent{Title: "Biber dolması", Summary: "Pirinçli iç", Ingredients: []Ingredient{{Name: "biber"}}, Steps: []string{"Pişir"}},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.now = func() time.Time { return createdAt.Add(2 * time.Hour) }
	if _, err := store.AddFeedback(first.ID, FeedbackInput{Rating: RatingNeutral, Note: "First", CookedAt: createdAt}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddFeedback(first.ID, FeedbackInput{Note: "Latest", CookedAt: createdAt.Add(24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}

	server := NewServer(store, testActionToken, nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/recipes?locale=tr&query=ISLAK&rating=neutral&page=1&pageSize=1&sort=most-cooked", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var result struct {
		Recipes    []RecipeSummary `json:"recipes"`
		Count      int             `json:"count"`
		Page       int             `json:"page"`
		PageSize   int             `json:"pageSize"`
		TotalPages int             `json:"totalPages"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result.Recipes) != 1 || result.Recipes[0].ID != first.ID || result.Count != 1 || result.Page != 1 || result.PageSize != 1 || result.TotalPages != 1 {
		t.Fatalf("result = %#v", result)
	}
	sorted := httptest.NewRecorder()
	server.ServeHTTP(sorted, httptest.NewRequest(http.MethodGet, "/api/recipes?locale=tr&page=1&pageSize=1&sort=most-cooked", nil))
	if sorted.Code != http.StatusOK || !bytes.Contains(sorted.Body.Bytes(), []byte(`"id":"`+first.ID+`"`)) || !bytes.Contains(sorted.Body.Bytes(), []byte(`"count":2`)) || !bytes.Contains(sorted.Body.Bytes(), []byte(`"totalPages":2`)) {
		t.Fatalf("sorted status=%d body=%s", sorted.Code, sorted.Body.String())
	}

	unrated := httptest.NewRecorder()
	server.ServeHTTP(unrated, httptest.NewRequest(http.MethodGet, "/api/recipes?locale=en&rating=unrated&sort=updated", nil))
	if unrated.Code != http.StatusOK || !bytes.Contains(unrated.Body.Bytes(), []byte(`"id":"`+second.ID+`"`)) || bytes.Contains(unrated.Body.Bytes(), []byte(`"id":"`+first.ID+`"`)) {
		t.Fatalf("unrated status=%d body=%s", unrated.Code, unrated.Body.String())
	}

	english := httptest.NewRecorder()
	server.ServeHTTP(english, httptest.NewRequest(http.MethodGet, "/api/recipes?locale=en&query=islak", nil))
	if english.Code != http.StatusOK || !bytes.Contains(english.Body.Bytes(), []byte(`"count":0`)) {
		t.Fatalf("English search should not inspect Turkish content: status=%d body=%s", english.Code, english.Body.String())
	}
}

func TestWebAPIClampsPagePastLastPage(t *testing.T) {
	store := NewFileStore(t.TempDir())
	for index := range 2 {
		store.now = func() time.Time { return time.Date(2026, 7, 24, 12, index, 0, 0, time.UTC) }
		if _, err := store.Create(CreateRecipeInput{Title: fmt.Sprintf("Recipe %d", index+1), Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil); err != nil {
			t.Fatal(err)
		}
	}
	server := NewServer(store, testActionToken, nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/recipes?page=99&pageSize=1", nil))

	var result struct {
		Recipes    []RecipeSummary `json:"recipes"`
		Page       int             `json:"page"`
		TotalPages int             `json:"totalPages"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || result.Page != 2 || result.TotalPages != 2 || len(result.Recipes) != 1 {
		t.Fatalf("status=%d result=%#v, want populated final page", response.Code, result)
	}
}

func TestWebAPIQueryValidationAndDefaults(t *testing.T) {
	server := NewServer(NewFileStore(t.TempDir()), testActionToken, nil)
	for _, path := range []string{
		"/api/recipes?locale=de",
		"/api/recipes?rating=maybe",
		"/api/recipes?page=0",
		"/api/recipes?pageSize=51",
		"/api/recipes?sort=popular",
		"/api/recipes?query=" + strings.Repeat("a", 201),
	} {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusUnprocessableEntity {
			t.Fatalf("GET %s status=%d body=%s", path, response.Code, response.Body.String())
		}
	}

	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/recipes", nil))
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"page":1`)) || !bytes.Contains(response.Body.Bytes(), []byte(`"pageSize":12`)) || !bytes.Contains(response.Body.Bytes(), []byte(`"totalPages":0`)) {
		t.Fatalf("default response status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestWebAPIRecipeSortsUseRecipeIDAsFinalTieBreaker(t *testing.T) {
	updatedAt := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	lastCookedAt := updatedAt.Add(-time.Hour)
	for _, order := range []string{"updated", "latest-cooked", "most-cooked"} {
		recipes := []RecipeSummary{
			{ID: "b", UpdatedAt: updatedAt, TimesCooked: 1, LastCookedAt: &lastCookedAt},
			{ID: "a", UpdatedAt: updatedAt, TimesCooked: 1, LastCookedAt: &lastCookedAt},
		}
		sortRecipeSummaries(recipes, order)
		if recipes[0].ID != "a" {
			t.Fatalf("sort %q = %#v, want ID tie-breaker", order, recipes)
		}
	}
}

func TestWebAPIRejectsAllMutationMethods(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, _ := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, nil)
	server := NewServer(store, testActionToken, nil)
	body, _ := json.Marshal(FeedbackInput{Rating: RatingLiked})
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/recipes"},
		{http.MethodPost, "/api/recipes/" + recipe.ID + "/feedback"},
		{http.MethodPut, "/api/recipes/" + recipe.ID},
		{http.MethodPatch, "/api/recipes/" + recipe.ID},
		{http.MethodDelete, "/api/recipes/" + recipe.ID},
	}
	for _, test := range tests {
		for _, withToken := range []bool{false, true} {
			req := httptest.NewRequest(test.method, test.path, bytes.NewReader(body))
			if withToken {
				req.Header.Set("Authorization", "Bearer "+testActionToken)
			}
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code >= 200 && res.Code < 300 {
				t.Fatalf("%s %s withToken=%v status = %d, want rejection", test.method, test.path, withToken, res.Code)
			}
		}
	}
	stored, err := store.Get(recipe.ID)
	if err != nil || stored.Rating != RatingNeutral {
		t.Fatalf("stored recipe = %#v, error = %v, want unchanged rating", stored, err)
	}
}
