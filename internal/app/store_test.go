package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFileStoreCreatesAndReadsRecipe(t *testing.T) {
	store := NewFileStore(t.TempDir())
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }

	recipe, err := store.Create(CreateRecipeInput{
		Title:       "  Lemon chicken  ",
		Ingredients: []Ingredient{{Amount: "2", Name: "chicken thighs"}},
		Steps:       []string{"Brown the chicken", "Add lemon"},
		Tags:        []string{" Dinner ", "chicken", "dinner"},
	}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if recipe.Title != "Lemon chicken" {
		t.Fatalf("Title = %q, want trimmed title", recipe.Title)
	}
	if recipe.Rating != RatingNeutral {
		t.Fatalf("Rating = %q, want neutral", recipe.Rating)
	}
	if len(recipe.Tags) != 2 || recipe.Tags[0] != "chicken" || recipe.Tags[1] != "dinner" {
		t.Fatalf("Tags = %#v, want normalized unique tags", recipe.Tags)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, "recipe.json")); err != nil {
		t.Fatalf("recipe.json was not written: %v", err)
	}

	got, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != recipe.ID || got.Title != recipe.Title {
		t.Fatalf("Get() = %#v, want created recipe", got)
	}
}

func TestFileStoreCreatesBilingualRecipeWithNutrition(t *testing.T) {
	store := NewFileStore(t.TempDir())
	input := CreateRecipeInput{
		Servings: 4,
		Translations: &RecipeTranslations{
			EN: RecipeContent{
				Title:       "  Red lentil soup  ",
				Summary:     "  A weeknight soup.  ",
				Ingredients: []Ingredient{{Amount: "1", Unit: "cup", Name: "red lentils"}},
				Steps:       []string{" Simmer until soft. "},
				Tags:        []string{"Soup", "Weeknight"},
				ImageAlt:    "A bowl of red lentil soup",
			},
			TR: RecipeContent{
				Title:       "  Kırmızı mercimek çorbası  ",
				Summary:     "  Pratik bir çorba.  ",
				Ingredients: []Ingredient{{Amount: "1", Unit: "su bardağı", Name: "kırmızı mercimek"}},
				Steps:       []string{" Yumuşayana kadar pişirin. "},
				Tags:        []string{"Çorba", "Pratik"},
				ImageAlt:    "Bir kase kırmızı mercimek çorbası",
			},
		},
		NutritionPerServing: &Nutrition{
			CaloriesKcal:      280,
			ProteinGrams:      16,
			CarbohydrateGrams: 45,
			FatGrams:          4,
			FiberGrams:        12,
		},
	}

	recipe, err := store.Create(input, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if recipe.Title != "Red lentil soup" || recipe.Translations == nil || recipe.Translations.TR.Title != "Kırmızı mercimek çorbası" {
		t.Fatalf("Recipe = %#v, want normalized bilingual content", recipe)
	}
	if recipe.NutritionPerServing == nil || recipe.NutritionPerServing.ProteinGrams != 16 {
		t.Fatalf("NutritionPerServing = %#v", recipe.NutritionPerServing)
	}
	results, err := store.List("mercimek", "")
	if err != nil || len(results) != 1 || results[0].ID != recipe.ID {
		t.Fatalf("List() = %#v, error = %v, want Turkish match", results, err)
	}
	if summary := recipe.SummaryView(); summary.Translations == nil || summary.NutritionPerServing == nil {
		t.Fatalf("SummaryView() = %#v, want translations and nutrition", summary)
	}
}

func TestFileStoreLegacyUpdatePreservesBilingualFields(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Servings: 1,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Toast", Ingredients: []Ingredient{{Name: "bread"}}, Steps: []string{"Toast"}},
			TR: RecipeContent{Title: "Kızarmış ekmek", Ingredients: []Ingredient{{Name: "ekmek"}}, Steps: []string{"Kızartın"}},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 3, CarbohydrateGrams: 18, FatGrams: 2, FiberGrams: 1},
	}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	updated, err := store.Update(recipe.ID, UpdateRecipeInput{
		ExpectedUpdatedAt: recipe.UpdatedAt,
		Title:             "Buttered toast",
		Ingredients:       []Ingredient{{Name: "bread"}, {Name: "butter"}},
		Steps:             []string{"Toast", "Butter"},
	}, nil)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Translations == nil || updated.Translations.EN.Title != "Buttered toast" || updated.Translations.TR.Title != "Kızarmış ekmek" || updated.NutritionPerServing == nil {
		t.Fatalf("Update() = %#v, want preserved additive fields", updated)
	}
}

