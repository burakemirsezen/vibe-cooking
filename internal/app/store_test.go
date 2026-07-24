package app

import (
	"errors"
	"os"
	"path/filepath"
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
