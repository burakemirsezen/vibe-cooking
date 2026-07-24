package app

import (
	"bytes"
	"encoding/json"
	"time"
)

type Rating string

const (
	RatingNeutral  Rating = "neutral"
	RatingLiked    Rating = "liked"
	RatingDisliked Rating = "disliked"
)

type Ingredient struct {
	Amount string `json:"amount,omitempty"`
	Unit   string `json:"unit,omitempty"`
	Name   string `json:"name"`
	Notes  string `json:"notes,omitempty"`
}

type Image struct {
	Filename          string `json:"filename"`
	ThumbnailFilename string `json:"thumbnailFilename,omitempty"`
	Alt               string `json:"alt"`
	SourceType        string `json:"sourceType"`
	SourceURL         string `json:"sourceUrl,omitempty"`
	Creator           string `json:"creator,omitempty"`
	License           string `json:"license,omitempty"`
	LicenseURL        string `json:"licenseUrl,omitempty"`
}

type CookingNote struct {
	Note     string    `json:"note"`
	CookedAt time.Time `json:"cookedAt"`
}

type RecipeContent struct {
	Title       string       `json:"title"`
	Summary     string       `json:"summary,omitempty"`
	Ingredients []Ingredient `json:"ingredients"`
	Steps       []string     `json:"steps"`
	Tags        []string     `json:"tags,omitempty"`
	ImageAlt    string       `json:"imageAlt,omitempty"`
}

type RecipeTranslations struct {
	EN RecipeContent `json:"en"`
	TR RecipeContent `json:"tr"`
}

type RecipeSummaryContent struct {
	Title       string       `json:"title"`
	Summary     string       `json:"summary,omitempty"`
	Ingredients []Ingredient `json:"ingredients"`
	Tags        []string     `json:"tags,omitempty"`
	ImageAlt    string       `json:"imageAlt,omitempty"`
}

type RecipeSummaryTranslations struct {
	EN RecipeSummaryContent `json:"en"`
	TR RecipeSummaryContent `json:"tr"`
}

type Nutrition struct {
	CaloriesKcal      float64 `json:"caloriesKcal"`
	ProteinGrams      float64 `json:"proteinGrams"`
	CarbohydrateGrams float64 `json:"carbohydrateGrams"`
	FatGrams          float64 `json:"fatGrams"`
	FiberGrams        float64 `json:"fiberGrams"`
}

type Recipe struct {
	ID                  string              `json:"id"`
	Title               string              `json:"title"`
	Summary             string              `json:"summary,omitempty"`
	Servings            int                 `json:"servings,omitempty"`
	PrepTimeMinutes     int                 `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes     int                 `json:"cookTimeMinutes,omitempty"`
	Ingredients         []Ingredient        `json:"ingredients"`
	Steps               []string            `json:"steps"`
	Tags                []string            `json:"tags,omitempty"`
	Translations        *RecipeTranslations `json:"translations,omitempty"`
	NutritionPerServing *Nutrition          `json:"nutritionPerServing,omitempty"`
	Rating              Rating              `json:"rating"`
	HasRating           bool                `json:"hasRating"`
	Notes               []CookingNote       `json:"notes"`
	Image               *Image              `json:"image,omitempty"`
	CreatedAt           time.Time           `json:"createdAt"`
	UpdatedAt           time.Time           `json:"updatedAt"`
}

type RecipeSummary struct {
	ID                  string                     `json:"id"`
	Title               string                     `json:"title"`
	Summary             string                     `json:"summary,omitempty"`
	Servings            int                        `json:"servings,omitempty"`
	PrepTimeMinutes     int                        `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes     int                        `json:"cookTimeMinutes,omitempty"`
	Ingredients         []Ingredient               `json:"ingredients"`
	Tags                []string                   `json:"tags,omitempty"`
	Translations        *RecipeSummaryTranslations `json:"translations,omitempty"`
	NutritionPerServing *Nutrition                 `json:"nutritionPerServing,omitempty"`
	Rating              Rating                     `json:"rating"`
	HasRating           bool                       `json:"hasRating"`
	Image               *Image                     `json:"image,omitempty"`
	TimesCooked         int                        `json:"timesCooked"`
	LastCookedAt        *time.Time                 `json:"lastCookedAt,omitempty"`
	CreatedAt           time.Time                  `json:"createdAt"`
	UpdatedAt           time.Time                  `json:"updatedAt"`
}