func TestFileStoreUpdatesAltTextWhilePreservingImage(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Servings: 2,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}, ImageAlt: "Old alt"},
			TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Kaynatın"}, ImageAlt: "Eski açıklama"},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "Old alt", SourceType: "generated"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	updated, err := store.Update(recipe.ID, UpdateRecipeInput{
		ExpectedUpdatedAt: recipe.UpdatedAt,
		Servings:          2,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}, ImageAlt: "New alt"},
			TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Kaynatın"}, ImageAlt: "Yeni açıklama"},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2},
	}, nil)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	reloaded, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if updated.Image == nil || updated.Image.Alt != "New alt" || reloaded.Translations == nil || reloaded.Translations.EN.ImageAlt != "New alt" {
		t.Fatalf("updated = %#v, reloaded = %#v", updated, reloaded)
	}
}

func TestFileStorePreservesDetailsAcrossOlderWriterMutation(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Servings: 2,
		Translations: &RecipeTranslations{
			EN: RecipeContent{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}},
			TR: RecipeContent{Title: "Çorba", Ingredients: []Ingredient{{Name: "et suyu"}}, Steps: []string{"Kaynatın"}},
		},
		NutritionPerServing: &Nutrition{CaloriesKcal: 100, ProteinGrams: 4, CarbohydrateGrams: 12, FatGrams: 4, FiberGrams: 2},
	}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	recipePath := filepath.Join(store.root, recipe.ID, "recipe.json")
	data, err := os.ReadFile(recipePath)
	if err != nil {
		t.Fatalf("read recipe: %v", err)
	}
	var oldWriter map[string]any
	if err := json.Unmarshal(data, &oldWriter); err != nil {
		t.Fatalf("decode recipe: %v", err)
	}
	if _, exists := oldWriter["translations"]; exists {
		t.Fatal("recipe.json contains v0.3 translations")
	}
	if _, exists := oldWriter["nutritionPerServing"]; exists {
		t.Fatal("recipe.json contains v0.3 nutrition")
	}
	oldWriter["rating"] = "disliked"
	oldWriter["title"] = "Old writer soup"
	data, _ = json.MarshalIndent(oldWriter, "", "  ")
	if err := os.WriteFile(recipePath, append(data, '\n'), 0o640); err != nil {
		t.Fatalf("simulate old writer: %v", err)
	}

	recovered, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if recovered.Title != "Old writer soup" || recovered.Rating != RatingDisliked || recovered.Translations == nil || recovered.Translations.EN.Title != "Old writer soup" || recovered.Translations.TR.Title != "Çorba" || recovered.NutritionPerServing == nil {
		t.Fatalf("Get() = %#v, want sidecar details", recovered)
	}
}

func TestFileStoreReadsPreV03RecipeJSON(t *testing.T) {
	root := t.TempDir()
	id := "00000000-0000-4000-8000-000000000001"
	directory := filepath.Join(root, id)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		t.Fatalf("create recipe directory: %v", err)
	}
	legacy := `{
  "id": "00000000-0000-4000-8000-000000000001",
  "title": "Legacy soup",
  "ingredients": [{"name": "stock"}],
  "steps": ["Simmer"],
  "rating": "liked",
  "notes": [{"note": "Good", "cookedAt": "2026-07-24T12:00:00Z"}],
  "createdAt": "2026-07-24T10:00:00Z",
  "updatedAt": "2026-07-24T12:00:00Z"
}
`
	if err := os.WriteFile(filepath.Join(directory, "recipe.json"), []byte(legacy), 0o640); err != nil {
		t.Fatalf("write legacy recipe: %v", err)
	}

	recipe, err := NewFileStore(root).Get(id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if recipe.Title != "Legacy soup" || recipe.Translations != nil || recipe.NutritionPerServing != nil || len(recipe.Notes) != 1 {
		t.Fatalf("Get() = %#v, want intact legacy recipe", recipe)
	}
}

