package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testActionToken = "0123456789abcdef0123456789abcdef"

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
	imageData := []byte("RIFF\x00\x00\x00\x00WEBP")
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