func (recipe Recipe) SummaryView() RecipeSummary {
	var translations *RecipeSummaryTranslations
	if recipe.Translations != nil {
		translations = &RecipeSummaryTranslations{
			EN: recipe.Translations.EN.SummaryView(),
			TR: recipe.Translations.TR.SummaryView(),
		}
	}
	var lastCookedAt *time.Time
	for _, note := range recipe.Notes {
		if note.CookedAt.IsZero() || lastCookedAt != nil && !note.CookedAt.After(*lastCookedAt) {
			continue
		}
		value := note.CookedAt
		lastCookedAt = &value
	}
	return RecipeSummary{
		ID:                  recipe.ID,
		Title:               recipe.Title,
		Summary:             recipe.Summary,
		Servings:            recipe.Servings,
		PrepTimeMinutes:     recipe.PrepTimeMinutes,
		CookTimeMinutes:     recipe.CookTimeMinutes,
		Ingredients:         recipe.Ingredients,
		Tags:                recipe.Tags,
		Translations:        translations,
		NutritionPerServing: recipe.NutritionPerServing,
		Rating:              recipe.Rating,
		HasRating:           recipe.HasRating,
		Image:               recipe.Image,
		TimesCooked:         len(recipe.Notes),
		LastCookedAt:        lastCookedAt,
		CreatedAt:           recipe.CreatedAt,
		UpdatedAt:           recipe.UpdatedAt,
	}
}

func (content RecipeContent) SummaryView() RecipeSummaryContent {
	return RecipeSummaryContent{
		Title:       content.Title,
		Summary:     content.Summary,
		Ingredients: content.Ingredients,
		Tags:        content.Tags,
		ImageAlt:    content.ImageAlt,
	}
}

type OpenAIFileRef struct {
	Name         string `json:"name"`
	ID           string `json:"id"`
	MIMEType     string `json:"mime_type"`
	DownloadLink string `json:"download_link"`
}

func (ref *OpenAIFileRef) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte(`"`)) {
		return json.Unmarshal(data, &ref.ID)
	}
	type fileRef OpenAIFileRef
	return json.Unmarshal(data, (*fileRef)(ref))
}

type CreateRecipeInput struct {
	Title               string              `json:"title"`
	Summary             string              `json:"summary,omitempty"`
	Servings            int                 `json:"servings,omitempty"`
	PrepTimeMinutes     int                 `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes     int                 `json:"cookTimeMinutes,omitempty"`
	Ingredients         []Ingredient        `json:"ingredients"`
	Steps               []string            `json:"steps"`
	Tags                []string            `json:"tags,omitempty"`
	ImageAlt            string              `json:"imageAlt,omitempty"`
	ImageSourceType     string              `json:"imageSourceType,omitempty"`
	OpenAIFileIDRefs    []OpenAIFileRef     `json:"openaiFileIdRefs,omitempty"`
	Translations        *RecipeTranslations `json:"translations,omitempty"`
	NutritionPerServing *Nutrition          `json:"nutritionPerServing,omitempty"`
}

type UpdateRecipeInput struct {
	ExpectedUpdatedAt   time.Time           `json:"expectedUpdatedAt"`
	Title               string              `json:"title"`
	Summary             string              `json:"summary,omitempty"`
	Servings            int                 `json:"servings,omitempty"`
	PrepTimeMinutes     int                 `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes     int                 `json:"cookTimeMinutes,omitempty"`
	Ingredients         []Ingredient        `json:"ingredients"`
	Steps               []string            `json:"steps"`
	Tags                []string            `json:"tags,omitempty"`
	ImageAlt            string              `json:"imageAlt,omitempty"`
	ImageSourceType     string              `json:"imageSourceType,omitempty"`
	OpenAIFileIDRefs    []OpenAIFileRef     `json:"openaiFileIdRefs,omitempty"`
	RemoveImage         bool                `json:"removeImage,omitempty"`
	Translations        *RecipeTranslations `json:"translations,omitempty"`
	NutritionPerServing *Nutrition          `json:"nutritionPerServing,omitempty"`
}

func (input UpdateRecipeInput) recipeInput() CreateRecipeInput {
	return CreateRecipeInput{
		Title:               input.Title,
		Summary:             input.Summary,
		Servings:            input.Servings,
		PrepTimeMinutes:     input.PrepTimeMinutes,
		CookTimeMinutes:     input.CookTimeMinutes,
		Ingredients:         input.Ingredients,
		Steps:               input.Steps,
		Tags:                input.Tags,
		ImageAlt:            input.ImageAlt,
		ImageSourceType:     input.ImageSourceType,
		Translations:        input.Translations,
		NutritionPerServing: input.NutritionPerServing,
	}
}

type FeedbackInput struct {
	Rating   Rating    `json:"rating,omitempty"`
	Note     string    `json:"note,omitempty"`
	CookedAt time.Time `json:"cookedAt,omitempty"`
}