func TestFileStoreListsByQueryAndRating(t *testing.T) {
	store := NewFileStore(t.TempDir())
	_, _ = store.Create(CreateRecipeInput{
		Title:       "Lemon chicken",
		Ingredients: []Ingredient{{Name: "chicken"}},
		Steps:       []string{"Cook"},
		Tags:        []string{"quick"},
	}, nil)
	pasta, _ := store.Create(CreateRecipeInput{
		Title:       "Tomato pasta",
		Ingredients: []Ingredient{{Name: "spaghetti"}, {Name: "tomato"}},
		Steps:       []string{"Boil"},
	}, nil)
	_, _ = store.AddFeedback(pasta.ID, FeedbackInput{Rating: RatingLiked})

	results, err := store.List("tomato", RatingLiked)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(results) != 1 || results[0].ID != pasta.ID {
		t.Fatalf("List() = %#v, want tomato pasta", results)
	}
}

func TestFileStoreAppendsFeedback(t *testing.T) {
	store := NewFileStore(t.TempDir())
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	recipe, _ := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, nil)
	cookedAt := time.Date(2026, 7, 24, 18, 30, 0, 0, time.UTC)

	updated, err := store.AddFeedback(recipe.ID, FeedbackInput{
		Rating:   RatingDisliked,
		Note:     "Too salty",
		CookedAt: cookedAt,
	})
	if err != nil {
		t.Fatalf("AddFeedback() error = %v", err)
	}
	if updated.Rating != RatingDisliked {
		t.Fatalf("Rating = %q, want disliked", updated.Rating)
	}
	if len(updated.Notes) != 1 || updated.Notes[0].Note != "Too salty" || !updated.Notes[0].CookedAt.Equal(cookedAt) {
		t.Fatalf("Notes = %#v, want cooking note", updated.Notes)
	}
	if !updated.UpdatedAt.After(recipe.UpdatedAt) {
		t.Fatalf("UpdatedAt = %v, want after %v", updated.UpdatedAt, recipe.UpdatedAt)
	}
}

func TestFileStoreUpdatesEditableRecipeFields(t *testing.T) {
	store := NewFileStore(t.TempDir())
	createdAt := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	store.now = func() time.Time { return createdAt }
	recipe, err := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "Soup", SourceType: "generated"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	withFeedback, err := store.AddFeedback(recipe.ID, FeedbackInput{Rating: RatingLiked, Note: "Make again"})
	if err != nil {
		t.Fatalf("AddFeedback() error = %v", err)
	}
	store.now = func() time.Time { return updatedAt }

	updateInput := UpdateRecipeInput{
		ExpectedUpdatedAt: withFeedback.UpdatedAt,
		Title:             "  Tomato soup  ",
		Summary:           "  Bright and rich  ",
		Servings:          4,
		CookTimeMinutes:   30,
		Ingredients:       []Ingredient{{Amount: " 2 ", Unit: " cans ", Name: " tomatoes "}},
		Steps:             []string{" Blend and simmer "},
		Tags:              []string{" Dinner ", "soup", "dinner"},
	}
	updated, err := store.Update(recipe.ID, updateInput, &StoredImage{Data: []byte("new image"), Extension: ".png", Alt: "Tomato soup", SourceType: "uploaded"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.ID != recipe.ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("identity timestamps = %#v, want preserved ID/creation and new update time", updated)
	}
	if updated.Title != "Tomato soup" || updated.Summary != "Bright and rich" || updated.Ingredients[0].Name != "tomatoes" {
		t.Fatalf("editable fields = %#v, want normalized replacements", updated)
	}
	if updated.Rating != RatingLiked || len(updated.Notes) != 1 || updated.Image == nil || updated.Image.Filename == recipe.Image.Filename {
		t.Fatalf("preserved and replaced fields = %#v, want rating, notes, and new image", updated)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, updated.Image.Filename)); err != nil {
		t.Fatalf("replacement image was not readable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, recipe.Image.Filename)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old image error = %v, want not found", err)
	}
	if _, err := store.Update(recipe.ID, updateInput, nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale Update() error = %v, want ErrConflict", err)
	}
	replacementFilename := updated.Image.Filename
	updateInput.ExpectedUpdatedAt = updated.UpdatedAt
	updateInput.RemoveImage = true
	removed, err := store.Update(recipe.ID, updateInput, nil)
	if err != nil {
		t.Fatalf("Update(remove image) error = %v", err)
	}
	if removed.Image != nil {
		t.Fatalf("Image = %#v, want nil", removed.Image)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, replacementFilename)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("removed image error = %v, want not found", err)
	}
}

