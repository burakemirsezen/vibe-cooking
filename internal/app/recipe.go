package app

import "time"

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
	Filename   string `json:"filename"`
	Alt        string `json:"alt"`
	SourceType string `json:"sourceType"`
	SourceURL  string `json:"sourceUrl,omitempty"`
	Creator    string `json:"creator,omitempty"`
	License    string `json:"license,omitempty"`
	LicenseURL string `json:"licenseUrl,omitempty"`
}

type CookingNote struct {
	Note     string    `json:"note"`
	CookedAt time.Time `json:"cookedAt"`
}

type Recipe struct {
	ID              string        `json:"id"`
	Title           string        `json:"title"`
	Summary         string        `json:"summary,omitempty"`
	Servings        int           `json:"servings,omitempty"`
	PrepTimeMinutes int           `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes int           `json:"cookTimeMinutes,omitempty"`
	Ingredients     []Ingredient  `json:"ingredients"`
	Steps           []string      `json:"steps"`
	Tags            []string      `json:"tags,omitempty"`
	Rating          Rating        `json:"rating"`
	Notes           []CookingNote `json:"notes"`
	Image           *Image        `json:"image,omitempty"`
	CreatedAt       time.Time     `json:"createdAt"`
	UpdatedAt       time.Time     `json:"updatedAt"`
}

type RecipeSummary struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Summary         string       `json:"summary,omitempty"`
	Servings        int          `json:"servings,omitempty"`
	PrepTimeMinutes int          `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes int          `json:"cookTimeMinutes,omitempty"`
	Ingredients     []Ingredient `json:"ingredients"`
	Tags            []string     `json:"tags,omitempty"`
	Rating          Rating       `json:"rating"`
	Image           *Image       `json:"image,omitempty"`
	CreatedAt       time.Time    `json:"createdAt"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

func (recipe Recipe) SummaryView() RecipeSummary {
	return RecipeSummary{
		ID:              recipe.ID,
		Title:           recipe.Title,
		Summary:         recipe.Summary,
		Servings:        recipe.Servings,
		PrepTimeMinutes: recipe.PrepTimeMinutes,
		CookTimeMinutes: recipe.CookTimeMinutes,
		Ingredients:     recipe.Ingredients,
		Tags:            recipe.Tags,
		Rating:          recipe.Rating,
		Image:           recipe.Image,
		CreatedAt:       recipe.CreatedAt,
		UpdatedAt:       recipe.UpdatedAt,
	}
}

type OpenAIFileRef struct {
	Name         string `json:"name"`
	ID           string `json:"id"`
	MIMEType     string `json:"mime_type"`
	DownloadLink string `json:"download_link"`
}

type CreateRecipeInput struct {
	Title            string          `json:"title"`
	Summary          string          `json:"summary,omitempty"`
	Servings         int             `json:"servings,omitempty"`
	PrepTimeMinutes  int             `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes  int             `json:"cookTimeMinutes,omitempty"`
	Ingredients      []Ingredient    `json:"ingredients"`
	Steps            []string        `json:"steps"`
	Tags             []string        `json:"tags,omitempty"`
	ImageAlt         string          `json:"imageAlt,omitempty"`
	ImageSourceType  string          `json:"imageSourceType,omitempty"`
	OpenAIFileIDRefs []OpenAIFileRef `json:"openaiFileIdRefs,omitempty"`
}

type UpdateRecipeInput struct {
	ExpectedUpdatedAt time.Time       `json:"expectedUpdatedAt"`
	Title             string          `json:"title"`
	Summary           string          `json:"summary,omitempty"`
	Servings          int             `json:"servings,omitempty"`
	PrepTimeMinutes   int             `json:"prepTimeMinutes,omitempty"`
	CookTimeMinutes   int             `json:"cookTimeMinutes,omitempty"`
	Ingredients       []Ingredient    `json:"ingredients"`
	Steps             []string        `json:"steps"`
	Tags              []string        `json:"tags,omitempty"`
	ImageAlt          string          `json:"imageAlt,omitempty"`
	ImageSourceType   string          `json:"imageSourceType,omitempty"`
	OpenAIFileIDRefs  []OpenAIFileRef `json:"openaiFileIdRefs,omitempty"`
	RemoveImage       bool            `json:"removeImage,omitempty"`
}

func (input UpdateRecipeInput) recipeInput() CreateRecipeInput {
	return CreateRecipeInput{
		Title:           input.Title,
		Summary:         input.Summary,
		Servings:        input.Servings,
		PrepTimeMinutes: input.PrepTimeMinutes,
		CookTimeMinutes: input.CookTimeMinutes,
		Ingredients:     input.Ingredients,
		Steps:           input.Steps,
		Tags:            input.Tags,
		ImageAlt:        input.ImageAlt,
		ImageSourceType: input.ImageSourceType,
	}
}

type FeedbackInput struct {
	Rating   Rating    `json:"rating,omitempty"`
	Note     string    `json:"note,omitempty"`
	CookedAt time.Time `json:"cookedAt,omitempty"`
}
