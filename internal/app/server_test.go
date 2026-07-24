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
	body, _ := json.Marshal(CreateRecipeInput{
		Title:       "Mushroom risotto",
		Ingredients: []Ingredient{{Name: "rice"}, {Name: "mushrooms"}},
		Steps:       []string{"Toast rice", "Add stock"},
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
	if response.Recipe.Title != "Mushroom risotto" || response.URL == "" {
		t.Fatalf("response = %#v", response)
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
	body, _ := json.Marshal(UpdateRecipeInput{
		ExpectedUpdatedAt: recipe.UpdatedAt,
		Title:             "Porcini risotto",
		Ingredients:       []Ingredient{{Name: "rice"}, {Name: "porcini"}},
		Steps:             []string{"Toast rice", "Add stock"},
		ImageAlt:          "A bowl of porcini risotto",
		ImageSourceType:   "generated",
		OpenAIFileIDRefs: []OpenAIFileRef{{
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
	if err != nil || updated.Image == nil || updated.Image.SourceType != "generated" {
		t.Fatalf("updated image = %#v, error = %v", updated.Image, err)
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
	body, _ := json.Marshal(CreateRecipeInput{
		Ingredients: []Ingredient{{Name: "rice"}},
		Steps:       []string{"Cook"},
		OpenAIFileIDRefs: []OpenAIFileRef{{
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
		Title:       "Charred tomato pasta",
		Ingredients: []Ingredient{{Name: "tomatoes"}},
		Steps:       []string{"Char the tomatoes"},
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
	if bytes.Contains(res.Body.Bytes(), []byte(`"steps"`)) || bytes.Contains(res.Body.Bytes(), []byte(`"notes"`)) {
		t.Fatalf("shelf response contains full recipe fields: %s", res.Body.String())
	}
}

func TestMarkdownExportContainsRecipe(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, _ := store.Create(CreateRecipeInput{
		Title:       "Charred tomato pasta",
		Ingredients: []Ingredient{{Amount: "400", Unit: "g", Name: "tomatoes"}},
		Steps:       []string{"Char the tomatoes"},
	}, nil)
	server := NewServer(store, testActionToken, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/recipes/"+recipe.ID+"/export.md", nil)
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte("# Charred tomato pasta")) {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Content-Type"); got != "text/markdown; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}