func TestFileStoreDeletesRecipeAndImage(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "Soup", SourceType: "generated"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := store.Delete(recipe.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := store.Get(recipe.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want ErrNotFound", err)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("recipe directory error = %v, want not found", err)
	}
	if err := store.Delete(recipe.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete() error = %v, want ErrNotFound", err)
	}
}

func TestFileStoreRejectsInvalidRecipes(t *testing.T) {
	store := NewFileStore(t.TempDir())

	for name, input := range map[string]CreateRecipeInput{
		"missing title":       {Ingredients: []Ingredient{{Name: "salt"}}, Steps: []string{"Cook"}},
		"missing ingredients": {Title: "Toast", Steps: []string{"Toast"}},
		"missing steps":       {Title: "Toast", Ingredients: []Ingredient{{Name: "bread"}}},
		"missing translation": {
			Translations: &RecipeTranslations{EN: RecipeContent{Title: "Toast", Ingredients: []Ingredient{{Name: "bread"}}, Steps: []string{"Toast"}}},
		},
		"negative nutrition": {
			Title: "Toast", Servings: 1, Ingredients: []Ingredient{{Name: "bread"}}, Steps: []string{"Toast"},
			NutritionPerServing: &Nutrition{CaloriesKcal: -1},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := store.Create(input, nil); err == nil {
				t.Fatal("Create() error = nil, want validation error")
			}
		})
	}
}

func TestFileStoreSerializesConcurrentFeedback(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, _ := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, nil)

	var wait sync.WaitGroup
	for range 20 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := store.AddFeedback(recipe.ID, FeedbackInput{Note: "Concurrent note"}); err != nil {
				t.Errorf("AddFeedback() error = %v", err)
			}
		}()
	}
	wait.Wait()

	updated, err := store.Get(recipe.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if len(updated.Notes) != 20 {
		t.Fatalf("note count = %d, want 20", len(updated.Notes))
	}
}

func TestFileStoreRejectsSymlinkedMedia(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{
		Title:       "Soup",
		Ingredients: []Ingredient{{Name: "stock"}},
		Steps:       []string{"Simmer"},
	}, &StoredImage{Data: []byte("image"), Extension: ".webp", Alt: "Soup", SourceType: "generated"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	imagePath := filepath.Join(store.root, recipe.ID, recipe.Image.Filename)
	if err := os.Remove(imagePath); err != nil {
		t.Fatalf("remove image: %v", err)
	}
	if err := os.Symlink(filepath.Join(store.root, recipe.ID, "recipe.json"), imagePath); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	if _, err := store.ImagePath(recipe.ID, recipe.Image.Filename); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ImagePath() error = %v, want ErrNotFound", err)
	}
}

func TestFileStoreListSkipsCorruptRecipesButGetRemainsStrict(t *testing.T) {
	root := t.TempDir()
	store := NewFileStore(root)
	valid, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Simmer"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	corruptID := "00000000-0000-4000-8000-000000000002"
	if err := os.Mkdir(filepath.Join(root, corruptID), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, corruptID, "recipe.json"), []byte("{"), 0o640); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	store.logger = slog.New(slog.NewTextHandler(&logs, nil))

	recipes, err := store.List("", "")
	if err != nil || len(recipes) != 1 || recipes[0].ID != valid.ID {
		t.Fatalf("List() = %#v, %v; want valid recipe only", recipes, err)
	}
	if _, err := store.Get(corruptID); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(corrupt) error = %v, want strict decode error", err)
	}
	if !strings.Contains(logs.String(), corruptID) {
		t.Fatalf("skip log = %q, want corrupt recipe ID", logs.String())
	}
}

