package services

import (
	"context"
	"fmt"
	"os"

	genai "github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func GeneratePortfolio(resume string) (string, error) {
	ctx := context.Background()

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("missing GEMINI_API_KEY")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return "", err
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-1.5-flash")

	resp, err := model.GenerateContent(ctx, genai.Text(
    "Create a modern, colorful, and fully responsive personal portfolio website in a single HTML file from this resume:\n\n" +
    resume +
    "\n\n" +
    "Strict Requirements:\n" +
    "- Output only a single HTML file with all CSS included inline inside a <style> tag in the <head> (no external files).\n" +
    "- Use multiple vibrant and professional colors across sections (e.g., different gradient backgrounds or accent colors for About, Skills, Experience, etc.), while keeping a consistent theme.\n" +
    "- Import and use modern Google Fonts (like 'Poppins' or 'Roboto') for typography hierarchy (large bold headers, medium section titles, clean readable body text).\n" +
    "- Organize details from the resume neatly:\n" +
    "   • About Me → summary in a highlighted card.\n" +
    "   • Skills → display as colorful pill-style tags.\n" +
    "   • Experience → timeline format with job title, company, and duration.\n" +
    "   • Education → timeline or card format.\n" +
    "   • Projects → card layout with shadows, hover animations, and distinct background colors.\n" +
    "   • Contact → styled section with icons and clear links.\n" +
    "- Add hover effects, soft shadows, rounded corners, section dividers, and subtle animations (e.g., fade-in, hover transitions).\n" +
    "- Ensure full responsiveness with media queries (mobile and desktop friendly).\n" +
    "- The header must include candidate’s name, a tagline/subtitle, and a prominent call-to-action button.\n" +
    "- Footer should include social/profile links if available in the resume.\n" +
    "- Ensure the final HTML is production-ready, neatly formatted, and visually polished.\n",
))


	if err != nil {
		return "", err
	}

	if len(resp.Candidates) > 0 {
		if txt, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
			return string(txt), nil
		}
	}

	return "", fmt.Errorf("no response from Gemini")
}
