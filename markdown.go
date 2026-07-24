package main

import (
	"fmt"
	"strings"
)

func formatMinutes(minutes int) string {
	if minutes <= 0 {
		return ""
	}
	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}
	hours := minutes / 60
	remaining := minutes % 60
	if remaining == 0 {
		return fmt.Sprintf("%d hr", hours)
	}
	return fmt.Sprintf("%d hr %d min", hours, remaining)
}

func recipeMarkdown(recipe Recipe) string {
	var output strings.Builder
	fmt.Fprintf(&output, "# %s\n\n", recipe.Title)
	if recipe.Summary != "" {
		fmt.Fprintf(&output, "%s\n\n", recipe.Summary)
	}
	if recipe.Servings > 0 {
		fmt.Fprintf(&output, "- Servings: %d\n", recipe.Servings)
	}
	if recipe.PrepTimeMinutes > 0 {
		fmt.Fprintf(&output, "- Prep time: %s\n", formatMinutes(recipe.PrepTimeMinutes))
	}
	if recipe.CookTimeMinutes > 0 {
		fmt.Fprintf(&output, "- Cook time: %s\n", formatMinutes(recipe.CookTimeMinutes))
	}
	fmt.Fprintf(&output, "- Rating: %s\n", ratingMarkdown(recipe.Rating))
	if len(recipe.Tags) > 0 {
		fmt.Fprintf(&output, "- Tags: %s\n", strings.Join(recipe.Tags, ", "))
	}
	output.WriteString("\n## Ingredients\n\n")
	for _, ingredient := range recipe.Ingredients {
		prefix := strings.TrimSpace(strings.Join([]string{ingredient.Amount, ingredient.Unit}, " "))
		if prefix != "" {
			prefix += " "
		}
		fmt.Fprintf(&output, "- %s%s", prefix, ingredient.Name)
		if ingredient.Notes != "" {
			fmt.Fprintf(&output, " (%s)", ingredient.Notes)
		}
		output.WriteByte('\n')
	}
	output.WriteString("\n## Method\n\n")
	for index, step := range recipe.Steps {
		fmt.Fprintf(&output, "%d. %s\n", index+1, step)
	}
	if len(recipe.Notes) > 0 {
		output.WriteString("\n## Cooking notes\n\n")
		for _, note := range recipe.Notes {
			fmt.Fprintf(&output, "- %s: %s\n", note.CookedAt.Format("2006-01-02"), note.Note)
		}
	}
	return output.String()
}

func ratingMarkdown(rating Rating) string {
	switch rating {
	case RatingLiked:
		return "liked"
	case RatingDisliked:
		return "disliked"
	default:
		return "not rated"
	}
}