func TestFileStoreListTreatsRootFailuresAsFatal(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(root, []byte("not a directory"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFileStore(root).List("", ""); err == nil {
		t.Fatal("List() error = nil, want root failure")
	}
}

func TestFileStoreSearchIsTurkishAwareAcrossTranslations(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Servings: 1, Translations: &RecipeTranslations{
		EN: RecipeContent{Title: "Wet burger", Ingredients: []Ingredient{{Name: "beef"}}, Steps: []string{"Cook"}},
		TR: RecipeContent{Title: "Islak hamburger", Ingredients: []Ingredient{{Name: "kıyma"}}, Steps: []string{"Pişir"}},
	}, NutritionPerServing: &Nutrition{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"ıslak", "ISLAK", "KIYMA", "kıyma"} {
		results, err := store.List(query, "")
		if err != nil || len(results) != 1 || results[0].ID != recipe.ID {
			t.Fatalf("List(%q) = %#v, %v; want Turkish match", query, results, err)
		}
	}
}

func TestRatingMarkerDistinguishesExplicitNeutralFromLegacyNeutral(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recipe.HasRating {
		t.Fatal("new recipe HasRating = true, want unrated")
	}
	explicit, err := store.AddFeedback(recipe.ID, FeedbackInput{Rating: RatingNeutral})
	if err != nil || !explicit.HasRating || explicit.Rating != RatingNeutral {
		t.Fatalf("explicit neutral = %#v, %v", explicit, err)
	}
	reloaded, err := store.Get(recipe.ID)
	if err != nil || !reloaded.HasRating {
		t.Fatalf("reloaded explicit neutral = %#v, %v", reloaded, err)
	}
	details, err := os.ReadFile(filepath.Join(store.root, recipe.ID, recipeDetailsFilename))
	if err != nil || !bytes.Contains(details, []byte(`"rated": true`)) {
		t.Fatalf("sidecar = %s, %v; want rated marker", details, err)
	}
	likedPath := filepath.Join(store.root, recipe.ID, "recipe.json")
	data, _ := os.ReadFile(likedPath)
	var legacy map[string]any
	_ = json.Unmarshal(data, &legacy)
	legacy["rating"] = "liked"
	delete(legacy, "hasRating")
	data, _ = json.Marshal(legacy)
	if err := os.WriteFile(likedPath, data, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(store.root, recipe.ID, recipeDetailsFilename)); err != nil {
		t.Fatal(err)
	}
	inferred, err := store.Get(recipe.ID)
	if err != nil || !inferred.HasRating {
		t.Fatalf("legacy liked = %#v, %v; want inferred rated", inferred, err)
	}
}

func TestRecipeSummaryDerivesCookingHistory(t *testing.T) {
	latest := time.Date(2026, 7, 24, 20, 0, 0, 0, time.UTC)
	recipe := Recipe{Notes: []CookingNote{
		{Note: "First", CookedAt: latest.Add(-time.Hour)},
		{Note: "Second", CookedAt: latest},
	}}
	summary := recipe.SummaryView()
	if summary.TimesCooked != 2 || summary.LastCookedAt == nil || !summary.LastCookedAt.Equal(latest) {
		t.Fatalf("SummaryView() = %#v, want derived cooking history", summary)
	}
}

func TestFileStorePreservesAuthorizesAndRemovesThumbnail(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, &StoredImage{
		Data: []byte("original"), Extension: ".png", ThumbnailData: []byte("thumbnail"), Alt: "Soup", SourceType: "uploaded",
	})
	if err != nil {
		t.Fatal(err)
	}
	if recipe.Image == nil || recipe.Image.ThumbnailFilename == "" {
		t.Fatalf("Image = %#v, want thumbnail filename", recipe.Image)
	}
	if _, err := store.ImagePath(recipe.ID, recipe.Image.ThumbnailFilename); err != nil {
		t.Fatalf("ImagePath(thumbnail) error = %v", err)
	}
	updated, err := store.Update(recipe.ID, UpdateRecipeInput{
		ExpectedUpdatedAt: recipe.UpdatedAt, Title: recipe.Title, Ingredients: recipe.Ingredients, Steps: recipe.Steps,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, updated.Image.ThumbnailFilename)); err != nil {
		t.Fatalf("preserved thumbnail error = %v", err)
	}
	thumbnail := updated.Image.ThumbnailFilename
	_, err = store.Update(recipe.ID, UpdateRecipeInput{
		ExpectedUpdatedAt: updated.UpdatedAt, Title: updated.Title, Ingredients: updated.Ingredients, Steps: updated.Steps, RemoveImage: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store.root, recipe.ID, thumbnail)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("removed thumbnail error = %v, want not found", err)
	}
}

func TestFileStoreCreateReportsUnknownCommitStatusAfterPublishing(t *testing.T) {
	store := NewFileStore(t.TempDir())
	realSync := store.syncDirectory
	store.syncDirectory = func(path string) error {
		if path == store.root {
			return errors.New("injected root sync failure")
		}
		return realSync(path)
	}

	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil)
	var unknown *CommitStatusUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("Create() error = %v, want CommitStatusUnknownError", err)
	}
	if recipe.ID == "" {
		t.Fatal("Create() returned no recipe identity for visible committed state")
	}
	visible, getErr := store.Get(recipe.ID)
	if getErr != nil || visible.Title != "Soup" {
		t.Fatalf("Get() = %#v, %v; want visible published recipe", visible, getErr)
	}
}

