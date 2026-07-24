package app

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound = errors.New("recipe not found")
	ErrConflict = errors.New("recipe changed since it was read")
)

const recipeDetailsFilename = "recipe-v0.3.json"

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type CommitStatusUnknownError struct {
	Err error
}

func (e *CommitStatusUnknownError) Error() string {
	return "filesystem change is visible but its durable commit status is unknown: " + e.Err.Error()
}

func (e *CommitStatusUnknownError) Unwrap() error { return e.Err }

type StoredImage struct {
	Data          []byte
	Extension     string
	ThumbnailData []byte
	Alt           string
	SourceType    string
}

type recipeDetails struct {
	Translations        *RecipeTranslations `json:"translations,omitempty"`
	NutritionPerServing *Nutrition          `json:"nutritionPerServing,omitempty"`
	Rated               *bool               `json:"rated,omitempty"`
}

type FileStore struct {
	root               string
	now                func() time.Time
	logger             *slog.Logger
	syncDirectory      func(string) error
	writeDetailsAtomic func(string, Recipe, func(string) error) (bool, error)
	mu                 sync.RWMutex
}

func NewFileStore(root string) *FileStore {
	return &FileStore{
		root: root, now: time.Now, logger: slog.Default(), syncDirectory: syncDirectory,
		writeDetailsAtomic: writeRecipeDetailsAtomic,
	}
}

func (s *FileStore) Create(input CreateRecipeInput, image *StoredImage) (Recipe, error) {
	input, err := prepareCreateInput(input)
	if err != nil {
		return Recipe{}, err
	}

	now := s.now().UTC()
	recipe := Recipe{
		ID:                  newID(),
		Title:               input.Title,
		Summary:             input.Summary,
		Servings:            input.Servings,
		PrepTimeMinutes:     input.PrepTimeMinutes,
		CookTimeMinutes:     input.CookTimeMinutes,
		Ingredients:         normalizeIngredients(input.Ingredients),
		Steps:               normalizeSteps(input.Steps),
		Tags:                normalizeTags(input.Tags),
		Translations:        input.Translations,
		NutritionPerServing: input.NutritionPerServing,
		Rating:              RatingNeutral,
		Notes:               []CookingNote{},
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if image != nil {
		filename := "image" + image.Extension
		recipe.Image = &Image{
			Filename: filename, Alt: strings.TrimSpace(image.Alt), SourceType: image.SourceType,
		}
		if len(image.ThumbnailData) > 0 {
			recipe.Image.ThumbnailFilename = "thumbnail.jpg"
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.root, 0o750); err != nil {
		return Recipe{}, fmt.Errorf("create recipe root: %w", err)
	}
	tempDir, err := os.MkdirTemp(s.root, ".new-recipe-")
	if err != nil {
		return Recipe{}, fmt.Errorf("create temporary recipe directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	if image != nil {
		if err := writeBytesSynced(filepath.Join(tempDir, recipe.Image.Filename), image.Data); err != nil {
			return Recipe{}, fmt.Errorf("write recipe image: %w", err)
		}
		if recipe.Image.ThumbnailFilename != "" {
			if err := writeBytesSynced(filepath.Join(tempDir, recipe.Image.ThumbnailFilename), image.ThumbnailData); err != nil {
				return Recipe{}, fmt.Errorf("write recipe thumbnail: %w", err)
			}
		}
	}
	if err := writeRecipeJSONFile(filepath.Join(tempDir, "recipe.json"), recipe); err != nil {
		return Recipe{}, err
	}
	if err := writeRecipeDetailsFile(filepath.Join(tempDir, recipeDetailsFilename), recipe); err != nil {
		return Recipe{}, err
	}
	if err := s.syncDirectory(tempDir); err != nil {
		return Recipe{}, fmt.Errorf("sync recipe directory: %w", err)
	}
	if err := os.Rename(tempDir, filepath.Join(s.root, recipe.ID)); err != nil {
		return Recipe{}, fmt.Errorf("publish recipe: %w", err)
	}
	if err := s.syncDirectory(s.root); err != nil {
		return recipe, &CommitStatusUnknownError{Err: fmt.Errorf("sync recipe root: %w", err)}
	}
	return recipe, nil
}

func (s *FileStore) Ready() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.root, 0o750); err != nil {
		return fmt.Errorf("create recipe root: %w", err)
	}
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return fmt.Errorf("read recipe root: %w", err)
	}
	cleaned := false
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(s.root, entry.Name())
		switch {
		case strings.HasPrefix(entry.Name(), ".replaced-"):
			id := strings.TrimPrefix(entry.Name(), ".replaced-")
			if !validID(id) {
				continue
			}
			target := filepath.Join(s.root, id)
			if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
				if err := os.Rename(path, target); err != nil {
					return fmt.Errorf("restore interrupted recipe update: %w", err)
				}
			} else if err != nil {
				return fmt.Errorf("inspect interrupted recipe update: %w", err)
			} else if err := os.RemoveAll(path); err != nil {
				return fmt.Errorf("clean replaced recipe: %w", err)
			}
			cleaned = true
		case strings.HasPrefix(entry.Name(), ".update-"), strings.HasPrefix(entry.Name(), ".deleted-"):
			if err := os.RemoveAll(path); err != nil {
				return fmt.Errorf("clean temporary recipe directory: %w", err)
			}
			cleaned = true
		}
	}
	if cleaned {
		if err := s.syncDirectory(s.root); err != nil {
			return fmt.Errorf("sync deleted recipe cleanup: %w", err)
		}
	}
	probe, err := os.CreateTemp(s.root, ".ready-")
	if err != nil {
		return fmt.Errorf("create storage probe: %w", err)
	}
	probePath := probe.Name()
	defer os.Remove(probePath)
	if _, err := probe.WriteString("ready"); err != nil {
		probe.Close()
		return fmt.Errorf("write storage probe: %w", err)
	}
	if err := probe.Sync(); err != nil {
		probe.Close()
		return fmt.Errorf("sync storage probe: %w", err)
	}
	if err := probe.Close(); err != nil {
		return fmt.Errorf("close storage probe: %w", err)
	}
	data, err := os.ReadFile(probePath)
	if err != nil || string(data) != "ready" {
		return errors.New("read storage probe")
	}
	if err := os.Remove(probePath); err != nil {
		return fmt.Errorf("remove storage probe: %w", err)
	}
	return nil
}