func TestFileStoreFeedbackReportsUnknownCommitStatusWithVisibleState(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.syncDirectory = func(path string) error {
		if path == filepath.Join(store.root, recipe.ID) {
			return errors.New("injected recipe directory sync failure")
		}
		return syncDirectory(path)
	}

	updated, err := store.AddFeedback(recipe.ID, FeedbackInput{Rating: RatingNeutral, Note: "Good"})
	var unknown *CommitStatusUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("AddFeedback() error = %v, want CommitStatusUnknownError", err)
	}
	if updated.ID != recipe.ID {
		t.Fatalf("AddFeedback() recipe = %#v, want attempted state", updated)
	}
	visible, getErr := store.Get(recipe.ID)
	if getErr != nil || visible.Rating != RatingNeutral || !visible.HasRating || len(visible.Notes) != 1 {
		t.Fatalf("Get() = %#v, %v; want visible feedback state", visible, getErr)
	}
}

func TestFileStoreFeedbackReportsUnknownCommitStatusWhenSidecarFailsBeforeRename(t *testing.T) {
	store := NewFileStore(t.TempDir())
	recipe, err := store.Create(CreateRecipeInput{Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.writeDetailsAtomic = func(string, Recipe, func(string) error) (bool, error) {
		return false, errors.New("injected sidecar write failure before rename")
	}

	updated, err := store.AddFeedback(recipe.ID, FeedbackInput{Rating: RatingLiked, Note: "Good"})
	var unknown *CommitStatusUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("AddFeedback() error = %v, want CommitStatusUnknownError", err)
	}
	if updated.ID != recipe.ID {
		t.Fatalf("AddFeedback() recipe = %#v, want attempted state", updated)
	}
	visible, getErr := store.Get(recipe.ID)
	if getErr != nil || visible.Rating != RatingLiked || len(visible.Notes) != 1 || visible.Notes[0].Note != "Good" {
		t.Fatalf("Get() = %#v, %v; want visibly replaced recipe.json", visible, getErr)
	}
}

func TestFileStoreImagePathRejectsUnsafePersistedFilenames(t *testing.T) {
	root := t.TempDir()
	id := "00000000-0000-4000-8000-000000000001"
	directory := filepath.Join(root, id)
	if err := os.Mkdir(directory, 0o750); err != nil {
		t.Fatal(err)
	}
	recipe := Recipe{
		ID: id, Title: "Soup", Ingredients: []Ingredient{{Name: "stock"}}, Steps: []string{"Cook"},
		Image: &Image{Filename: "../secret.jpg"}, Rating: RatingNeutral, Notes: []CookingNote{},
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := writeJSONFile(filepath.Join(directory, "recipe.json"), recipe); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.jpg"), []byte("secret"), 0o640); err != nil {
		t.Fatal(err)
	}

	if _, err := NewFileStore(root).ImagePath(id, "../secret.jpg"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ImagePath() error = %v, want ErrNotFound", err)
	}
}