func (s *FileStore) Get(id string) (Recipe, error) {
	if !validID(id) {
		return Recipe{}, ErrNotFound
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readRecipe(id)
}

func (s *FileStore) List(query string, rating Rating) ([]Recipe, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return []Recipe{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read recipe root: %w", err)
	}

	recipes := make([]Recipe, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || !validID(entry.Name()) {
			continue
		}
		recipe, err := s.readRecipe(entry.Name())
		if err != nil {
			s.logger.Warn("skipping unreadable recipe", "recipeID", entry.Name(), "error", err)
			continue
		}
		if rating != "" && recipe.Rating != rating {
			continue
		}
		if query != "" && !matchesQuery(recipe, query) {
			continue
		}
		recipes = append(recipes, recipe)
	}
	sort.Slice(recipes, func(i, j int) bool {
		return recipes[i].UpdatedAt.After(recipes[j].UpdatedAt)
	})
	return recipes, nil
}

func (s *FileStore) AddFeedback(id string, input FeedbackInput) (Recipe, error) {
	if !validID(id) {
		return Recipe{}, ErrNotFound
	}
	input.Note = strings.TrimSpace(input.Note)
	if input.Rating != "" && !validRating(input.Rating) {
		return Recipe{}, &ValidationError{Message: "rating must be liked, neutral, or disliked"}
	}
	if utf8.RuneCountInString(input.Note) > 2000 {
		return Recipe{}, &ValidationError{Message: "note must be 2000 characters or fewer"}
	}
	if input.Rating == "" && input.Note == "" {
		return Recipe{}, &ValidationError{Message: "rating or note is required"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	recipe, err := s.readRecipe(id)
	if err != nil {
		return Recipe{}, err
	}
	if input.Rating != "" {
		recipe.Rating = input.Rating
		recipe.HasRating = true
	}
	if input.Note != "" {
		if len(recipe.Notes) >= 500 {
			return Recipe{}, &ValidationError{Message: "a recipe cannot contain more than 500 cooking notes"}
		}
		cookedAt := input.CookedAt
		if cookedAt.IsZero() {
			cookedAt = s.now()
		}
		recipe.Notes = append(recipe.Notes, CookingNote{Note: input.Note, CookedAt: cookedAt.UTC()})
	}
	recipe.UpdatedAt = nextUpdatedAt(s.now(), recipe.UpdatedAt)
	var commitStatusUnknown error
	if _, err := writeRecipeJSONAtomic(filepath.Join(s.root, id, "recipe.json"), recipe, s.syncDirectory); err != nil {
		if isCommitStatusUnknown(err) {
			commitStatusUnknown = err
		} else {
			return Recipe{}, err
		}
	}
	if _, err := s.writeDetailsAtomic(filepath.Join(s.root, id, recipeDetailsFilename), recipe, s.syncDirectory); err != nil {
		if isCommitStatusUnknown(err) || commitStatusUnknown != nil {
			return recipe, errors.Join(commitStatusUnknown, err)
		}
		return recipe, &CommitStatusUnknownError{Err: fmt.Errorf("write recipe details after replacing recipe: %w", err)}
	}
	if commitStatusUnknown != nil {
		return recipe, commitStatusUnknown
	}
	return recipe, nil
}

func (s *FileStore) Update(id string, input UpdateRecipeInput, image *StoredImage) (Recipe, error) {
	if !validID(id) {
		return Recipe{}, ErrNotFound
	}
	input, err := prepareUpdateInput(input)
	if err != nil {
		return Recipe{}, err
	}
	if input.ExpectedUpdatedAt.IsZero() {
		return Recipe{}, &ValidationError{Message: "expectedUpdatedAt is required"}
	}
	if input.RemoveImage && image != nil {
		return Recipe{}, &ValidationError{Message: "removeImage cannot be used with a replacement image"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	recipe, err := s.readRecipe(id)
	if err != nil {
		return Recipe{}, err
	}
	if !recipe.UpdatedAt.Equal(input.ExpectedUpdatedAt.UTC()) {
		return Recipe{}, ErrConflict
	}
	recipe.Title = input.Title
	recipe.Summary = input.Summary
	recipe.Servings = input.Servings
	recipe.PrepTimeMinutes = input.PrepTimeMinutes
	recipe.CookTimeMinutes = input.CookTimeMinutes
	recipe.Ingredients = normalizeIngredients(input.Ingredients)
	recipe.Steps = normalizeSteps(input.Steps)
	recipe.Tags = normalizeTags(input.Tags)
	if input.Translations != nil {
		recipe.Translations = input.Translations
	} else if recipe.Translations != nil {
		translations := *recipe.Translations
		imageAlt := translations.EN.ImageAlt
		if input.ImageAlt != "" {
			imageAlt = strings.TrimSpace(input.ImageAlt)
		}
		translations.EN = RecipeContent{
			Title:       recipe.Title,
			Summary:     recipe.Summary,
			Ingredients: recipe.Ingredients,
			Steps:       recipe.Steps,
			Tags:        recipe.Tags,
			ImageAlt:    imageAlt,
		}
		recipe.Translations = &translations
	}
	if input.NutritionPerServing != nil {
		recipe.NutritionPerServing = input.NutritionPerServing
	}
	if image == nil && !input.RemoveImage && recipe.Image != nil {
		if input.Translations != nil {
			recipe.Image.Alt = input.Translations.EN.ImageAlt
		} else if input.ImageAlt != "" {
			recipe.Image.Alt = strings.TrimSpace(input.ImageAlt)
		}
	}
	recipe.UpdatedAt = nextUpdatedAt(s.now(), recipe.UpdatedAt)

	recipeDir := filepath.Join(s.root, id)
	tempDir, err := os.MkdirTemp(s.root, ".update-"+id+"-")
	if err != nil {
		return Recipe{}, fmt.Errorf("create temporary recipe update: %w", err)
	}
	defer os.RemoveAll(tempDir)

	if image != nil {
		filename := "image-" + strings.ReplaceAll(newID(), "-", "") + image.Extension
		if err := writeBytesSynced(filepath.Join(tempDir, filename), image.Data); err != nil {
			return Recipe{}, fmt.Errorf("write replacement recipe image: %w", err)
		}
		recipe.Image = &Image{Filename: filename, Alt: strings.TrimSpace(image.Alt), SourceType: image.SourceType}
		if len(image.ThumbnailData) > 0 {
			recipe.Image.ThumbnailFilename = "thumbnail-" + strings.ReplaceAll(newID(), "-", "") + ".jpg"
			if err := writeBytesSynced(filepath.Join(tempDir, recipe.Image.ThumbnailFilename), image.ThumbnailData); err != nil {
				return Recipe{}, fmt.Errorf("write replacement recipe thumbnail: %w", err)
			}
		}
	} else if input.RemoveImage {
		recipe.Image = nil
	} else if recipe.Image != nil {
		if err := copyRegularFile(filepath.Join(recipeDir, recipe.Image.Filename), filepath.Join(tempDir, recipe.Image.Filename)); err != nil {
			return Recipe{}, fmt.Errorf("copy recipe image: %w", err)
		}
		if recipe.Image.ThumbnailFilename != "" {
			if err := copyRegularFile(filepath.Join(recipeDir, recipe.Image.ThumbnailFilename), filepath.Join(tempDir, recipe.Image.ThumbnailFilename)); err != nil {
				return Recipe{}, fmt.Errorf("copy recipe thumbnail: %w", err)
			}
		}
	}
	if err := writeRecipeJSONFile(filepath.Join(tempDir, "recipe.json"), recipe); err != nil {
		return Recipe{}, err
	}
	if err := writeRecipeDetailsFile(filepath.Join(tempDir, recipeDetailsFilename), recipe); err != nil {
		return Recipe{}, err
	}
	if err := s.syncDirectory(tempDir); err != nil {
		return Recipe{}, fmt.Errorf("sync temporary recipe update: %w", err)
	}

	backupDir := filepath.Join(s.root, ".replaced-"+id)
	if err := os.Rename(recipeDir, backupDir); err != nil {
		return Recipe{}, fmt.Errorf("stage previous recipe: %w", err)
	}
	if err := os.Rename(tempDir, recipeDir); err != nil {
		if rollbackErr := os.Rename(backupDir, recipeDir); rollbackErr != nil {
			return Recipe{}, fmt.Errorf("publish recipe update: %v; rollback recipe: %w", err, rollbackErr)
		}
		return Recipe{}, fmt.Errorf("publish recipe update: %w", err)
	}
	if err := s.syncDirectory(s.root); err != nil {
		if rollbackErr := rollbackRecipeSwap(recipeDir, backupDir, tempDir, s.root, s.syncDirectory); rollbackErr != nil {
			return Recipe{}, fmt.Errorf("sync recipe update: %v; rollback recipe: %w", err, rollbackErr)
		}
		return Recipe{}, fmt.Errorf("sync recipe update: %w", err)
	}
	_ = os.RemoveAll(backupDir)
	_ = s.syncDirectory(s.root)
	return recipe, nil
}

func (s *FileStore) Delete(id string) error {
	if !validID(id) {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.readRecipe(id); err != nil {
		return err
	}

	recipeDir := filepath.Join(s.root, id)
	tombstone := filepath.Join(s.root, ".deleted-"+id)
	if err := os.Rename(recipeDir, tombstone); err != nil {
		return fmt.Errorf("hide deleted recipe: %w", err)
	}
	if err := s.syncDirectory(s.root); err != nil {
		if rollbackErr := os.Rename(tombstone, recipeDir); rollbackErr == nil {
			_ = s.syncDirectory(s.root)
		}
		return fmt.Errorf("sync deleted recipe: %w", err)
	}
	_ = os.RemoveAll(tombstone)
	_ = s.syncDirectory(s.root)
	return nil
}

func (s *FileStore) ImagePath(id, filename string) (string, error) {
	recipe, err := s.Get(id)
	if err != nil || recipe.Image == nil || !safeMediaFilename(filename) ||
		(recipe.Image.Filename != filename && recipe.Image.ThumbnailFilename != filename) {
		return "", ErrNotFound
	}
	path := filepath.Join(s.root, id, filename)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return path, nil
}

func safeMediaFilename(filename string) bool {
	return filename != "" && filename != "." && filepath.Base(filename) == filename && !strings.ContainsAny(filename, `/\`)
}

func (s *FileStore) readRecipe(id string) (Recipe, error) {
	path := filepath.Join(s.root, id, "recipe.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		return Recipe{}, ErrNotFound
	}
	if err != nil {
		return Recipe{}, fmt.Errorf("inspect recipe %s: %w", id, err)
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Recipe{}, ErrNotFound
	}
	if err != nil {
		return Recipe{}, fmt.Errorf("read recipe %s: %w", id, err)
	}
	var recipe Recipe
	if err := json.Unmarshal(data, &recipe); err != nil {
		return Recipe{}, fmt.Errorf("decode recipe %s: %w", id, err)
	}
	if recipe.Notes == nil {
		recipe.Notes = []CookingNote{}
	}
	if recipe.Rating == RatingLiked || recipe.Rating == RatingDisliked {
		recipe.HasRating = true
	}
	detailsData, err := os.ReadFile(filepath.Join(s.root, id, recipeDetailsFilename))
	if err == nil {
		var details recipeDetails
		if err := json.Unmarshal(detailsData, &details); err != nil {
			return Recipe{}, fmt.Errorf("decode recipe details %s: %w", id, err)
		}
		if details.Translations != nil {
			translations := *details.Translations
			imageAlt := translations.EN.ImageAlt
			if recipe.Image != nil && recipe.Image.Alt != "" {
				imageAlt = recipe.Image.Alt
			}
			translations.EN = RecipeContent{
				Title: recipe.Title, Summary: recipe.Summary, Ingredients: recipe.Ingredients,
				Steps: recipe.Steps, Tags: recipe.Tags, ImageAlt: imageAlt,
			}
			recipe.Translations = &translations
		}
		recipe.NutritionPerServing = details.NutritionPerServing
		if recipe.Rating == RatingNeutral && details.Rated != nil {
			recipe.HasRating = *details.Rated
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Recipe{}, fmt.Errorf("read recipe details %s: %w", id, err)
	}
	return recipe, nil
}

func validateCreateInput(input CreateRecipeInput) error {
	if input.Title == "" || utf8.RuneCountInString(input.Title) > 200 {
		return &ValidationError{Message: "title is required and must be 200 characters or fewer"}
	}
	if utf8.RuneCountInString(input.Summary) > 1000 {
		return &ValidationError{Message: "summary must be 1000 characters or fewer"}
	}
	if input.Servings < 0 || input.PrepTimeMinutes < 0 || input.CookTimeMinutes < 0 {
		return &ValidationError{Message: "servings and times cannot be negative"}
	}
	if len(input.Ingredients) == 0 || len(input.Ingredients) > 100 {
		return &ValidationError{Message: "between 1 and 100 ingredients are required"}
	}
	for _, ingredient := range input.Ingredients {
		if strings.TrimSpace(ingredient.Name) == "" || utf8.RuneCountInString(ingredient.Name) > 200 {
			return &ValidationError{Message: "every ingredient needs a name of 200 characters or fewer"}
		}
		if utf8.RuneCountInString(ingredient.Notes) > 200 {
			return &ValidationError{Message: "ingredient notes must be 200 characters or fewer"}
		}
	}
	if len(input.Steps) == 0 || len(input.Steps) > 100 {
		return &ValidationError{Message: "between 1 and 100 steps are required"}
	}
	for _, step := range input.Steps {
		if strings.TrimSpace(step) == "" || utf8.RuneCountInString(step) > 4000 {
			return &ValidationError{Message: "every step must contain 1 to 4000 characters"}
		}
	}
	if len(input.Tags) > 30 {
		return &ValidationError{Message: "no more than 30 tags are allowed"}
	}
	if utf8.RuneCountInString(input.ImageAlt) > 300 {
		return &ValidationError{Message: "image alt text must be 300 characters or fewer"}
	}
	return nil
}

func prepareCreateInput(input CreateRecipeInput) (CreateRecipeInput, error) {
	if input.Translations != nil {
		translations, err := normalizeTranslations(*input.Translations)
		if err != nil {
			return CreateRecipeInput{}, err
		}
		input.Translations = &translations
		input.Title = translations.EN.Title
		input.Summary = translations.EN.Summary
		input.Ingredients = translations.EN.Ingredients
		input.Steps = translations.EN.Steps
		input.Tags = translations.EN.Tags
		if input.ImageAlt == "" {
			input.ImageAlt = translations.EN.ImageAlt
		}
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Summary = strings.TrimSpace(input.Summary)
	if err := validateCreateInput(input); err != nil {
		return CreateRecipeInput{}, err
	}
	if err := validateNutrition(input.NutritionPerServing); err != nil {
		return CreateRecipeInput{}, err
	}
	if input.NutritionPerServing != nil && input.Servings <= 0 {
		return CreateRecipeInput{}, &ValidationError{Message: "servings must be greater than zero when nutrition is provided"}
	}
	return input, nil
}

func prepareUpdateInput(input UpdateRecipeInput) (UpdateRecipeInput, error) {
	prepared, err := prepareCreateInput(input.recipeInput())
	if err != nil {
		return UpdateRecipeInput{}, err
	}
	input.Title = prepared.Title
	input.Summary = prepared.Summary
	input.Ingredients = prepared.Ingredients
	input.Steps = prepared.Steps
	input.Tags = prepared.Tags
	input.ImageAlt = prepared.ImageAlt
	input.Translations = prepared.Translations
	input.NutritionPerServing = prepared.NutritionPerServing
	return input, nil
}

func normalizeTranslations(translations RecipeTranslations) (RecipeTranslations, error) {
	english, err := normalizeRecipeContent(translations.EN)
	if err != nil {
		return RecipeTranslations{}, &ValidationError{Message: "English translation: " + err.Error()}
	}
	turkish, err := normalizeRecipeContent(translations.TR)
	if err != nil {
		return RecipeTranslations{}, &ValidationError{Message: "Turkish translation: " + err.Error()}
	}
	return RecipeTranslations{EN: english, TR: turkish}, nil
}

func normalizeRecipeContent(content RecipeContent) (RecipeContent, error) {
	input := CreateRecipeInput{
		Title:       strings.TrimSpace(content.Title),
		Summary:     strings.TrimSpace(content.Summary),
		Ingredients: content.Ingredients,
		Steps:       content.Steps,
		Tags:        content.Tags,
		ImageAlt:    strings.TrimSpace(content.ImageAlt),
	}
	if err := validateCreateInput(input); err != nil {
		return RecipeContent{}, err
	}
	return RecipeContent{
		Title:       input.Title,
		Summary:     input.Summary,
		Ingredients: normalizeIngredients(input.Ingredients),
		Steps:       normalizeSteps(input.Steps),
		Tags:        normalizeTags(input.Tags),
		ImageAlt:    input.ImageAlt,
	}, nil
}

func validateNutrition(nutrition *Nutrition) error {
	if nutrition == nil {
		return nil
	}
	values := []float64{
		nutrition.CaloriesKcal,
		nutrition.ProteinGrams,
		nutrition.CarbohydrateGrams,
		nutrition.FatGrams,
		nutrition.FiberGrams,
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return &ValidationError{Message: "nutrition values must be finite and nonnegative"}
		}
	}
	return nil
}

func normalizeIngredients(values []Ingredient) []Ingredient {
	result := make([]Ingredient, len(values))
	for i, value := range values {
		result[i] = Ingredient{
			Amount: strings.TrimSpace(value.Amount),
			Unit:   strings.TrimSpace(value.Unit),
			Name:   strings.TrimSpace(value.Name),
			Notes:  strings.TrimSpace(value.Notes),
		}
	}
	return result
}

func normalizeSteps(values []string) []string {
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = strings.TrimSpace(value)
	}
	return result
}

func normalizeTags(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func matchesQuery(recipe Recipe, query string) bool {
	parts := []string{recipe.Title, recipe.Summary, strings.Join(recipe.Tags, " ")}
	for _, ingredient := range recipe.Ingredients {
		parts = append(parts, ingredient.Name, ingredient.Notes)
	}
	if recipe.Translations != nil {
		for _, content := range []RecipeContent{recipe.Translations.EN, recipe.Translations.TR} {
			parts = append(parts, content.Title, content.Summary, strings.Join(content.Tags, " "))
			for _, ingredient := range content.Ingredients {
				parts = append(parts, ingredient.Name, ingredient.Notes)
			}
		}
	}
	return strings.Contains(searchFold(strings.Join(parts, " ")), searchFold(query))
}

func searchFold(value string) string {
	value = strings.NewReplacer("İ", "i", "I", "i", "ı", "i").Replace(value)
	return strings.ToLower(value)
}

func validRating(rating Rating) bool {
	return rating == RatingNeutral || rating == RatingLiked || rating == RatingDisliked
}

func nextUpdatedAt(now, previous time.Time) time.Time {
	now = now.UTC()
	if !now.After(previous) {
		return previous.Add(time.Nanosecond)
	}
	return now
}

func validID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i, character := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if character != '-' {
				return false
			}
			continue
		}
		if !strings.ContainsRune("0123456789abcdef", character) {
			return false
		}
	}
	return true
}

func newID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(fmt.Sprintf("generate recipe ID: %v", err))
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	hexID := hex.EncodeToString(bytes)
	return hexID[0:8] + "-" + hexID[8:12] + "-" + hexID[12:16] + "-" + hexID[16:20] + "-" + hexID[20:]
}

func writeJSONFile(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode recipe: %w", err)
	}
	data = append(data, '\n')
	if err := writeBytesSynced(path, data); err != nil {
		return fmt.Errorf("write recipe: %w", err)
	}
	return nil
}

func writeRecipeJSONFile(path string, recipe Recipe) error {
	recipe.Translations = nil
	recipe.NutritionPerServing = nil
	return writeJSONFile(path, recipe)
}

func writeRecipeJSONAtomic(path string, recipe Recipe, syncDir func(string) error) (bool, error) {
	recipe.Translations = nil
	recipe.NutritionPerServing = nil
	return writeJSONAtomic(path, recipe, syncDir)
}

func writeRecipeDetailsFile(path string, recipe Recipe) error {
	rated := recipe.HasRating
	if err := writeJSONFile(path, recipeDetails{
		Translations: recipe.Translations, NutritionPerServing: recipe.NutritionPerServing, Rated: &rated,
	}); err != nil {
		return fmt.Errorf("write recipe details: %w", err)
	}
	return nil
}

func writeRecipeDetailsAtomic(path string, recipe Recipe, syncDir func(string) error) (bool, error) {
	rated := recipe.HasRating
	written, err := writeJSONAtomic(path, recipeDetails{
		Translations: recipe.Translations, NutritionPerServing: recipe.NutritionPerServing, Rated: &rated,
	}, syncDir)
	if err != nil {
		return written, fmt.Errorf("write recipe details: %w", err)
	}
	return written, nil
}

func writeJSONAtomic(path string, value any, syncDir func(string) error) (bool, error) {
	temp, err := os.CreateTemp(filepath.Dir(path), ".recipe-*.json")
	if err != nil {
		return false, fmt.Errorf("create temporary recipe file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o640); err != nil {
		temp.Close()
		return false, fmt.Errorf("set recipe permissions: %w", err)
	}
	encoder := json.NewEncoder(temp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		temp.Close()
		return false, fmt.Errorf("encode recipe: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return false, fmt.Errorf("sync recipe: %w", err)
	}
	if err := temp.Close(); err != nil {
		return false, fmt.Errorf("close recipe: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return false, fmt.Errorf("replace recipe: %w", err)
	}
	if err := syncDir(filepath.Dir(path)); err != nil {
		return true, &CommitStatusUnknownError{Err: fmt.Errorf("sync recipe directory: %w", err)}
	}
	return true, nil
}

func writeBytesSynced(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func copyRegularFile(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("source is not a regular file")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return writeBytesSynced(destination, data)
}

func rollbackRecipeSwap(recipeDir, backupDir, tempDir, root string, syncDir func(string) error) error {
	if err := os.Rename(recipeDir, tempDir); err != nil {
		return err
	}
	if err := os.Rename(backupDir, recipeDir); err != nil {
		_ = os.Rename(tempDir, recipeDir)
		return err
	}
	return syncDir(root)
}

func isCommitStatusUnknown(err error) bool {
	var unknown *CommitStatusUnknownError
	return errors.As(err, &unknown)
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
